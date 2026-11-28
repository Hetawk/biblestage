package publicdomain

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const KJVTranslationID = "bibleapi:kjv"

var (
	ErrNotFound = errors.New("public-domain passage not found")
	referenceRE = regexp.MustCompile(`^[A-Z0-9]{3}(?:\.[0-9]{1,3}){1,2}(?:-[0-9]{1,3})?$`)
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, httpClient *http.Client) *Client {
	if baseURL == "" {
		baseURL = "https://bible-api.com"
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
	}
}

func (c *Client) ListTranslations(_ context.Context, language string) (json.RawMessage, error) {
	if !isEnglish(language) {
		return json.RawMessage(`[]`), nil
	}

	return json.Marshal([]map[string]string{
		{
			"id":           KJVTranslationID,
			"title":        "King James Version",
			"abbreviation": "KJV",
			"language":     "English",
			"language_tag": "en",
			"provider":     "bible-api.com",
		},
	})
}

func (c *Client) GetPassage(ctx context.Context, translationID, reference string) (json.RawMessage, error) {
	if translationID != KJVTranslationID {
		return nil, fmt.Errorf("unsupported public-domain translation %q", translationID)
	}

	humanReference, err := usfmToHumanReference(reference)
	if err != nil {
		return nil, err
	}

	requestURL, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid public-domain provider URL: %w", err)
	}
	requestURL.Path = strings.TrimRight(requestURL.Path, "/") + "/" + humanReference
	query := requestURL.Query()
	query.Set("translation", "kjv")
	requestURL.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create public-domain provider request: %w", err)
	}
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request public-domain passage: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("public-domain provider returned status %d", response.StatusCode)
	}

	var data struct {
		Reference string `json:"reference"`
		Text      string `json:"text"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 2<<20)).Decode(&data); err != nil {
		return nil, fmt.Errorf("decode public-domain passage: %w", err)
	}
	content := strings.Join(strings.Fields(data.Text), " ")
	if content == "" {
		return nil, errors.New("public-domain provider returned an empty passage")
	}

	result := struct {
		ID        string `json:"id"`
		Reference string `json:"reference"`
		Content   string `json:"content"`
	}{
		ID:        reference,
		Reference: data.Reference,
		Content:   content,
	}
	if result.Reference == "" {
		result.Reference = reference
	}
	return json.Marshal(result)
}

func (c *Client) ListChapterVerses(ctx context.Context, translationID, book string, chapter int) ([]int, error) {
	if translationID != KJVTranslationID {
		return nil, fmt.Errorf("unsupported public-domain translation %q", translationID)
	}
	book = strings.ToUpper(strings.TrimSpace(book))
	if _, ok := usfmBookNames[book]; !ok || !referenceRE.MatchString(book+"."+strconv.Itoa(chapter)) {
		return nil, errors.New("invalid public-domain chapter reference")
	}

	requestURL, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid public-domain provider URL: %w", err)
	}
	requestURL.Path = strings.TrimRight(requestURL.Path, "/") +
		"/data/kjv/" + url.PathEscape(book) + "/" + strconv.Itoa(chapter)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create public-domain chapter index request: %w", err)
	}
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request public-domain chapter index: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("public-domain provider returned status %d", response.StatusCode)
	}

	var data struct {
		Verses []struct {
			Verse int `json:"verse"`
		} `json:"verses"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 2<<20)).Decode(&data); err != nil {
		return nil, fmt.Errorf("decode public-domain chapter index: %w", err)
	}
	if len(data.Verses) == 0 {
		return nil, ErrNotFound
	}

	seen := make(map[int]struct{}, len(data.Verses))
	verses := make([]int, 0, len(data.Verses))
	for _, verse := range data.Verses {
		if verse.Verse < 1 {
			return nil, errors.New("public-domain provider returned an invalid verse index")
		}
		if _, exists := seen[verse.Verse]; exists {
			continue
		}
		seen[verse.Verse] = struct{}{}
		verses = append(verses, verse.Verse)
	}
	sort.Ints(verses)
	return verses, nil
}

func isEnglish(language string) bool {
	language = strings.ToLower(language)
	return language == "en" || strings.HasPrefix(language, "en-")
}

func usfmToHumanReference(reference string) (string, error) {
	reference = strings.ToUpper(strings.TrimSpace(reference))
	if !referenceRE.MatchString(reference) {
		return "", errors.New("invalid USFM reference")
	}

	parts := strings.Split(reference, ".")
	bookName, ok := usfmBookNames[parts[0]]
	if !ok {
		return "", fmt.Errorf("unsupported USFM book code %q", parts[0])
	}
	switch len(parts) {
	case 1:
		return bookName, nil
	case 2:
		return bookName + " " + parts[1], nil
	default:
		return bookName + " " + parts[1] + ":" + parts[2], nil
	}
}

var usfmBookNames = map[string]string{
	"GEN": "genesis", "EXO": "exodus", "LEV": "leviticus", "NUM": "numbers",
	"DEU": "deuteronomy", "JOS": "joshua", "JDG": "judges", "RUT": "ruth",
	"1SA": "1 samuel", "2SA": "2 samuel", "1KI": "1 kings", "2KI": "2 kings",
	"1CH": "1 chronicles", "2CH": "2 chronicles", "EZR": "ezra", "NEH": "nehemiah",
	"EST": "esther", "JOB": "job", "PSA": "psalms", "PRO": "proverbs",
	"ECC": "ecclesiastes", "SNG": "song of solomon", "ISA": "isaiah", "JER": "jeremiah",
	"LAM": "lamentations", "EZK": "ezekiel", "DAN": "daniel", "HOS": "hosea",
	"JOL": "joel", "AMO": "amos", "OBA": "obadiah", "JON": "jonah",
	"MIC": "micah", "NAM": "nahum", "HAB": "habakkuk", "ZEP": "zephaniah",
	"HAG": "haggai", "ZEC": "zechariah", "MAL": "malachi", "MAT": "matthew",
	"MRK": "mark", "LUK": "luke", "JHN": "john", "ACT": "acts",
	"ROM": "romans", "1CO": "1 corinthians", "2CO": "2 corinthians",
	"GAL": "galatians", "EPH": "ephesians", "PHP": "philippians", "COL": "colossians",
	"1TH": "1 thessalonians", "2TH": "2 thessalonians", "1TI": "1 timothy",
	"2TI": "2 timothy", "TIT": "titus", "PHM": "philemon", "HEB": "hebrews",
	"JAS": "james", "1PE": "1 peter", "2PE": "2 peter", "1JN": "1 john",
	"2JN": "2 john", "3JN": "3 john", "JUD": "jude", "REV": "revelation",
}
