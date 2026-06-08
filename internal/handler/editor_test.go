package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newEditorRouter() *http.ServeMux {
	mux := http.NewServeMux()
	eh := &editorHandler{}
	mux.HandleFunc("GET /editor", eh.serve)
	return mux
}

func TestEditorHandler_Status(t *testing.T) {
	mux := newEditorRouter()
	req := httptest.NewRequest("GET", "/editor", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestEditorHandler_ContentType(t *testing.T) {
	mux := newEditorRouter()
	req := httptest.NewRequest("GET", "/editor", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	ct := w.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "text/html") {
		t.Errorf("expected text/html content-type, got %q", ct)
	}
}
