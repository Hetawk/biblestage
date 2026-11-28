package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"biblestage/backend/internal/publicdomain"
	"biblestage/backend/internal/website"
	"biblestage/backend/internal/youversion"
)

type Database interface {
	Ping(context.Context) error
}

type BibleProvider interface {
	ListTranslations(context.Context, string) (json.RawMessage, error)
	GetPassage(context.Context, string, string) (json.RawMessage, error)
	GetIndex(context.Context, string) (json.RawMessage, error)
	ListChapterVerses(context.Context, string, string, int) ([]int, error)
}

type Server struct {
	database Database
	bible    BibleProvider
}

var (
	languagePattern    = regexp.MustCompile(`^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8})*$`)
	translationPattern = regexp.MustCompile(`^[0-9]+$`)
	bookPattern        = regexp.MustCompile(`^[A-Z0-9]{3}$`)
	referencePattern   = regexp.MustCompile(`^[A-Z0-9]{3}(?:\.[0-9]{1,3}){1,2}(?:-[0-9]{1,3})?$`)
)

func New(database Database, bible BibleProvider) http.Handler {
	s := &Server{database: database, bible: bible}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", s.health)
	mux.HandleFunc("GET /api/v1/bible/translations", s.translations)
	mux.HandleFunc("GET /api/v1/bible/index", s.index)
	mux.HandleFunc("GET /api/v1/bible/chapters/{book}/{chapter}/verses", s.chapterVerses)
	mux.HandleFunc("GET /api/v1/bible/passages/{reference}", s.passage)
	mux.Handle("/", website.New())
	return cors(mux)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := s.database.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable", "PostgreSQL is unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "ok",
		"database": "connected",
	})
}

func (s *Server) translations(w http.ResponseWriter, r *http.Request) {
	language := r.URL.Query().Get("language")
	if language == "" {
		language = "en"
	}
	if !languagePattern.MatchString(language) {
		writeError(w, http.StatusBadRequest, "invalid_language", "language must be a valid language tag")
		return
	}

	translations, err := s.bible.ListTranslations(r.Context(), language)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	writeRawJSON(w, http.StatusOK, translations)
}

func (s *Server) passage(w http.ResponseWriter, r *http.Request) {
	translationID := r.URL.Query().Get("translationId")
	if translationID == "" {
		translationID = publicdomain.KJVTranslationID
	}
	if !translationPattern.MatchString(translationID) && translationID != publicdomain.KJVTranslationID {
		writeError(w, http.StatusBadRequest, "invalid_translation", "translationId must be a supported provider ID")
		return
	}

	reference := strings.ToUpper(strings.TrimSpace(r.PathValue("reference")))
	if !referencePattern.MatchString(reference) {
		writeError(w, http.StatusBadRequest, "invalid_reference", "reference must use a USFM form such as JHN.3.16-18")
		return
	}

	passage, err := s.bible.GetPassage(r.Context(), translationID, reference)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	writeRawJSON(w, http.StatusOK, passage)
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	translationID := r.URL.Query().Get("translationId")
	if translationID == "" || !translationPattern.MatchString(translationID) {
		writeError(w, http.StatusBadRequest, "invalid_translation", "translationId must be a supported provider ID")
		return
	}

	index, err := s.bible.GetIndex(r.Context(), translationID)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	writeRawJSON(w, http.StatusOK, index)
}

func (s *Server) chapterVerses(w http.ResponseWriter, r *http.Request) {
	translationID := r.URL.Query().Get("translationId")
	if translationID == "" {
		translationID = publicdomain.KJVTranslationID
	}
	if !translationPattern.MatchString(translationID) && translationID != publicdomain.KJVTranslationID {
		writeError(w, http.StatusBadRequest, "invalid_translation", "translationId must be a supported provider ID")
		return
	}

	book := strings.ToUpper(strings.TrimSpace(r.PathValue("book")))
	if !bookPattern.MatchString(book) {
		writeError(w, http.StatusBadRequest, "invalid_book", "book must be a three-character USFM book code")
		return
	}
	chapter, err := strconv.Atoi(r.PathValue("chapter"))
	if err != nil || chapter < 1 {
		writeError(w, http.StatusBadRequest, "invalid_chapter", "chapter must be a positive number")
		return
	}

	verses, err := s.bible.ListChapterVerses(r.Context(), translationID, book, chapter)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]int{"verses": verses})
}

func writeProviderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, youversion.ErrNotConfigured):
		writeError(w, http.StatusServiceUnavailable, "provider_not_configured", "YouVersion API is not configured")
	case errors.Is(err, youversion.ErrNotFound):
		writeError(w, http.StatusNotFound, "passage_not_found", "YouVersion did not find this Bible resource")
	case errors.Is(err, youversion.ErrAccessDenied):
		writeError(w, http.StatusForbidden, "license_forbidden", "YouVersion access is not available for this translation")
	case errors.Is(err, publicdomain.ErrNotFound):
		writeError(w, http.StatusNotFound, "passage_not_found", "Public-domain provider did not find this passage")
	default:
		slog.Error("Bible provider request failed", "error", err.Error())
		writeError(w, http.StatusBadGateway, "provider_error", "Bible provider request failed")
	}
}

func cors(next http.Handler) http.Handler {
	allowedOrigins := map[string]bool{
		"http://localhost:1420":   true,
		"http://127.0.0.1:1420":   true,
		"http://localhost:1421":   true,
		"http://127.0.0.1:1421":   true,
		"http://tauri.localhost":  true,
		"https://tauri.localhost": true,
		"tauri://localhost":       true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if allowedOrigins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeRawJSON(w http.ResponseWriter, status int, body json.RawMessage) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
