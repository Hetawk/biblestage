package sidecar

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"biblestage/backend/internal/biblelibrary"
)

type server struct {
	database      *sql.DB
	dataDirectory string
	token         string
}

func NewHandler(database *sql.DB, dataDirectory, token string) (http.Handler, error) {
	if database == nil {
		return nil, errors.New("sidecar database is required")
	}
	if strings.TrimSpace(dataDirectory) == "" {
		return nil, errors.New("sidecar data directory is required")
	}
	if len(token) < 32 {
		return nil, errors.New("sidecar authentication token must contain at least 32 characters")
	}

	service := &server{
		database:      database,
		dataDirectory: dataDirectory,
		token:         token,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/healthz", service.health)
	mux.HandleFunc("GET /v1/bible/packages", service.listPackages)
	mux.HandleFunc("POST /v1/bible/packages/{packageID}/install", service.installPackage)
	mux.HandleFunc("GET /v1/bible/installed", service.listInstalled)
	mux.HandleFunc("GET /v1/bible/{translationID}/index", service.index)
	mux.HandleFunc("GET /v1/bible/{translationID}/chapters/{bookCode}/{chapter}/verses", service.chapterVerses)
	mux.HandleFunc("GET /v1/bible/{translationID}/passages/{reference}", service.passage)
	return service.authorize(mux), nil
}

func (s *server) authorize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if len(provided) != len(s.token) ||
			subtle.ConstantTimeCompare([]byte(provided), []byte(s.token)) != 1 {
			writeError(w, http.StatusUnauthorized, "unauthorized sidecar request")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) listPackages(w http.ResponseWriter, _ *http.Request) {
	packages, err := biblelibrary.ListPackages(s.database, s.dataDirectory)
	if err != nil {
		s.fail(w, "list Bible packages", err)
		return
	}
	writeJSON(w, http.StatusOK, packages)
}

func (s *server) listInstalled(w http.ResponseWriter, _ *http.Request) {
	packages, err := biblelibrary.ListInstalledBibles(s.database, s.dataDirectory)
	if err != nil {
		s.fail(w, "list installed Bibles", err)
		return
	}
	writeJSON(w, http.StatusOK, packages)
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	index, err := biblelibrary.Index(s.database, s.dataDirectory, r.PathValue("translationID"))
	if err != nil {
		s.failWithStatus(w, http.StatusNotFound, "read Bible content index", err)
		return
	}
	writeJSON(w, http.StatusOK, index)
}

func (s *server) installPackage(w http.ResponseWriter, r *http.Request) {
	var request struct {
		UserConfirmedTerritorialRights bool `json:"userConfirmedTerritorialRights"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4*1024)
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid Bible package installation request")
		return
	}
	pack, err := biblelibrary.InstallPackage(
		r.Context(),
		s.database,
		s.dataDirectory,
		r.PathValue("packageID"),
		request.UserConfirmedTerritorialRights,
	)
	if err != nil {
		status := http.StatusBadGateway
		if strings.Contains(err.Error(), "unsupported offline Bible package") {
			status = http.StatusNotFound
		} else if strings.Contains(err.Error(), "confirm that the King James Version") {
			status = http.StatusBadRequest
		}
		s.failWithStatus(w, status, "install Bible package", err)
		return
	}
	writeJSON(w, http.StatusOK, pack)
}

func (s *server) chapterVerses(w http.ResponseWriter, r *http.Request) {
	chapter, err := strconv.Atoi(r.PathValue("chapter"))
	if err != nil || chapter < 1 {
		writeError(w, http.StatusBadRequest, "chapter must be a positive integer")
		return
	}
	verses, err := biblelibrary.ChapterVerses(
		s.database,
		s.dataDirectory,
		r.PathValue("translationID"),
		r.PathValue("bookCode"),
		chapter,
	)
	if err != nil {
		s.failWithStatus(w, http.StatusNotFound, "read Bible chapter index", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]int{"verses": verses})
}

func (s *server) passage(w http.ResponseWriter, r *http.Request) {
	passage, err := biblelibrary.Passage(
		s.database,
		s.dataDirectory,
		r.PathValue("translationID"),
		r.PathValue("reference"),
	)
	if err != nil {
		s.failWithStatus(w, http.StatusNotFound, "read Bible passage", err)
		return
	}
	writeJSON(w, http.StatusOK, passage)
}

func (s *server) fail(w http.ResponseWriter, operation string, err error) {
	s.failWithStatus(w, http.StatusInternalServerError, operation, err)
}

func (s *server) failWithStatus(w http.ResponseWriter, status int, operation string, err error) {
	slog.Error("local sidecar request failed", "operation", operation, "error", err)
	writeError(w, status, err.Error())
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("write sidecar response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": fmt.Sprint(message)})
}
