package website

import (
	"bytes"
	"embed"
	"errors"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed all:dist
var publicFiles embed.FS

func New() http.Handler {
	return NewFromFS(publicFiles)
}

func NewFromFS(files fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w)

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" || name == "." {
			name = "index.html"
		}
		if name == "api" || strings.HasPrefix(name, "api/") || isHiddenPath(name) {
			http.NotFound(w, r)
			return
		}

		status := http.StatusOK
		var content []byte
		var err error
		if path.Ext(name) == "" {
			name, content, status, err = readPage(files, name)
		} else {
			content, err = readFile(files, name)
		}
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				if name == "index.html" {
					http.Error(w, "public site has not been built", http.StatusServiceUnavailable)
					return
				}
				http.NotFound(w, r)
				return
			}
			slog.Error("could not read embedded public site asset", "path", name, "error", err)
			http.Error(w, "could not serve public site", http.StatusInternalServerError)
			return
		}

		setAssetHeaders(w, name)
		if contentType := mime.TypeByExtension(path.Ext(name)); contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		if status != http.StatusOK {
			w.WriteHeader(status)
			if r.Method == http.MethodGet {
				_, _ = w.Write(content)
			}
			return
		}
		http.ServeContent(w, r, path.Base(name), time.Time{}, bytes.NewReader(content))
	})
}

// readFile reads one built file. Directories count as missing: /docs is both a
// page and the folder that holds its screenshots.
func readFile(files fs.FS, name string) ([]byte, error) {
	full := path.Join("dist", name)
	info, err := fs.Stat(files, full)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fs.ErrNotExist
	}
	return fs.ReadFile(files, full)
}

// readPage resolves a page route to its own HTML file, then to the not-found
// page, then to the plain app shell.
func readPage(files fs.FS, route string) (string, []byte, int, error) {
	candidates := []struct {
		name   string
		status int
	}{
		{route + ".html", http.StatusOK},
		{"404.html", http.StatusNotFound},
		{"index.html", http.StatusOK},
	}
	var err error
	for _, candidate := range candidates {
		var content []byte
		content, err = readFile(files, candidate.name)
		if !errors.Is(err, fs.ErrNotExist) {
			return candidate.name, content, candidate.status, err
		}
	}
	return "index.html", nil, http.StatusOK, err
}

func isHiddenPath(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}

func setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
}

func setAssetHeaders(w http.ResponseWriter, name string) {
	if strings.HasSuffix(name, ".html") {
		w.Header().Set("Cache-Control", "no-cache")
		return
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
}
