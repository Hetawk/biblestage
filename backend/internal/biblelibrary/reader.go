package biblelibrary

import (
	"database/sql"
	"fmt"
	"html"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

type passageSelection struct {
	BookCode   string
	Chapter    int
	FirstVerse int
	LastVerse  int
}

type ContentIndex struct {
	Books []ContentIndexBook `json:"books"`
}

type ContentIndexBook struct {
	ID       string              `json:"id"`
	Title    string              `json:"title"`
	Chapters []ContentIndexEntry `json:"chapters"`
}

type ContentIndexEntry struct {
	ID string `json:"id"`
}

func Index(database *sql.DB, dataDirectory, translationID string) (ContentIndex, error) {
	packagePath, err := installedPackagePath(database, dataDirectory, translationID)
	if err != nil {
		return ContentIndex{}, err
	}
	packageDB, err := openPackageDatabase(packagePath)
	if err != nil {
		return ContentIndex{}, err
	}
	defer packageDB.Close()

	rows, err := packageDB.Query(`
		SELECT books.book_id, books.name, verses.chapter
		FROM books
		JOIN verses ON verses.book_id = books.book_id
		GROUP BY books.book_id, books.name, books.ordinal, verses.chapter
		ORDER BY books.ordinal, verses.chapter
	`)
	if err != nil {
		return ContentIndex{}, fmt.Errorf("query installed Bible content index: %w", err)
	}
	defer rows.Close()

	index := ContentIndex{Books: make([]ContentIndexBook, 0)}
	bookPositions := make(map[string]int)
	for rows.Next() {
		var bookCode string
		var bookName string
		var chapter int
		if err := rows.Scan(&bookCode, &bookName, &chapter); err != nil {
			return ContentIndex{}, fmt.Errorf("read installed Bible content index: %w", err)
		}
		position, exists := bookPositions[bookCode]
		if !exists {
			position = len(index.Books)
			bookPositions[bookCode] = position
			index.Books = append(index.Books, ContentIndexBook{
				ID:       bookCode,
				Title:    bookName,
				Chapters: make([]ContentIndexEntry, 0),
			})
		}
		index.Books[position].Chapters = append(index.Books[position].Chapters,
			ContentIndexEntry{ID: strconv.Itoa(chapter)})
	}
	if err := rows.Err(); err != nil {
		return ContentIndex{}, fmt.Errorf("read installed Bible content index: %w", err)
	}
	if len(index.Books) == 0 {
		return ContentIndex{}, fmt.Errorf("installed Bible package has no indexed content")
	}
	return index, nil
}

func ChapterVerses(database *sql.DB, dataDirectory, translationID, bookCode string, chapter int) ([]int, error) {
	if chapter < 1 {
		return nil, fmt.Errorf("chapter must be a positive integer")
	}
	normalizedBook := strings.ToUpper(strings.TrimSpace(bookCode))
	if !isCanonicalBook(normalizedBook) {
		return nil, fmt.Errorf("unknown Bible book: %s", bookCode)
	}
	packagePath, err := installedPackagePath(database, dataDirectory, translationID)
	if err != nil {
		return nil, err
	}
	packageDB, err := openPackageDatabase(packagePath)
	if err != nil {
		return nil, err
	}
	defer packageDB.Close()
	rows, err := packageDB.Query(
		"SELECT verse FROM verses WHERE book_id = ? AND chapter = ? ORDER BY verse",
		normalizedBook, chapter,
	)
	if err != nil {
		return nil, fmt.Errorf("query Bible chapter index: %w", err)
	}
	defer rows.Close()
	verses := make([]int, 0)
	for rows.Next() {
		var verse int
		if err := rows.Scan(&verse); err != nil {
			return nil, fmt.Errorf("read Bible chapter index: %w", err)
		}
		verses = append(verses, verse)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read Bible chapter index: %w", err)
	}
	if len(verses) == 0 {
		return nil, fmt.Errorf("installed translation does not contain %s chapter %d", normalizedBook, chapter)
	}
	return verses, nil
}

func Passage(database *sql.DB, dataDirectory, translationID, reference string) (LocalPassage, error) {
	selection, err := parseReference(reference)
	if err != nil {
		return LocalPassage{}, err
	}
	packagePath, err := installedPackagePath(database, dataDirectory, translationID)
	if err != nil {
		return LocalPassage{}, err
	}
	packageDB, err := openPackageDatabase(packagePath)
	if err != nil {
		return LocalPassage{}, err
	}
	defer packageDB.Close()

	var bookName string
	if err := packageDB.QueryRow("SELECT name FROM books WHERE book_id = ?", selection.BookCode).Scan(&bookName); err != nil {
		if err == sql.ErrNoRows {
			return LocalPassage{}, fmt.Errorf("installed translation does not contain %s", selection.BookCode)
		}
		return LocalPassage{}, fmt.Errorf("read Bible book metadata: %w", err)
	}
	rows, err := packageDB.Query(`
		SELECT verse, text_plain FROM verses
		WHERE book_id = ? AND chapter = ? AND verse BETWEEN ? AND ?
		ORDER BY verse
	`, selection.BookCode, selection.Chapter, selection.FirstVerse, selection.LastVerse)
	if err != nil {
		return LocalPassage{}, fmt.Errorf("query installed Bible passage: %w", err)
	}
	defer rows.Close()

	var content strings.Builder
	first := true
	for rows.Next() {
		var verse int
		var text string
		if err := rows.Scan(&verse, &text); err != nil {
			return LocalPassage{}, fmt.Errorf("read installed Bible passage: %w", err)
		}
		fmt.Fprintf(&content, "<p><sup>%d</sup> %s</p>", verse, html.EscapeString(text))
		first = false
	}
	if err := rows.Err(); err != nil {
		return LocalPassage{}, fmt.Errorf("read installed Bible passage: %w", err)
	}
	if first {
		return LocalPassage{}, fmt.Errorf("installed translation does not contain %s", reference)
	}
	displayReference := fmt.Sprintf("%s %d", bookName, selection.Chapter)
	if selection.FirstVerse > 0 {
		if selection.FirstVerse == selection.LastVerse {
			displayReference += fmt.Sprintf(":%d", selection.FirstVerse)
		} else {
			displayReference += fmt.Sprintf(":%d-%d", selection.FirstVerse, selection.LastVerse)
		}
	}
	return LocalPassage{Reference: displayReference, Content: content.String()}, nil
}

func parseReference(reference string) (passageSelection, error) {
	parts := strings.Split(strings.TrimSpace(reference), ".")
	if len(parts) < 2 || len(parts) > 3 {
		return passageSelection{}, fmt.Errorf("enter a USFM reference such as JHN.3.16-18")
	}
	bookCode := strings.ToUpper(strings.TrimSpace(parts[0]))
	if !isCanonicalBook(bookCode) {
		return passageSelection{}, fmt.Errorf("unknown Bible book: %s", parts[0])
	}
	chapter, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || chapter < 1 {
		return passageSelection{}, fmt.Errorf("chapter must be a positive integer")
	}
	selection := passageSelection{
		BookCode:  bookCode,
		Chapter:   chapter,
		LastVerse: int(^uint(0) >> 1),
	}
	if len(parts) == 2 || strings.TrimSpace(parts[2]) == "" {
		return selection, nil
	}
	verseRange := strings.Split(strings.TrimSpace(parts[2]), "-")
	if len(verseRange) > 2 {
		return passageSelection{}, fmt.Errorf("verse range is invalid")
	}
	first, err := strconv.Atoi(strings.TrimSpace(verseRange[0]))
	if err != nil || first < 1 {
		return passageSelection{}, fmt.Errorf("verse must be a positive integer")
	}
	last := first
	if len(verseRange) == 2 {
		last, err = strconv.Atoi(strings.TrimSpace(verseRange[1]))
		if err != nil || last < first {
			return passageSelection{}, fmt.Errorf("verse range is invalid")
		}
	}
	selection.FirstVerse = first
	selection.LastVerse = last
	return selection, nil
}

func installedPackagePath(database *sql.DB, dataDirectory, translationID string) (string, error) {
	id, err := safePackageIDFromTranslationID(translationID)
	if err != nil {
		return "", err
	}
	var status string
	var registeredPath sql.NullString
	if err := database.QueryRow(
		"SELECT install_status, package_path FROM translations WHERE id = ?", id,
	).Scan(&status, &registeredPath); err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("Bible package %s is not installed", id)
		}
		return "", fmt.Errorf("read installed Bible package record: %w", err)
	}
	if status != "installed" || !registeredPath.Valid {
		return "", fmt.Errorf("Bible package %s is not installed", id)
	}
	allowedDirectory := filepath.Join(dataDirectory, "bibles")
	absolutePath, err := filepath.Abs(registeredPath.String)
	if err != nil {
		return "", fmt.Errorf("resolve installed Bible package path: %w", err)
	}
	relativePath, err := filepath.Rel(allowedDirectory, absolutePath)
	if err != nil || relativePath == "." || relativePath == ".." ||
		strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("installed Bible package path is outside the library folder")
	}
	resolvedDirectory, err := filepath.EvalSymlinks(allowedDirectory)
	if err != nil {
		return "", fmt.Errorf("resolve Bible package library folder: %w", err)
	}
	resolvedPath, err := filepath.EvalSymlinks(absolutePath)
	if err != nil {
		return "", fmt.Errorf("resolve installed Bible package: %w", err)
	}
	resolvedRelative, err := filepath.Rel(resolvedDirectory, resolvedPath)
	if err != nil || resolvedRelative == ".." ||
		strings.HasPrefix(resolvedRelative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("installed Bible package is outside the library folder")
	}
	return resolvedPath, nil
}

func openPackageDatabase(path string) (*sql.DB, error) {
	dsn := (&url.URL{Scheme: "file", Path: filepath.ToSlash(path), RawQuery: "mode=ro"}).String()
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open installed Bible package: %w", err)
	}
	database.SetMaxOpenConns(1)
	if err := database.Ping(); err != nil {
		database.Close()
		return nil, fmt.Errorf("connect to installed Bible package: %w", err)
	}
	return database, nil
}

func isCanonicalBook(id string) bool {
	for _, book := range canonicalBooks {
		if book.ID == id {
			return true
		}
	}
	return false
}
