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

		content, err := fs.ReadFile(files, path.Join("dist", name))
		if errors.Is(err, fs.ErrNotExist) && path.Ext(name) == "" {
			name = "index.html"
			content, err = fs.ReadFile(files, "dist/index.html")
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
		http.ServeContent(w, r, path.Base(name), time.Time{}, bytes.NewReader(content))
	})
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
	if name == "index.html" {
		w.Header().Set("Cache-Control", "no-cache")
		return
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
}
