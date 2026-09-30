package unit

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"parking-mvp/internal/delivery/web"
)

// TestWebUI проверяет, что встроенный фронтенд отдаётся по /ui/
func TestWebUI(t *testing.T) {
	mux := http.NewServeMux()
	web.RegisterRoutes(mux)

	tests := []struct {
		path        string
		wantStatus  int
		contentType string
	}{
		{"/ui/", http.StatusOK, "text/html"},
		{"/ui/app.js", http.StatusOK, "javascript"},
		{"/ui/styles.css", http.StatusOK, "text/css"},
		{"/ui/missing.js", http.StatusNotFound, ""},
	}

	for _, tt := range tests {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
		assert.Equal(t, tt.wantStatus, w.Code, tt.path)
		if tt.contentType != "" {
			assert.True(t, strings.Contains(w.Header().Get("Content-Type"), tt.contentType),
				"%s: content-type %q", tt.path, w.Header().Get("Content-Type"))
		}
	}
}

// TestWebUIRedirect проверяет перенаправление /ui → /ui/ (код 301 или 307 зависит от версии Go)
func TestWebUIRedirect(t *testing.T) {
	mux := http.NewServeMux()
	web.RegisterRoutes(mux)

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ui", nil))

	assert.True(t, w.Code >= 300 && w.Code < 400, "expected redirect, got %d", w.Code)
	assert.Equal(t, "/ui/", w.Header().Get("Location"))
}
