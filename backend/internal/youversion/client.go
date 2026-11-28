package youversion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	responseLimit      = 4 << 20
	errorResponseLimit = 1 << 10
)

var (
	ErrNotConfigured = errors.New("YouVersion API key is not configured")
	ErrNotFound      = errors.New("YouVersion resource was not found")
	ErrAccessDenied  = errors.New("YouVersion denied access to this resource")
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(baseURL, apiKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: httpClient,
	}
}

func (c *Client) ListTranslations(ctx context.Context, language string) (json.RawMessage, error) {
	if language == "" {
		language = "en"
	}
	const pageSize = 99
	all := make([]json.RawMessage, 0)

	for page := 1; page <= 100; page++ {
		query := url.Values{}
		query.Add("language_ranges[]", language)
		query.Set("page_size", strconv.Itoa(pageSize))
		query.Set("page", strconv.Itoa(page))

		body, err := c.get(ctx, "/bibles", query)
		if err != nil {
			return nil, err
		}
		var result struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("decode YouVersion translation response: %w", err)
		}
		all = append(all, result.Data...)
		if len(result.Data) < pageSize {
			return json.Marshal(all)
		}
	}

	return nil, errors.New("YouVersion translation list exceeded the supported page limit")
}

func (c *Client) GetPassage(ctx context.Context, translationID, reference string) (json.RawMessage, error) {
	path := "/bibles/" + url.PathEscape(translationID) +
		"/passages/" + url.PathEscape(reference)
	body, err := c.get(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(body), nil
}

func (c *Client) GetIndex(ctx context.Context, translationID string) (json.RawMessage, error) {
	if _, err := strconv.Atoi(translationID); err != nil || translationID == "" {
		return nil, errors.New("YouVersion translation ID must be numeric")
	}
	body, err := c.get(ctx, "/bibles/"+url.PathEscape(translationID)+"/index", nil)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(body), nil
}

func (c *Client) ListChapterVerses(ctx context.Context, translationID, book string, chapter int) ([]int, error) {
	if _, err := strconv.Atoi(translationID); err != nil || translationID == "" {
		return nil, errors.New("YouVersion translation ID must be numeric")
	}
	book = strings.ToUpper(strings.TrimSpace(book))
	if len(book) != 3 || chapter < 1 {
		return nil, errors.New("invalid YouVersion chapter reference")
	}

	path := "/bibles/" + url.PathEscape(translationID) +
		"/books/" + url.PathEscape(book) +
		"/chapters/" + strconv.Itoa(chapter) + "/verses"
	verses := make([]int, 0)
	pageToken := ""
	for page := 0; page < 100; page++ {
		query := url.Values{}
		query.Set("page_size", "99")
		if pageToken != "" {
			query.Set("page_token", pageToken)
		}
		body, err := c.get(ctx, path, query)
		if err != nil {
			return nil, err
		}

		var result struct {
			Data []struct {
				ID json.RawMessage `json:"id"`
			} `json:"data"`
			NextPageToken string `json:"next_page_token"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("decode YouVersion chapter index: %w", err)
		}
		for _, item := range result.Data {
			verse, err := parseVerseID(item.ID)
			if err != nil {
				return nil, err
			}
			verses = append(verses, verse)
		}
		if result.NextPageToken == "" {
			if len(verses) == 0 {
				return nil, ErrNotFound
			}
			return verses, nil
		}
		if result.NextPageToken == pageToken {
			return nil, errors.New("YouVersion repeated a chapter-index page token")
		}
		pageToken = result.NextPageToken
	}
	return nil, errors.New("YouVersion chapter index exceeded the supported page limit")
}

func parseVerseID(rawID json.RawMessage) (int, error) {
	var verse int
	if err := json.Unmarshal(rawID, &verse); err == nil && verse > 0 {
		return verse, nil
	}
	var value string
	if err := json.Unmarshal(rawID, &value); err == nil {
		verse, err := strconv.Atoi(value)
		if err == nil && verse > 0 {
			return verse, nil
		}
	}
	return 0, errors.New("YouVersion returned an invalid verse index")
}

func (c *Client) get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	if c.apiKey == "" {
		return nil, ErrNotConfigured
	}
	requestURL, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("build YouVersion request URL: %w", err)
	}
	requestURL.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create YouVersion request: %w", err)
	}
	req.Header.Set("X-YVP-App-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request YouVersion API: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if res.StatusCode == http.StatusForbidden {
		return nil, ErrAccessDenied
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		body, readErr := io.ReadAll(io.LimitReader(res.Body, errorResponseLimit+1))
		if readErr != nil {
			return nil, fmt.Errorf("YouVersion API returned status %d (could not read error response)", res.StatusCode)
		}
		if len(body) > errorResponseLimit {
			body = body[:errorResponseLimit]
		}
		detail := redactAPIKey(strings.TrimSpace(string(body)), c.apiKey)
		if detail == "" {
			return nil, fmt.Errorf("YouVersion API returned status %d", res.StatusCode)
		}
		return nil, fmt.Errorf("YouVersion API returned status %d: %s", res.StatusCode, detail)
	}

	body, err := io.ReadAll(io.LimitReader(res.Body, responseLimit+1))
	if err != nil {
		return nil, fmt.Errorf("read YouVersion response: %w", err)
	}
	if len(body) > responseLimit {
		return nil, errors.New("YouVersion response exceeded the size limit")
	}
	return body, nil
}

func redactAPIKey(message, apiKey string) string {
	for _, candidate := range []string{apiKey, url.QueryEscape(apiKey), url.PathEscape(apiKey)} {
		if candidate != "" {
			message = strings.ReplaceAll(message, candidate, "[redacted API key]")
		}
	}
	return message
}
