package biblelibrary

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	maxArchiveBytes           = 20 * 1024 * 1024
	maxArchiveFiles           = 100
	maxTotalUncompressedBytes = 50 * 1024 * 1024
	maxUSFMFileBytes          = 3 * 1024 * 1024
)

var canonicalBooks = []struct {
	ID   string
	Name string
}{
	{"GEN", "Genesis"}, {"EXO", "Exodus"}, {"LEV", "Leviticus"}, {"NUM", "Numbers"},
	{"DEU", "Deuteronomy"}, {"JOS", "Joshua"}, {"JDG", "Judges"}, {"RUT", "Ruth"},
	{"1SA", "1 Samuel"}, {"2SA", "2 Samuel"}, {"1KI", "1 Kings"}, {"2KI", "2 Kings"},
	{"1CH", "1 Chronicles"}, {"2CH", "2 Chronicles"}, {"EZR", "Ezra"}, {"NEH", "Nehemiah"},
	{"EST", "Esther"}, {"JOB", "Job"}, {"PSA", "Psalms"}, {"PRO", "Proverbs"},
	{"ECC", "Ecclesiastes"}, {"SNG", "Song of Solomon"}, {"ISA", "Isaiah"}, {"JER", "Jeremiah"},
	{"LAM", "Lamentations"}, {"EZK", "Ezekiel"}, {"DAN", "Daniel"}, {"HOS", "Hosea"},
	{"JOL", "Joel"}, {"AMO", "Amos"}, {"OBA", "Obadiah"}, {"JON", "Jonah"},
	{"MIC", "Micah"}, {"NAM", "Nahum"}, {"HAB", "Habakkuk"}, {"ZEP", "Zephaniah"},
	{"HAG", "Haggai"}, {"ZEC", "Zechariah"}, {"MAL", "Malachi"}, {"MAT", "Matthew"},
	{"MRK", "Mark"}, {"LUK", "Luke"}, {"JHN", "John"}, {"ACT", "Acts"},
	{"ROM", "Romans"}, {"1CO", "1 Corinthians"}, {"2CO", "2 Corinthians"}, {"GAL", "Galatians"},
	{"EPH", "Ephesians"}, {"PHP", "Philippians"}, {"COL", "Colossians"}, {"1TH", "1 Thessalonians"},
	{"2TH", "2 Thessalonians"}, {"1TI", "1 Timothy"}, {"2TI", "2 Timothy"}, {"TIT", "Titus"},
	{"PHM", "Philemon"}, {"HEB", "Hebrews"}, {"JAS", "James"}, {"1PE", "1 Peter"},
	{"2PE", "2 Peter"}, {"1JN", "1 John"}, {"2JN", "2 John"}, {"3JN", "3 John"},
	{"JUD", "Jude"}, {"REV", "Revelation"},
}

var (
	footnotePattern       = regexp.MustCompile(`(?s)\\f(?:\s|\*).*?\\f\*`)
	crossReferencePattern = regexp.MustCompile(`(?s)\\x(?:\s|\*).*?\\x\*`)
	wordAttributePattern  = regexp.MustCompile(`\\\+?w\s*([^|\\]+)\|[^\\]*\\\+?w\*`)
	markerPattern         = regexp.MustCompile(`\\\+?[A-Za-z][A-Za-z0-9-]*\*?`)
)

type parsedBook struct {
	ID       string
	Name     string
	Ordinal  int
	Chapters map[int]map[int]string
}

func parseArchive(data []byte) ([]parsedBook, error) {
	if len(data) > maxArchiveBytes {
		return nil, fmt.Errorf("Bible package archive exceeded the allowed download size")
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open Bible package archive: %w", err)
	}
	if len(reader.File) > maxArchiveFiles {
		return nil, fmt.Errorf("Bible package archive contains too many files")
	}

	var totalUncompressed uint64
	books := make([]parsedBook, 0, len(canonicalBooks))
	seen := make(map[string]struct{}, len(canonicalBooks))
	for _, file := range reader.File {
		totalUncompressed += file.UncompressedSize64
		if totalUncompressed > maxTotalUncompressedBytes {
			return nil, fmt.Errorf("Bible package archive expands beyond the allowed size")
		}
		if !strings.HasSuffix(strings.ToLower(file.Name), ".usfm") {
			continue
		}
		if file.UncompressedSize64 > maxUSFMFileBytes {
			return nil, fmt.Errorf("a Bible book file exceeded the allowed size")
		}
		entry, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("read Bible package archive entry: %w", err)
		}
		source, readErr := io.ReadAll(io.LimitReader(entry, maxUSFMFileBytes+1))
		closeErr := entry.Close()
		if readErr != nil {
			return nil, fmt.Errorf("read Bible book source: %w", readErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close Bible book source: %w", closeErr)
		}
		if len(source) > maxUSFMFileBytes || !utf8.Valid(source) {
			return nil, fmt.Errorf("Bible book source is oversized or is not valid UTF-8")
		}
		book, found, err := parseUSFMBook(string(source))
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		if _, exists := seen[book.ID]; exists {
			return nil, fmt.Errorf("Bible package contains duplicate book %s", book.ID)
		}
		seen[book.ID] = struct{}{}
		books = append(books, book)
	}
	sort.Slice(books, func(i, j int) bool { return books[i].Ordinal < books[j].Ordinal })
	return books, nil
}

