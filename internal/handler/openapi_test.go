package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newOpenAPIRouter() *http.ServeMux {
	mux := http.NewServeMux()
	oh := &openapiHandler{}
	mux.HandleFunc("GET /openapi.json", oh.serveJSON)
	mux.HandleFunc("GET /openapi.yaml", oh.serveYAML)
	mux.HandleFunc("GET /openapi.yml", oh.serveYAML)
	return mux
}

func TestOpenAPIJSON_Status(t *testing.T) {
	mux := newOpenAPIRouter()
	req := httptest.NewRequest("GET", "/openapi.json", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestOpenAPIJSON_ContentType(t *testing.T) {
	mux := newOpenAPIRouter()
	req := httptest.NewRequest("GET", "/openapi.json", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	ct := w.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "application/json") {
		t.Errorf("expected application/json content-type, got %q", ct)
	}
}

func TestOpenAPIJSON_VersionField(t *testing.T) {
	mux := newOpenAPIRouter()
	req := httptest.NewRequest("GET", "/openapi.json", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var doc map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&doc); err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}
	if doc["openapi"] != "3.1.0" {
		t.Errorf("expected openapi: 3.1.0, got %v", doc["openapi"])
	}
}

func TestOpenAPIYAML_Status(t *testing.T) {
	mux := newOpenAPIRouter()
	req := httptest.NewRequest("GET", "/openapi.yaml", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestOpenAPIYAML_ContentType(t *testing.T) {
	mux := newOpenAPIRouter()
	req := httptest.NewRequest("GET", "/openapi.yaml", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	ct := w.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "text/yaml") {
		t.Errorf("expected text/yaml content-type, got %q", ct)
	}
}

func TestOpenAPIYML_Status(t *testing.T) {
	mux := newOpenAPIRouter()
	req := httptest.NewRequest("GET", "/openapi.yml", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestOpenAPIYML_ContentType(t *testing.T) {
	mux := newOpenAPIRouter()
	req := httptest.NewRequest("GET", "/openapi.yml", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	ct := w.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "text/yaml") {
		t.Errorf("expected text/yaml content-type, got %q", ct)
	}
}

func TestOpenAPIJSON_RequiredPaths(t *testing.T) {
	mux := newOpenAPIRouter()
	req := httptest.NewRequest("GET", "/openapi.json", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var doc map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&doc); err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}
	paths, ok := doc["paths"].(map[string]interface{})
	if !ok {
		t.Fatal("expected paths object in manifest")
	}
	required := []string{
		"/applications",
		"/applications/{id}",
		"/applications/{id}/advance",
		"/applications/{id}/accept",
		"/applications/{id}/reject",
		"/resume",
		"/resume/validate",
	}
	for _, p := range required {
		if _, exists := paths[p]; !exists {
			t.Errorf("missing required path %q in manifest", p)
		}
	}
}

func TestOpenAPIYAML_BodyIsValidJSON(t *testing.T) {
	mux := newOpenAPIRouter()
	req := httptest.NewRequest("GET", "/openapi.yaml", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var doc map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&doc); err != nil {
		t.Fatalf("YAML endpoint body is not valid JSON (JSON is a subset of YAML): %v", err)
	}
}

func TestOpenAPIJSON_CachedResponse(t *testing.T) {
	oh := &openapiHandler{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openapi.json", oh.serveJSON)

	req1 := httptest.NewRequest("GET", "/openapi.json", nil)
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, req1)

	req2 := httptest.NewRequest("GET", "/openapi.json", nil)
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)

	if w1.Body.String() != w2.Body.String() {
		t.Error("expected identical responses from cached handler")
	}
}
