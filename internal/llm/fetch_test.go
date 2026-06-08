package llm

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchAsMarkdown_HTML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><body><h1>Engineer</h1><p>We need Go skills.</p></body></html>`))
	}))
	defer srv.Close()

	md, err := FetchAsMarkdown(srv.URL, 10*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(md, "Engineer") {
		t.Errorf("expected heading in markdown, got: %q", md)
	}
}

func TestFetchAsMarkdown_NonHTML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("plain text content"))
	}))
	defer srv.Close()

	md, err := FetchAsMarkdown(srv.URL, 10*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if md != "plain text content" {
		t.Errorf("expected raw body for non-HTML, got: %q", md)
	}
}

func TestFetchAsMarkdown_Non2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	_, err := FetchAsMarkdown(srv.URL, 10*time.Second)
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
	if !strings.Contains(err.Error(), "404") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestFetchAsMarkdown_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write([]byte("too slow"))
	}))
	defer srv.Close()

	_, err := FetchAsMarkdown(srv.URL, 50*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}
