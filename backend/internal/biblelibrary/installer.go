package biblelibrary

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func InstallPackage(
	ctx context.Context,
	database *sql.DB,
	dataDirectory string,
	packageID string,
	userConfirmedTerritorialRights bool,
) (PackageSummary, error) {
	definition, err := packageDefinitionByID(packageID)
	if err != nil {
		return PackageSummary{}, err
	}
	if definition.TerritorialNotice != "" && !userConfirmedTerritorialRights {
		return PackageSummary{}, fmt.Errorf("confirm that the King James Version is lawful to download and use in your territory")
	}
	archive, err := downloadArchive(ctx, definition)
	if err != nil {
		return PackageSummary{}, err
	}
	checksumBytes := sha256.Sum256(archive)
	checksum := hex.EncodeToString(checksumBytes[:])
	books, err := parseArchive(archive)
	if err != nil {
		return PackageSummary{}, err
	}
	if err := validateBooks(books); err != nil {
		return PackageSummary{}, err
	}

	absoluteDataDirectory, err := filepath.Abs(dataDirectory)
	if err != nil {
		return PackageSummary{}, fmt.Errorf("resolve BibleStage data directory: %w", err)
	}
	packageDirectory := filepath.Join(absoluteDataDirectory, "bibles")
	if err := os.MkdirAll(packageDirectory, 0o700); err != nil {
		return PackageSummary{}, fmt.Errorf("create Bible package directory: %w", err)
	}
	if err := os.Chmod(packageDirectory, 0o700); err != nil {
		return PackageSummary{}, fmt.Errorf("secure Bible package directory: %w", err)
	}
	packagePath := filepath.Join(
		packageDirectory,
		fmt.Sprintf("%s-%s-%s.biblepkg", definition.ID, definition.Version, checksum[:12]),
	)
	validExisting, err := packageFileMatches(packagePath, checksum)
	if err != nil {
		return PackageSummary{}, err
	}
	if !validExisting {
		temporary, err := os.CreateTemp(packageDirectory, "."+definition.ID+"-*.tmp")
		if err != nil {
			return PackageSummary{}, fmt.Errorf("create temporary Bible package: %w", err)
		}
		temporaryPath := temporary.Name()
		if err := temporary.Close(); err != nil {
			_ = os.Remove(temporaryPath)
			return PackageSummary{}, fmt.Errorf("close temporary Bible package: %w", err)
		}
		defer os.Remove(temporaryPath)

		if err := writePackage(temporaryPath, definition, checksum, books); err != nil {
			return PackageSummary{}, err
		}
		if err := os.Chmod(temporaryPath, 0o600); err != nil {
			return PackageSummary{}, fmt.Errorf("secure installed Bible package: %w", err)
		}
		if err := os.Remove(packagePath); err != nil && !os.IsNotExist(err) {
			return PackageSummary{}, fmt.Errorf("replace invalid Bible package: %w", err)
		}
		if err := os.Rename(temporaryPath, packagePath); err != nil {
			return PackageSummary{}, fmt.Errorf("finalize installed Bible package: %w", err)
		}
	}

	if err := registerPackage(ctx, database, definition, packagePath, checksum); err != nil {
		return PackageSummary{}, err
	}
	return packageSummary(database, absoluteDataDirectory, definition)
}

func downloadArchive(ctx context.Context, definition packageDefinition) ([]byte, error) {
	client := &http.Client{
		Timeout: 60 * time.Second,
		CheckRedirect: func(request *http.Request, _ []*http.Request) error {
			if request.URL.Scheme != "https" || request.URL.Hostname() != "ebible.org" {
				return fmt.Errorf("Bible package source redirected to an unapproved host")
			}
			return nil
		},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, definition.DownloadURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create Bible package download request: %w", err)
	}
	request.Header.Set("User-Agent", "BibleStage Desktop")
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("download Bible package from eBible.org: %w", err)
	}
	defer response.Body.Close()
	if response.Request.URL.Scheme != "https" || response.Request.URL.Hostname() != "ebible.org" {
		return nil, fmt.Errorf("Bible package source redirected to an unapproved host")
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("eBible.org rejected the Bible package download: HTTP %d", response.StatusCode)
	}
	if response.ContentLength > maxArchiveBytes {
		return nil, fmt.Errorf("Bible package archive exceeded the allowed download size")
	}
	archive, err := io.ReadAll(io.LimitReader(response.Body, maxArchiveBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read Bible package download: %w", err)
	}
	if len(archive) > maxArchiveBytes {
		return nil, fmt.Errorf("Bible package archive exceeded the allowed download size")
	}
	return archive, nil
}