func parseUSFMBook(source string) (parsedBook, bool, error) {
	bookID := ""
	for _, line := range strings.Split(source, "\n") {
		if value, ok := strings.CutPrefix(line, `\id `); ok {
			fields := strings.Fields(value)
			if len(fields) > 0 {
				bookID = strings.ToUpper(fields[0])
			}
			break
		}
	}
	if bookID == "" {
		return parsedBook{}, false, nil
	}
	ordinal := -1
	for index, book := range canonicalBooks {
		if book.ID == bookID {
			ordinal = index
			break
		}
	}
	if ordinal < 0 {
		return parsedBook{}, false, nil
	}

	book := parsedBook{
		ID:       bookID,
		Name:     canonicalBooks[ordinal].Name,
		Ordinal:  ordinal,
		Chapters: make(map[int]map[int]string),
	}
	currentChapter := 0
	currentVerse := 0
	for _, line := range strings.Split(source, "\n") {
		line = strings.TrimSuffix(line, "\r")
		switch {
		case strings.HasPrefix(line, `\h `):
			heading := stripUSFMMarkup(strings.TrimPrefix(line, `\h `))
			if heading != "" {
				book.Name = heading
			}
		case strings.HasPrefix(line, `\c `):
			value := strings.Fields(strings.TrimPrefix(line, `\c `))
			if len(value) == 0 {
				return parsedBook{}, false, fmt.Errorf("USFM chapter marker has no number")
			}
			chapter, err := strconv.Atoi(value[0])
			if err != nil || chapter < 1 {
				return parsedBook{}, false, fmt.Errorf("USFM chapter numbers must be positive integers")
			}
			currentChapter = chapter
			currentVerse = 0
			if book.Chapters[currentChapter] == nil {
				book.Chapters[currentChapter] = make(map[int]string)
			}
		case strings.HasPrefix(line, `\v `):
			if currentChapter == 0 {
				continue
			}
			verse, text, err := parseVerseMarker(strings.TrimPrefix(line, `\v `))
			if err != nil {
				return parsedBook{}, false, err
			}
			currentVerse = verse
			appendVerseText(book.Chapters[currentChapter], verse, stripUSFMMarkup(text))
		default:
			if currentVerse > 0 {
				appendVerseText(book.Chapters[currentChapter], currentVerse, stripUSFMMarkup(line))
			}
		}
	}
	if len(book.Chapters) == 0 || allChaptersEmpty(book.Chapters) {
		return parsedBook{}, false, fmt.Errorf("USFM book %s contains no chapter verses", bookID)
	}
	return book, true, nil
}

func parseVerseMarker(value string) (int, string, error) {
	value = strings.TrimLeft(value, " \t")
	end := strings.IndexAny(value, " \t")
	if end < 0 {
		end = len(value)
	}
	marker := value[:end]
	digitEnd := 0
	for digitEnd < len(marker) && marker[digitEnd] >= '0' && marker[digitEnd] <= '9' {
		digitEnd++
	}
	if digitEnd == 0 {
		return 0, "", fmt.Errorf("USFM verse marker has no numeric identifier")
	}
	verse, err := strconv.Atoi(marker[:digitEnd])
	if err != nil || verse < 1 {
		return 0, "", fmt.Errorf("USFM verse numbers must be positive integers")
	}
	return verse, strings.TrimLeft(value[end:], " \t"), nil
}

func stripUSFMMarkup(value string) string {
	value = footnotePattern.ReplaceAllString(value, "")
	value = crossReferencePattern.ReplaceAllString(value, "")
	value = wordAttributePattern.ReplaceAllString(value, "$1")
	value = markerPattern.ReplaceAllString(value, "")
	return strings.Join(strings.Fields(value), " ")
}

func validateBooks(books []parsedBook) error {
	if len(books) != len(canonicalBooks) {
		return fmt.Errorf("Bible package contains %d canonical books; expected %d", len(books), len(canonicalBooks))
	}
	for ordinal, expected := range canonicalBooks {
		book := books[ordinal]
		if book.Ordinal != ordinal || book.ID != expected.ID {
			return fmt.Errorf("Bible package is missing or misorders book %s", expected.ID)
		}
		for _, verses := range book.Chapters {
			if len(verses) == 0 {
				return fmt.Errorf("Bible package book %s contains an empty chapter", expected.ID)
			}
		}
	}
	return nil
}

func appendVerseText(chapters map[int]string, verse int, addition string) {
	if addition == "" {
		return
	}
	if previous := chapters[verse]; previous != "" {
		chapters[verse] = previous + " " + addition
		return
	}
	chapters[verse] = addition
}

func allChaptersEmpty(chapters map[int]map[int]string) bool {
	for _, verses := range chapters {
		if len(verses) > 0 {
			return false
		}
	}
	return true
}
