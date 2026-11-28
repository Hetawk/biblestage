package biblelibrary

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type packageDefinition struct {
	ID                         string
	Name                       string
	Abbreviation               string
	Version                    string
	DownloadURL                string
	SourceURL                  string
	LicenseID                  string
	LicenseName                string
	LicenseSummary             string
	TerritorialNotice          string
	RedistributionAllowed      bool
	EstimatedDownloadSizeBytes int64
}

var packageCatalog = []packageDefinition{
	{
		ID:                         "kjv",
		Name:                       "King James Version (1769 text)",
		Abbreviation:               "KJV",
		Version:                    "2006",
		DownloadURL:                "https://ebible.org/Scriptures/eng-kjv2006_usfm.zip",
		SourceURL:                  "https://ebible.org/find/details.php?id=engkjv",
		LicenseID:                  "ebible-kjv-public-domain",
		LicenseName:                "Public domain",
		LicenseSummary:             "Public domain outside the United Kingdom; source edition is provided by eBible.org and Crosswire Bible Society.",
		TerritorialNotice:          "UK printing and import restrictions may apply under the Crown's letters patent.",
		RedistributionAllowed:      false,
		EstimatedDownloadSizeBytes: 4_000_000,
	},
	{
		ID:                         "web",
		Name:                       "World English Bible (WEBP)",
		Abbreviation:               "WEB",
		Version:                    "2026-10-30",
		DownloadURL:                "https://ebible.org/Scriptures/engwebp_usfm.zip",
		SourceURL:                  "https://ebible.org/find/details.php?id=engwebp",
		LicenseID:                  "ebible-web-public-domain",
		LicenseName:                "Public domain",
		LicenseSummary:             "The World English Bible text is dedicated to the public domain. Preserve the text when using the World English Bible name.",
		RedistributionAllowed:      true,
		EstimatedDownloadSizeBytes: 3_000_000,
	},
}

type PackageSummary struct {
	ID                         string  `json:"id"`
	Name                       string  `json:"name"`
	Abbreviation               string  `json:"abbreviation"`
	Version                    string  `json:"version"`
	LicenseName                string  `json:"licenseName"`
	LicenseSummary             string  `json:"licenseSummary"`
	SourceURL                  string  `json:"sourceUrl"`
	LicenseURL                 string  `json:"licenseUrl"`
	TerritorialNotice          *string `json:"territorialNotice"`
	Installed                  bool    `json:"installed"`
	PackageSizeBytes           *int64  `json:"packageSizeBytes"`
	EstimatedDownloadSizeBytes int64   `json:"estimatedDownloadSizeBytes"`
	Checksum                   *string `json:"checksum"`
	StatusMessage              *string `json:"statusMessage"`
	RequiresTerritorialConfirm bool    `json:"requiresTerritorialConfirmation"`
}

type LocalTranslation struct {
	ID                string `json:"id"`
	LocalTitle        string `json:"local_title"`
	LocalAbbreviation string `json:"local_abbreviation"`
	LanguageTag       string `json:"language_tag"`
}

type LocalPassage struct {
	Reference string `json:"reference"`
	Content   string `json:"content"`
}

func ListPackages(database *sql.DB, dataDirectory string) ([]PackageSummary, error) {
	packages := make([]PackageSummary, 0, len(packageCatalog))
	for _, definition := range packageCatalog {
		summary, err := packageSummary(database, dataDirectory, definition)
		if err != nil {
			return nil, err
		}
		packages = append(packages, summary)
	}
	return packages, nil
}

func ListInstalledBibles(database *sql.DB, dataDirectory string) ([]LocalTranslation, error) {
	packages, err := ListPackages(database, dataDirectory)
	if err != nil {
		return nil, err
	}
	installed := make([]LocalTranslation, 0, len(packages))
	for _, bible := range packages {
		if !bible.Installed {
			continue
		}
		installed = append(installed, LocalTranslation{
			ID:                "local:" + bible.ID,
			LocalTitle:        bible.Name,
			LocalAbbreviation: bible.Abbreviation,
			LanguageTag:       "en",
		})
	}
	return installed, nil
}

func packageDefinitionByID(id string) (packageDefinition, error) {
	for _, definition := range packageCatalog {
		if definition.ID == id {
			return definition, nil
		}
	}
	return packageDefinition{}, fmt.Errorf("unsupported offline Bible package: %s", id)
}

func packageSummary(database *sql.DB, dataDirectory string, definition packageDefinition) (PackageSummary, error) {
	summary := PackageSummary{
		ID:                         definition.ID,
		Name:                       definition.Name,
		Abbreviation:               definition.Abbreviation,
		Version:                    definition.Version,
		LicenseName:                definition.LicenseName,
		LicenseSummary:             definition.LicenseSummary,
		SourceURL:                  definition.SourceURL,
		LicenseURL:                 definition.SourceURL,
		EstimatedDownloadSizeBytes: definition.EstimatedDownloadSizeBytes,
		RequiresTerritorialConfirm: definition.TerritorialNotice != "",
	}
	if definition.TerritorialNotice != "" {
		summary.TerritorialNotice = stringPointer(definition.TerritorialNotice)
	}

	var status string
	var packagePath sql.NullString
	var checksum sql.NullString
	err := database.QueryRow(
		"SELECT install_status, package_path, checksum FROM translations WHERE id = ?",
		definition.ID,
	).Scan(&status, &packagePath, &checksum)
	if errors.Is(err, sql.ErrNoRows) {
		return summary, nil
	}
	if err != nil {
		return PackageSummary{}, fmt.Errorf("read local Bible package status: %w", err)
	}
	if status != "installed" {
		return summary, nil
	}
	if checksum.Valid {
		summary.Checksum = stringPointer(checksum.String)
	}
	if !packagePath.Valid || packagePath.String == "" {
		summary.StatusMessage = stringPointer("The registered package file is missing.")
		return summary, nil
	}

	allowedDirectory := filepath.Join(dataDirectory, "bibles")
	absolutePath, err := filepath.Abs(packagePath.String)
	if err != nil {
		summary.StatusMessage = stringPointer("The registered package path is invalid.")
		return summary, nil
	}
	relativePath, err := filepath.Rel(allowedDirectory, absolutePath)
	if err != nil || relativePath == "." || relativePath == ".." ||
		strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
		summary.StatusMessage = stringPointer("The registered package file is missing or outside the library folder.")
		return summary, nil
	}
	resolvedDirectory, directoryErr := filepath.EvalSymlinks(allowedDirectory)
	resolvedPath, pathErr := filepath.EvalSymlinks(absolutePath)
	if directoryErr != nil || pathErr != nil {
		summary.StatusMessage = stringPointer("The registered package file is missing.")
		return summary, nil
	}
	resolvedRelative, relativeErr := filepath.Rel(resolvedDirectory, resolvedPath)
	if relativeErr != nil || resolvedRelative == ".." ||
		strings.HasPrefix(resolvedRelative, ".."+string(filepath.Separator)) {
		summary.StatusMessage = stringPointer("The registered package file is outside the library folder.")
		return summary, nil
	}
	info, err := os.Stat(resolvedPath)
	if err != nil || !info.Mode().IsRegular() {
		summary.StatusMessage = stringPointer("The registered package file is missing.")
		return summary, nil
	}
	summary.Installed = true
	summary.PackageSizeBytes = int64Pointer(info.Size())
	return summary, nil
}

func stringPointer(value string) *string {
	return &value
}

func int64Pointer(value int64) *int64 {
	return &value
}