func packageFileMatches(path string, checksum string) (bool, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("inspect existing Bible package: %w", err)
	}
	database, err := openPackageDatabase(path)
	if err != nil {
		return false, nil
	}
	defer database.Close()
	var storedChecksum string
	if err := database.QueryRow("SELECT value FROM meta WHERE key = 'checksum'").Scan(&storedChecksum); err != nil {
		return false, nil
	}
	var integrity string
	if err := database.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
		return false, nil
	}
	return storedChecksum == checksum && integrity == "ok", nil
}

func writePackage(
	path string,
	definition packageDefinition,
	checksum string,
	books []parsedBook,
) error {
	database, err := sql.Open("sqlite", path)
	if err != nil {
		return fmt.Errorf("create local Bible package database: %w", err)
	}
	database.SetMaxOpenConns(1)
	defer database.Close()
	if _, err := database.Exec("PRAGMA journal_mode = DELETE"); err != nil {
		return fmt.Errorf("configure local Bible package journal: %w", err)
	}
	_, err = database.Exec(`
		CREATE TABLE meta (key TEXT PRIMARY KEY NOT NULL, value TEXT NOT NULL);
		CREATE TABLE books (
			book_id TEXT PRIMARY KEY NOT NULL,
			name TEXT NOT NULL,
			testament TEXT NOT NULL,
			chapter_count INTEGER NOT NULL,
			ordinal INTEGER NOT NULL
		);
		CREATE TABLE verses (
			book_id TEXT NOT NULL REFERENCES books(book_id),
			chapter INTEGER NOT NULL,
			verse INTEGER NOT NULL,
			text_plain TEXT NOT NULL,
			PRIMARY KEY (book_id, chapter, verse)
		);
		CREATE INDEX idx_verses_reference ON verses(book_id, chapter, verse);
		CREATE VIRTUAL TABLE verses_fts USING fts5(
			book_id UNINDEXED, chapter UNINDEXED, verse UNINDEXED, text_plain,
			tokenize='unicode61 remove_diacritics 2'
		);
	`)
	if err != nil {
		return fmt.Errorf("create local Bible package schema: %w", err)
	}

	transaction, err := database.Begin()
	if err != nil {
		return fmt.Errorf("begin Bible package import: %w", err)
	}
	defer transaction.Rollback()

	metadata := map[string]string{
		"id": definition.ID, "name": definition.Name, "abbreviation": definition.Abbreviation,
		"language": "en", "version": definition.Version, "license_id": definition.LicenseID,
		"license_name": definition.LicenseName, "source_url": definition.SourceURL,
		"checksum": checksum, "schema_version": "1",
	}
	metadataInsert, err := transaction.Prepare("INSERT INTO meta (key, value) VALUES (?, ?)")
	if err != nil {
		return fmt.Errorf("prepare Bible package metadata: %w", err)
	}
	for key, value := range metadata {
		if _, err := metadataInsert.Exec(key, value); err != nil {
			metadataInsert.Close()
			return fmt.Errorf("write Bible package metadata: %w", err)
		}
	}
	if err := metadataInsert.Close(); err != nil {
		return fmt.Errorf("close Bible package metadata statement: %w", err)
	}

	bookInsert, err := transaction.Prepare(
		"INSERT INTO books (book_id, name, testament, chapter_count, ordinal) VALUES (?, ?, ?, ?, ?)",
	)
	if err != nil {
		return fmt.Errorf("prepare Bible package book records: %w", err)
	}
	verseInsert, err := transaction.Prepare(
		"INSERT INTO verses (book_id, chapter, verse, text_plain) VALUES (?, ?, ?, ?)",
	)
	if err != nil {
		bookInsert.Close()
		return fmt.Errorf("prepare Bible package verse records: %w", err)
	}
	ftsInsert, err := transaction.Prepare(
		"INSERT INTO verses_fts (book_id, chapter, verse, text_plain) VALUES (?, ?, ?, ?)",
	)
	if err != nil {
		bookInsert.Close()
		verseInsert.Close()
		return fmt.Errorf("prepare Bible package search index: %w", err)
	}
	defer bookInsert.Close()
	defer verseInsert.Close()
	defer ftsInsert.Close()

	for _, book := range books {
		chapterCount := 0
		for chapter := range book.Chapters {
			if chapter > chapterCount {
				chapterCount = chapter
			}
		}
		testament := "old_testament"
		if book.Ordinal >= 39 {
			testament = "new_testament"
		}
		if _, err := bookInsert.Exec(book.ID, book.Name, testament, chapterCount, book.Ordinal+1); err != nil {
			return fmt.Errorf("write Bible package book: %w", err)
		}
		for chapter, verses := range book.Chapters {
			for verse, text := range verses {
				if _, err := verseInsert.Exec(book.ID, chapter, verse, text); err != nil {
					return fmt.Errorf("write Bible package verse: %w", err)
				}
				if _, err := ftsInsert.Exec(book.ID, chapter, verse, text); err != nil {
					return fmt.Errorf("index Bible package verse: %w", err)
				}
			}
		}
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit Bible package import: %w", err)
	}
	return nil
}

