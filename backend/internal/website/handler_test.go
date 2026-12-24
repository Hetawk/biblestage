package website

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestPublicRoutesServeTheAppShell(t *testing.T) {
	handler := NewFromFS(fstest.MapFS{
		"dist/index.html": {Data: []byte("<html>site</html>")},
	})

	for _, route := range []string{"/", "/downloads", "/terms", "/privacy", "/support"} {
		t.Run(route, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route, nil))

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			if got := response.Body.String(); got != "<html>site</html>" {
				t.Fatalf("body = %q, want app shell", got)
			}
			if got := response.Header().Get("Cache-Control"); got != "no-cache" {
				t.Fatalf("Cache-Control = %q, want no-cache", got)
			}
		})
	}
}

func TestStaticAssetsAreServedAndUnknownAssetsReturnNotFound(t *testing.T) {
	handler := NewFromFS(fstest.MapFS{
		"dist/index.html":          {Data: []byte("<html>site</html>")},
		"dist/assets/app.js":       {Data: []byte("console.log('site')")},
		"dist/BibleStage-Logo.png": {Data: []byte("png")},
	})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("asset status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("asset Cache-Control = %q", got)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/missing.js", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing asset status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestApiPathsAreNotCapturedByWebsiteFallback(t *testing.T) {
	handler := NewFromFS(fstest.MapFS{
		"dist/index.html": {Data: []byte("<html>site</html>")},
	})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v2/unknown", nil))

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestPublicSiteNotBuiltReturnsServiceUnavailable(t *testing.T) {
	handler := NewFromFS(fstest.MapFS{})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestNonReadMethodsAreRejected(t *testing.T) {
	handler := NewFromFS(fstest.MapFS{
		"dist/index.html": {Data: []byte("<html>site</html>")},
	})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/", nil))

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if got := response.Header().Get("Allow"); got != "GET, HEAD" {
		t.Fatalf("Allow = %q, want GET, HEAD", got)
	}
}

func TestPageRoutesServeTheirOwnHTMLEvenWhenAFolderSharesTheName(t *testing.T) {
	handler := NewFromFS(fstest.MapFS{
		"dist/index.html":                  {Data: []byte("home")},
		"dist/docs.html":                   {Data: []byte("docs")},
		"dist/404.html":                    {Data: []byte("missing")},
		"dist/docs/screenshots/reader.png": {Data: []byte("png")},
	})

	for route, want := range map[string]struct {
		status int
		body   string
	}{
		"/":                 {http.StatusOK, "home"},
		"/docs":             {http.StatusOK, "docs"},
		"/docs/":            {http.StatusOK, "docs"},
		"/docs/screenshots": {http.StatusNotFound, "missing"},
		"/not-a-page":       {http.StatusNotFound, "missing"},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route, nil))
		if response.Code != want.status || response.Body.String() != want.body {
			t.Errorf("%s = %d %q, want %d %q", route, response.Code, response.Body.String(), want.status, want.body)
		}
	}
}

func TestFolderWithoutPageHTMLFallsBackToAppShell(t *testing.T) {
	handler := NewFromFS(fstest.MapFS{
		"dist/index.html":                  {Data: []byte("home")},
		"dist/docs/screenshots/reader.png": {Data: []byte("png")},
	})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/docs", nil))
	if response.Code != http.StatusOK || response.Body.String() != "home" {
		t.Fatalf("/docs = %d %q, want app shell", response.Code, response.Body.String())
	}
}
