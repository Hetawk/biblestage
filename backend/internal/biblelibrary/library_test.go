package biblelibrary

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"biblestage/backend/internal/localdb"
)

func TestParseUSFMBookRemovesAnnotationsAndKeepsVerseText(t *testing.T) {
	source := strings.Join([]string{
		`\id GEN`,
		`\h Genesis`,
		`\c 1`,
		`\v 1 In the beginning \+wGod|lemma="God"\+w* made the heavens\f + \ft translator note\f*.`,
		`\v 2 The earth was \add formless\add* and empty.`,
	}, "\n")

	book, found, err := parseUSFMBook(source)
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("canonical book was not parsed")
	}
	if got, want := book.Chapters[1][1], "In the beginning God made the heavens."; got != want {
		t.Fatalf("verse text = %q, want %q", got, want)
	}
	if got, want := book.Chapters[1][2], "The earth was formless and empty."; got != want {
		t.Fatalf("verse text = %q, want %q", got, want)
	}
}

func TestPackageImportSupportsOfflineVerseLookupAndSearch(t *testing.T) {
	books := fixtureBooks()
	if err := validateBooks(books); err != nil {
		t.Fatal(err)
	}

	dataDirectory := t.TempDir()
	database, err := localdb.Open(filepath.Join(dataDirectory, "biblestage.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	packageDirectory := filepath.Join(dataDirectory, "bibles")
	if err := os.Mkdir(packageDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	packagePath := filepath.Join(packageDirectory, "web-test.biblepkg")
	const checksum = "fixture-checksum"
	if err := writePackage(packagePath, packageCatalog[1], checksum, books); err != nil {
		t.Fatal(err)
	}
	if err := registerPackage(context.Background(), database, packageCatalog[1], packagePath, checksum); err != nil {
		t.Fatal(err)
	}

	verses, err := ChapterVerses(database, dataDirectory, "local:web", "jhn", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(verses) != 36 || verses[0] != 1 || verses[len(verses)-1] != 36 {
		t.Fatalf("unexpected John 3 verse index: %v", verses)
	}
	index, err := Index(database, dataDirectory, "local:web")
	if err != nil {
		t.Fatal(err)
	}
	var johnIndex *ContentIndexBook
	for position := range index.Books {
		if index.Books[position].ID == "JHN" {
			johnIndex = &index.Books[position]
			break
		}
	}
	if johnIndex == nil || len(johnIndex.Chapters) != 2 ||
		johnIndex.Chapters[0].ID != "1" || johnIndex.Chapters[1].ID != "3" {
		t.Fatalf("unexpected local Bible content index for John: %#v", johnIndex)
	}

	passage, err := Passage(database, dataDirectory, "local:web", "JHN.3.16-17")
	if err != nil {
		t.Fatal(err)
	}
	if passage.Reference != "John 3:16-17" || !strings.Contains(passage.Content, "sample verse 16") {
		t.Fatalf("unexpected local passage: %#v", passage)
	}
	if strings.Contains(passage.Content, "<script>") {
		t.Fatalf("passage HTML was not escaped: %s", passage.Content)
	}

	packageDB, err := openPackageDatabase(packagePath)
	if err != nil {
		t.Fatal(err)
	}
	defer packageDB.Close()
	var matches int
	if err := packageDB.QueryRow(
		"SELECT count(*) FROM verses_fts WHERE verses_fts MATCH 'sample'",
	).Scan(&matches); err != nil {
		t.Fatalf("query FTS5 index: %v", err)
	}
	if matches != 102 {
		t.Fatalf("FTS5 match count = %d, want 102", matches)
	}
}

func TestParseReferenceValidatesRanges(t *testing.T) {
	tests := []struct {
		reference string
		valid     bool
	}{
		{"JHN.3.16-18", true},
		{"1CO.13.4", true},
		{"PSA.23", true},
		{"JHN.0.1", false},
		{"NOPE.1.1", false},
		{"JHN.3.18-16", false},
		{"JHN.3.1-2-3", false},
	}
	for _, test := range tests {
		t.Run(test.reference, func(t *testing.T) {
			_, err := parseReference(test.reference)
			if (err == nil) != test.valid {
				t.Fatalf("parseReference(%q) error = %v, valid = %t", test.reference, err, test.valid)
			}
		})
	}
}

func TestKJVInstallRequiresTerritorialConfirmationBeforeDownloading(t *testing.T) {
	dataDirectory := t.TempDir()
	database, err := localdb.Open(filepath.Join(dataDirectory, "biblestage.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	_, err = InstallPackage(context.Background(), database, dataDirectory, "kjv", false)
	if err == nil || !strings.Contains(err.Error(), "confirm that the King James Version") {
		t.Fatalf("KJV install without territorial confirmation error = %v", err)
	}
}

func TestInstallOfficialWEBPackageAndReadOffline(t *testing.T) {
	if os.Getenv("BIBLESTAGE_NETWORK_TEST") != "1" {
		t.Skip("set BIBLESTAGE_NETWORK_TEST=1 to download the official eBible.org package")
	}

	dataDirectory := t.TempDir()
	database, err := localdb.Open(filepath.Join(dataDirectory, "biblestage.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	pack, err := InstallPackage(context.Background(), database, dataDirectory, "web", false)
	if err != nil {
		t.Fatal(err)
	}
	if !pack.Installed || pack.Checksum == nil {
		t.Fatalf("package did not install: %#v", pack)
	}
	verses, err := ChapterVerses(database, dataDirectory, "local:web", "JHN", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(verses) != 36 {
		t.Fatalf("John 3 has %d indexed verses, want 36", len(verses))
	}
	passage, err := Passage(database, dataDirectory, "local:web", "JHN.3.16")
	if err != nil {
		t.Fatal(err)
	}
	if passage.Reference != "John 3:16" ||
		passage.Content == "" ||
		strings.Contains(passage.Content, "|strong=") ||
		strings.Contains(passage.Content, "&#34;") {
		t.Fatalf("invalid offline passage: %#v", passage)
	}
}

func fixtureBooks() []parsedBook {
	books := make([]parsedBook, 0, len(canonicalBooks))
	for ordinal, book := range canonicalBooks {
		verses := map[int]string{1: "A sample verse"}
		chapters := map[int]map[int]string{1: verses}
		if book.ID == "JHN" {
			chapters[3] = make(map[int]string, 36)
			for verse := 1; verse <= 36; verse++ {
				chapters[3][verse] = fmt.Sprintf("sample verse %d <script>", verse)
			}
		}
		books = append(books, parsedBook{
			ID:       book.ID,
			Name:     book.Name,
			Ordinal:  ordinal,
			Chapters: chapters,
		})
	}
	return books
}

func fixtureArchive(t *testing.T) []byte {
	t.Helper()
	buffer := new(bytes.Buffer)
	writer := zip.NewWriter(buffer)
	for _, book := range canonicalBooks {
		file, err := writer.Create(book.ID + ".usfm")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Fprintf(file, "\\id %s\n\\h %s\n\\c 1\n\\v 1 sample text\n", book.ID, book.Name); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestParseArchiveRequiresCanonicalBookSet(t *testing.T) {
	archive := fixtureArchive(t)
	books, err := parseArchive(archive)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateBooks(books); err != nil {
		t.Fatalf("valid archive failed validation: %v", err)
	}

	if _, err := parseArchive(archive[:len(archive)-1]); err == nil {
		t.Fatal("truncated archive should fail parsing")
	}
}