func registerPackage(
	ctx context.Context,
	database *sql.DB,
	definition packageDefinition,
	packagePath string,
	checksum string,
) error {
	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin local Bible registry update: %w", err)
	}
	defer transaction.Rollback()

	_, err = transaction.ExecContext(ctx, `
		INSERT INTO licenses
			(id, name, holder, offline_allowed, redistribution_allowed, attribution_text, source_url, notes)
		VALUES (?, ?, ?, 1, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name, holder = excluded.holder,
			offline_allowed = excluded.offline_allowed,
			redistribution_allowed = excluded.redistribution_allowed,
			attribution_text = excluded.attribution_text,
			source_url = excluded.source_url, notes = excluded.notes
	`,
		definition.LicenseID, definition.LicenseName, "eBible.org",
		definition.RedistributionAllowed, definition.LicenseSummary,
		definition.SourceURL, definition.TerritorialNotice,
	)
	if err != nil {
		return fmt.Errorf("register Bible package licence: %w", err)
	}
	_, err = transaction.ExecContext(ctx, `
		INSERT INTO translations
			(id, name, abbreviation, language, provider, provider_ref, install_status,
			 package_path, package_version, checksum, license_id)
		VALUES (?, ?, ?, 'en', 'eBible.org', ?, 'installed', ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name, abbreviation = excluded.abbreviation,
			language = excluded.language, provider = excluded.provider,
			provider_ref = excluded.provider_ref, install_status = excluded.install_status,
			package_path = excluded.package_path, package_version = excluded.package_version,
			checksum = excluded.checksum, license_id = excluded.license_id
	`,
		definition.ID, definition.Name, definition.Abbreviation, definition.DownloadURL,
		packagePath, definition.Version, checksum, definition.LicenseID,
	)
	if err != nil {
		return fmt.Errorf("register installed Bible package: %w", err)
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit local Bible registry update: %w", err)
	}
	return nil
}

func safePackageIDFromTranslationID(translationID string) (string, error) {
	id, ok := strings.CutPrefix(translationID, "local:")
	if !ok || id == "" {
		return "", fmt.Errorf("translation is not installed locally")
	}
	if _, err := packageDefinitionByID(id); err != nil {
		return "", err
	}
	return id, nil
}
