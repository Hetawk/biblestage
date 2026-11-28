package youversion

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListTranslationsUsesServerKeyAndLanguageFilter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-YVP-App-Key"); got != "test-key" {
			t.Errorf("app-key header = %q, want test key", got)
		}
		if got := r.URL.Query().Get("language_ranges[]"); got != "en" {
			t.Errorf("language filter = %q, want en", got)
		}
		if got := r.URL.Query().Get("page_size"); got != "99" {
			t.Errorf("page size = %q, want 99", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":3034,"title":"BSB"}]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", server.Client())
	got, err := client.ListTranslations(context.Background(), "en")
	if err != nil {
		t.Fatalf("ListTranslations() error = %v", err)
	}
	if string(got) != `[{"id":3034,"title":"BSB"}]` {
		t.Fatalf("translations = %s", got)
	}
}

func TestGetPassageSurfacesForbiddenWithoutResponseBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("provider response details"))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", server.Client())
	_, err := client.GetPassage(context.Background(), "1", "JHN.3.16")
	if err != ErrAccessDenied {
		t.Fatalf("error = %v, want ErrAccessDenied", err)
	}
}

func TestGetIndexUsesSelectedBibleAndReturnsProviderStructure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/v1/bibles/3034/index"; got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
		if got := r.Header.Get("X-YVP-App-Key"); got != "test-key" {
			t.Errorf("app-key header = %q, want test key", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"books":[{"id":"PSA","title":"Psalms","chapters":[{"id":"1"},{"id":"2"}]}]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL+"/v1", "test-key", server.Client())
	got, err := client.GetIndex(context.Background(), "3034")
	if err != nil {
		t.Fatalf("GetIndex() error = %v", err)
	}
	if string(got) != `{"books":[{"id":"PSA","title":"Psalms","chapters":[{"id":"1"},{"id":"2"}]}]}` {
		t.Fatalf("index = %s", got)
	}
}

func TestListChapterVersesUsesProviderChapterIndexAndPagination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/v1/bibles/3034/books/JHN/chapters/3/verses"; got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
		if got := r.Header.Get("X-YVP-App-Key"); got != "test-key" {
			t.Errorf("app-key header = %q, want test key", got)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page_token") == "next" {
			_, _ = w.Write([]byte(`{"data":[{"id":"3"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"1"},{"id":2}],"next_page_token":"next"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL+"/v1", "test-key", server.Client())
	got, err := client.ListChapterVerses(context.Background(), "3034", "JHN", 3)
	if err != nil {
		t.Fatalf("ListChapterVerses() error = %v", err)
	}
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Fatalf("verses = %v, want [1 2 3]", got)
	}
}

func TestRequestsFailExplicitlyWithoutKey(t *testing.T) {
	client := NewClient("https://example.test/v1", "", nil)
	_, err := client.ListTranslations(context.Background(), "en")
	if err != ErrNotConfigured {
		t.Fatalf("error = %v, want ErrNotConfigured", err)
	}
}

func TestProviderErrorIncludesDetailsWithoutExposingKey(t *testing.T) {
	const apiKey = "test-key"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid API key test-key; invalid language filter"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, apiKey, server.Client())
	_, err := client.ListTranslations(context.Background(), "en")
	if err == nil {
		t.Fatal("ListTranslations() error = nil, want provider error")
	}
	if !strings.Contains(err.Error(), "status 400") || !strings.Contains(err.Error(), "invalid language filter") {
		t.Fatalf("error = %v, want status and provider detail", err)
	}
	if strings.Contains(err.Error(), apiKey) {
		t.Fatalf("error exposes API key: %v", err)
	}
}
