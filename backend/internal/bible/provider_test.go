package bible

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"biblestage/backend/internal/publicdomain"
)

type testSource struct {
	translations json.RawMessage
	passage      json.RawMessage
	index        json.RawMessage
	verses       []int
	err          error
}

func (s testSource) ListTranslations(context.Context, string) (json.RawMessage, error) {
	return s.translations, s.err
}

func (s testSource) GetPassage(context.Context, string, string) (json.RawMessage, error) {
	return s.passage, s.err
}

func (s testSource) GetIndex(context.Context, string) (json.RawMessage, error) {
	return s.index, s.err
}

func (s testSource) ListChapterVerses(context.Context, string, string, int) ([]int, error) {
	return s.verses, s.err
}

func TestListTranslationsPutsKJVFirst(t *testing.T) {
	provider := NewProvider(
		testSource{translations: json.RawMessage(`[{"id":3034,"abbreviation":"BSB"}]`)},
		testSource{translations: json.RawMessage(`[{"id":"bibleapi:kjv","abbreviation":"KJV"}]`)},
	)

	got, err := provider.ListTranslations(context.Background(), "en")
	if err != nil {
		t.Fatalf("ListTranslations() error = %v", err)
	}
	if string(got) != `[{"id":"bibleapi:kjv","abbreviation":"KJV"},{"id":3034,"abbreviation":"BSB"}]` {
		t.Fatalf("translations = %s", got)
	}
}

func TestListTranslationsUsesPreferredEnglishOrderWhenAvailable(t *testing.T) {
	provider := NewProvider(
		testSource{translations: json.RawMessage(`[
			{"id":3034,"abbreviation":"BSB"},
			{"id":1254,"title":"New Living Translation"},
			{"id":111,"abbreviation":"NIV"},
			{"id":1,"abbreviation":"WEB"},
			{"id":123,"abbreviation":"ESV"}
		]`)},
		testSource{translations: json.RawMessage(`[{"id":"bibleapi:kjv","abbreviation":"KJV"}]`)},
	)

	got, err := provider.ListTranslations(context.Background(), "en")
	if err != nil {
		t.Fatalf("ListTranslations() error = %v", err)
	}
	want := `[{"id":"bibleapi:kjv","abbreviation":"KJV"},{"id":123,"abbreviation":"ESV"},{"id":111,"abbreviation":"NIV"},{"id":1254,"title":"New Living Translation"},{"id":3034,"abbreviation":"BSB"},{"id":1,"abbreviation":"WEB"}]`
	if string(got) != want {
		t.Fatalf("translations = %s, want %s", got, want)
	}
}

func TestListTranslationsFallsBackToKJVWhenYouVersionIsUnavailable(t *testing.T) {
	provider := NewProvider(
		testSource{err: errors.New("YouVersion unavailable")},
		testSource{translations: json.RawMessage(`[{"id":"bibleapi:kjv"}]`)},
	)

	got, err := provider.ListTranslations(context.Background(), "en")
	if err != nil {
		t.Fatalf("ListTranslations() error = %v", err)
	}
	if string(got) != `[{"id":"bibleapi:kjv"}]` {
		t.Fatalf("translations = %s, want KJV fallback", got)
	}
}

func TestGetPassageRoutesKJVToPublicDomainSource(t *testing.T) {
	publicDomain := testSource{passage: json.RawMessage(`{"reference":"John 3:16","content":"KJV text"}`)}
	provider := NewProvider(testSource{}, publicDomain)

	got, err := provider.GetPassage(context.Background(), publicdomain.KJVTranslationID, "JHN.3.16")
	if err != nil {
		t.Fatalf("GetPassage() error = %v", err)
	}
	if string(got) != string(publicDomain.passage) {
		t.Fatalf("passage = %s", got)
	}
}

func TestGetIndexRoutesToYouVersionSource(t *testing.T) {
	index := json.RawMessage(`{"books":[{"id":"PSA","title":"Psalms","chapters":[{"id":"1"}]}]}`)
	provider := NewProvider(testSource{index: index}, testSource{})

	got, err := provider.GetIndex(context.Background(), "3034")
	if err != nil {
		t.Fatalf("GetIndex() error = %v", err)
	}
	if string(got) != string(index) {
		t.Fatalf("index = %s, want %s", got, index)
	}
}

func TestListChapterVersesRoutesKJVToPublicDomainSource(t *testing.T) {
	provider := NewProvider(
		testSource{verses: []int{1, 2}},
		testSource{verses: []int{1, 2, 3}},
	)

	got, err := provider.ListChapterVerses(context.Background(), publicdomain.KJVTranslationID, "JHN", 3)
	if err != nil {
		t.Fatalf("ListChapterVerses() error = %v", err)
	}
	if len(got) != 3 || got[2] != 3 {
		t.Fatalf("verses = %v, want [1 2 3]", got)
	}

	got, err = provider.ListChapterVerses(context.Background(), "3034", "JHN", 3)
	if err != nil {
		t.Fatalf("ListChapterVerses(YouVersion) error = %v", err)
	}
	if len(got) != 2 || got[1] != 2 {
		t.Fatalf("YouVersion verses = %v, want [1 2]", got)
	}
}
