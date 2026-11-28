package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"biblestage/backend/internal/publicdomain"
	"biblestage/backend/internal/youversion"
)

type testDatabase struct {
	err error
}

func (d testDatabase) Ping(context.Context) error {
	return d.err
}

type testBibleProvider struct {
	translations json.RawMessage
	passage      json.RawMessage
	verses       []int
	err          error
}

func (p testBibleProvider) ListTranslations(context.Context, string) (json.RawMessage, error) {
	return p.translations, p.err
}

func (p testBibleProvider) GetPassage(context.Context, string, string) (json.RawMessage, error) {
	return p.passage, p.err
}

func (testBibleProvider) GetIndex(context.Context, string) (json.RawMessage, error) {
	return json.RawMessage(`{"books":[{"id":"GEN","title":"Genesis","chapters":[{"id":"1"}]}]}`), nil
}

func (p testBibleProvider) ListChapterVerses(context.Context, string, string, int) ([]int, error) {
	return p.verses, p.err
}

type passageTrackingProvider struct {
	testBibleProvider
	translationID string
}

func (p *passageTrackingProvider) GetPassage(_ context.Context, translationID, _ string) (json.RawMessage, error) {
	p.translationID = translationID
	return p.passage, p.err
}

func TestHealthReportsDatabaseFailure(t *testing.T) {
	handler := New(testDatabase{err: errors.New("unavailable")}, testBibleProvider{})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestPassageValidatesReferenceAndDoesNotFallbackTranslation(t *testing.T) {
	provider := testBibleProvider{
		passage: json.RawMessage(`{"reference":"JHN.3.16","content":"example"}`),
	}
	handler := New(testDatabase{}, provider)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/bible/passages/JHN.3.16?translationId=3034", nil)
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("valid passage status = %d, want %d", response.Code, http.StatusOK)
	}

	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/api/v1/bible/passages/JHN.3.16?translationId=1", nil)
	provider.err = youversion.ErrAccessDenied
	handler = New(testDatabase{}, provider)
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("forbidden translation status = %d, want %d", response.Code, http.StatusForbidden)
	}
}

func TestPassageDefaultsToKJVAndAcceptsItsProviderID(t *testing.T) {
	provider := &passageTrackingProvider{
		testBibleProvider: testBibleProvider{
			passage: json.RawMessage(`{"reference":"John 3:16","content":"KJV text"}`),
		},
	}
	handler := New(testDatabase{}, provider)

	for _, path := range []string{
		"/api/v1/bible/passages/JHN.3.16",
		"/api/v1/bible/passages/JHN.3.16?translationId=bibleapi%3Akjv",
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want %d", path, response.Code, http.StatusOK)
		}
		if provider.translationID != publicdomain.KJVTranslationID {
			t.Fatalf("translation ID = %q, want KJV provider ID", provider.translationID)
		}
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(
		http.MethodGet,
		"/api/v1/bible/passages/JHN.3.16?translationId=unexpected",
		nil,
	))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("unsupported translation status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestChapterVersesReturnsChapterSpecificOptions(t *testing.T) {
	handler := New(testDatabase{}, testBibleProvider{verses: []int{1, 2, 3, 4}})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(
		http.MethodGet,
		"/api/v1/bible/chapters/JHN/3/verses?translationId=bibleapi%3Akjv",
		nil,
	))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Body.String(), "{\"verses\":[1,2,3,4]}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestIndexReturnsTranslationSpecificBookAndChapterIds(t *testing.T) {
	handler := New(testDatabase{}, testBibleProvider{})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(
		http.MethodGet,
		"/api/v1/bible/index?translationId=3034",
		nil,
	))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Body.String(), `{"books":[{"id":"GEN","title":"Genesis","chapters":[{"id":"1"}]}]}`; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestIndexRejectsUnsupportedTranslationIds(t *testing.T) {
	handler := New(testDatabase{}, testBibleProvider{})
	for _, path := range []string{
		"/api/v1/bible/index",
		"/api/v1/bible/index?translationId=unexpected",
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("GET %s status = %d, want %d", path, response.Code, http.StatusBadRequest)
		}
	}
}

func TestChapterVersesRejectsInvalidInputs(t *testing.T) {
	handler := New(testDatabase{}, testBibleProvider{})
	for _, path := range []string{
		"/api/v1/bible/chapters/SECRET/3/verses",
		"/api/v1/bible/chapters/JHN/0/verses",
		"/api/v1/bible/chapters/JHN/3/verses?translationId=unexpected",
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("GET %s status = %d, want %d", path, response.Code, http.StatusBadRequest)
		}
	}
}

func TestPublicDomainPassageNotFoundMapsToNotFound(t *testing.T) {
	provider := testBibleProvider{err: publicdomain.ErrNotFound}
	handler := New(testDatabase{}, provider)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(
		http.MethodGet,
		"/api/v1/bible/passages/JHN.3.16?translationId=bibleapi%3Akjv",
		nil,
	))

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestTranslationsRejectsInvalidLanguage(t *testing.T) {
	handler := New(testDatabase{}, testBibleProvider{})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/bible/translations?language=../../secret", nil))

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestCORSAllowsLocalViteOrigins(t *testing.T) {
	handler := New(testDatabase{}, testBibleProvider{})

	for _, origin := range []string{"http://127.0.0.1:1420", "http://127.0.0.1:1421"} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodOptions, "/api/v1/health", nil)
		request.Header.Set("Origin", origin)
		handler.ServeHTTP(response, request)

		if got := response.Header().Get("Access-Control-Allow-Origin"); got != origin {
			t.Errorf("origin %q CORS header = %q, want %q", origin, got, origin)
		}
	}
}
