package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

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
	err          error
}

func (p testBibleProvider) ListTranslations(context.Context, string) (json.RawMessage, error) {
	return p.translations, p.err
}

func (p testBibleProvider) GetPassage(context.Context, string, string) (json.RawMessage, error) {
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

func TestTranslationsRejectsInvalidLanguage(t *testing.T) {
	handler := New(testDatabase{}, testBibleProvider{})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/bible/translations?language=../../secret", nil))

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}
