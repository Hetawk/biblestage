package sidecar

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"biblestage/backend/internal/localdb"
)

func TestLocalSidecarRequiresBearerTokenAndServesHealth(t *testing.T) {
	database, err := localdb.Open(filepath.Join(t.TempDir(), "biblestage.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	const token = "test-sidecar-token-with-at-least-32-characters"
	handler, err := NewHandler(database, t.TempDir(), token)
	if err != nil {
		t.Fatal(err)
	}

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/v1/healthz", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized health status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
	}

	authorizedRequest := httptest.NewRequest(http.MethodGet, "/v1/healthz", nil)
	authorizedRequest.Header.Set("Authorization", "Bearer "+token)
	authorized := httptest.NewRecorder()
	handler.ServeHTTP(authorized, authorizedRequest)
	if authorized.Code != http.StatusOK {
		t.Fatalf("authorized health status = %d, want %d", authorized.Code, http.StatusOK)
	}
}
