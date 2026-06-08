package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newValidateRouter() *http.ServeMux {
	mux := http.NewServeMux()
	vh := &validateHandler{}
	mux.HandleFunc("POST /resume/validate", vh.validate)
	return mux
}

func TestValidateHandler_ValidJSONResume(t *testing.T) {
	mux := newValidateRouter()
	body := []byte(`{"basics": {"name": "Jane Doe"}}`)
	req := httptest.NewRequest("POST", "/resume/validate", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["valid"] != true {
		t.Errorf("expected valid=true, got %v", resp["valid"])
	}
}

func TestValidateHandler_SchemaInvalidJSON(t *testing.T) {
	mux := newValidateRouter()
	body := []byte(`{"basics": {"email": 12345}}`)
	req := httptest.NewRequest("POST", "/resume/validate", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", w.Code)
	}
	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["valid"] != false {
		t.Errorf("expected valid=false, got %v", resp["valid"])
	}
	errs, ok := resp["errors"].([]interface{})
	if !ok || len(errs) == 0 {
		t.Errorf("expected non-empty errors array, got %v", resp["errors"])
	}
}

func TestValidateHandler_MalformedJSON(t *testing.T) {
	mux := newValidateRouter()
	body := []byte(`{not valid json`)
	req := httptest.NewRequest("POST", "/resume/validate", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["valid"] != false {
		t.Errorf("expected valid=false, got %v", resp["valid"])
	}
	errs, ok := resp["errors"].([]interface{})
	if !ok || len(errs) == 0 {
		t.Errorf("expected non-empty errors, got %v", resp["errors"])
	}
}

func TestValidateHandler_EmptyBody(t *testing.T) {
	mux := newValidateRouter()
	req := httptest.NewRequest("POST", "/resume/validate", bytes.NewReader([]byte{}))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for empty body, got %d", w.Code)
	}
	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["valid"] != true {
		t.Errorf("expected valid=true for empty body, got %v", resp["valid"])
	}
}
