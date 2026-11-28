package publicdomain

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListTranslationsIncludesKJVForEnglishOnly(t *testing.T) {
	client := NewClient("", nil)

	translations, err := client.ListTranslations(context.Background(), "en-US")
	if err != nil {
		t.Fatalf("ListTranslations() error = %v", err)
	}
	var english []struct {
		ID           string `json:"id"`
		Abbreviation string `json:"abbreviation"`
	}
	if err := json.Unmarshal(translations, &english); err != nil {
		t.Fatalf("decode translations: %v", err)
	}
	if len(english) != 1 || english[0].ID != KJVTranslationID || english[0].Abbreviation != "KJV" {
		t.Fatalf("English translations = %s, want KJV", translations)
	}

	translations, err = client.ListTranslations(context.Background(), "fr")
	if err != nil {
		t.Fatalf("ListTranslations(fr) error = %v", err)
	}
	if string(translations) != "[]" {
		t.Fatalf("French translations = %s, want []", translations)
	}
}

func TestGetPassageConvertsUSFMAndNormalizesText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/john 3:16-18" {
			t.Errorf("path = %q, want /john 3:16-18", got)
		}
		if got := r.URL.Query().Get("translation"); got != "kjv" {
			t.Errorf("translation = %q, want kjv", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"reference":"John 3:16-18","text":"For God so loved\n the world."}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.Client())
	passage, err := client.GetPassage(context.Background(), KJVTranslationID, "JHN.3.16-18")
	if err != nil {
		t.Fatalf("GetPassage() error = %v", err)
	}
	var got struct {
		Reference string `json:"reference"`
		Content   string `json:"content"`
	}
	if err := json.Unmarshal(passage, &got); err != nil {
		t.Fatalf("decode passage: %v", err)
	}
	if got.Reference != "John 3:16-18" || got.Content != "For God so loved the world." {
		t.Fatalf("passage = %+v", got)
	}
}

func TestListChapterVersesReturnsOnlyVerseNumbers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/data/kjv/JHN/3"; got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"verses":[{"verse":1,"text":"not returned"},{"verse":2},{"verse":3}]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.Client())
	got, err := client.ListChapterVerses(context.Background(), KJVTranslationID, "JHN", 3)
	if err != nil {
		t.Fatalf("ListChapterVerses() error = %v", err)
	}
	if len(got) != 3 || got[0] != 1 || got[2] != 3 {
		t.Fatalf("verses = %v, want [1 2 3]", got)
	}
}

func TestUSFMToHumanReferenceRejectsUnknownBook(t *testing.T) {
	if _, err := usfmToHumanReference("XYZ.1.1"); err == nil {
		t.Fatal("usfmToHumanReference() accepted unknown book code")
	}
}
