package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/thelonelyghost/job-assassin/internal/config"
	"github.com/thelonelyghost/job-assassin/internal/domain"
	"github.com/thelonelyghost/job-assassin/internal/llm"
)

func makeAIConfig() *config.AIConfig {
	return &config.AIConfig{
		BaseURL: "http://localhost:11434/v1",
		Model:   "test",
		Timeout: 10 * time.Second,
	}
}

func TestGetConfig_AIDisabled(t *testing.T) {
	mux := NewRouter(newMockStore(), nil)
	req := httptest.NewRequest("GET", "/config", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]bool
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if resp["ai_enabled"] {
		t.Error("expected ai_enabled=false")
	}
}

func TestGetConfig_AIEnabled(t *testing.T) {
	mux := NewRouter(newMockStore(), makeAIConfig())
	req := httptest.NewRequest("GET", "/config", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var resp map[string]bool
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if !resp["ai_enabled"] {
		t.Error("expected ai_enabled=true")
	}
}

func TestApplicationEditor_NotFound(t *testing.T) {
	mux := NewRouter(newMockStore(), nil)
	req := httptest.NewRequest("GET", "/applications/nonexistent/editor", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestApplicationEditor_Found(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	mux := NewRouter(s, nil)
	req := httptest.NewRequest("GET", "/applications/"+a.ID+"/editor", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/html" {
		t.Errorf("expected text/html, got %q", ct)
	}
}

func stubLLMForHandler(t *testing.T, responseBody interface{}) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		b, _ := json.Marshal(responseBody)
		resp := llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Role: "assistant", Content: string(b)}}}}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newAIHandlerWithStub(t *testing.T, s *mockStore, stubResp interface{}) *http.ServeMux {
	t.Helper()
	llmSrv := stubLLMForHandler(t, stubResp)
	aiCfg := &config.AIConfig{
		BaseURL: llmSrv.URL,
		Model:   "test",
		Timeout: 10 * time.Second,
	}
	return NewRouter(s, aiCfg)
}

func TestAnalyze_NoAI(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	mux := NewRouter(s, nil)
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/analyze", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", w.Code)
	}
}

func TestAnalyze_NotFound(t *testing.T) {
	s := newMockStore()
	mux := newAIHandlerWithStub(t, s, map[string]interface{}{})
	req := httptest.NewRequest("POST", "/applications/nonexistent/analyze", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestAnalyze_Success(t *testing.T) {
	s := newMockStore()

	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		analysis := map[string]interface{}{
			"required_skills": []string{"Go"},
			"company_name":    "Acme",
			"role_name":       "Engineer",
		}
		b, _ := json.Marshal(analysis)
		resp := llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Role: "assistant", Content: string(b)}}}}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer llmSrv.Close()

	jdSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<h1>Engineer at Acme</h1><p>Need Go skills.</p>"))
	}))
	defer jdSrv.Close()

	now := time.Now().UTC()
	a := &domain.Application{
		ID:        "app1",
		JDURL:     jdSrv.URL,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.applications["app1"] = a

	aiCfg := &config.AIConfig{BaseURL: llmSrv.URL, Model: "test", Timeout: 10 * time.Second}
	mux := NewRouter(s, aiCfg)

	req := httptest.NewRequest("POST", "/applications/app1/analyze", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var result domain.JDAnalysis
	_ = json.NewDecoder(w.Body).Decode(&result)
	if result.RoleName != "Engineer" {
		t.Errorf("unexpected role name: %q", result.RoleName)
	}
	if s.applications["app1"].JDAnalysis == nil {
		t.Error("expected JDAnalysis to be persisted on application")
	}
}

func TestDraft_NoAI(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	mux := NewRouter(s, nil)
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/draft", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", w.Code)
	}
}

func TestDraft_NoJDAnalysis(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	mux := newAIHandlerWithStub(t, s, map[string]interface{}{})
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/draft", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", w.Code)
	}
}

func TestDraft_NotFound(t *testing.T) {
	s := newMockStore()
	mux := newAIHandlerWithStub(t, s, map[string]interface{}{})
	req := httptest.NewRequest("POST", "/applications/nonexistent/draft", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestDraft_Success(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	a.JDAnalysis = &domain.JDAnalysis{RoleName: "Engineer", RawMarkdown: "# Engineer"}
	s.applications[a.ID] = a
	s.resume = &domain.MasterResume{}

	resumeResp := map[string]interface{}{"basics": map[string]string{"name": "Jane"}}
	mux := newAIHandlerWithStub(t, s, resumeResp)

	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/draft", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if resp["resume"] == nil {
		t.Error("expected resume in response")
	}
	if s.applications[a.ID].Resume != nil {
		t.Error("draft should not be auto-saved to application.Resume")
	}
}

func TestScore_NoAI(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	mux := NewRouter(s, nil)
	body, _ := json.Marshal(map[string]interface{}{"resume": map[string]interface{}{}})
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/score", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", w.Code)
	}
}

func TestScore_NoJDAnalysis(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	mux := newAIHandlerWithStub(t, s, map[string]interface{}{})
	body, _ := json.Marshal(map[string]interface{}{"resume": map[string]interface{}{}})
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/score", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", w.Code)
	}
}

func TestScore_MissingResume(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	a.JDAnalysis = &domain.JDAnalysis{RoleName: "Engineer"}
	s.applications[a.ID] = a
	mux := newAIHandlerWithStub(t, s, map[string]interface{}{})
	body, _ := json.Marshal(map[string]interface{}{})
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/score", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestScore_Success(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	a.JDAnalysis = &domain.JDAnalysis{RoleName: "Engineer", RawMarkdown: "# Engineer"}
	s.applications[a.ID] = a

	scoreResp := map[string]interface{}{
		"score":      75,
		"likelihood": "medium",
		"strengths":  []string{"Go"},
		"gaps":       []string{"Kubernetes"},
	}
	mux := newAIHandlerWithStub(t, s, scoreResp)

	body, _ := json.Marshal(map[string]interface{}{"resume": map[string]interface{}{}})
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/score", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var result domain.ResumeScore
	_ = json.NewDecoder(w.Body).Decode(&result)
	if result.Score != 75 {
		t.Errorf("expected score 75, got %d", result.Score)
	}
	if s.applications[a.ID].ResumeScore == nil {
		t.Error("expected ResumeScore to be persisted on application")
	}
}

func TestScore_NotFound(t *testing.T) {
	s := newMockStore()
	mux := newAIHandlerWithStub(t, s, map[string]interface{}{})
	body, _ := json.Marshal(map[string]interface{}{"resume": map[string]interface{}{}})
	req := httptest.NewRequest("POST", "/applications/nonexistent/score", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func newLLMErrorServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"model exploded"}}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newLLMSlowServer(t *testing.T, delay time.Duration) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func seedAppWithJD(t *testing.T, s *mockStore, jdURL string) *domain.Application {
	t.Helper()
	now := time.Now().UTC()
	a := &domain.Application{
		JDURL:     jdURL,
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = s.CreateApplication(a)
	return a
}

func TestAnalyze_LLMError_Returns502(t *testing.T) {
	s := newMockStore()
	jdSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<h1>Job</h1>"))
	}))
	defer jdSrv.Close()

	a := seedAppWithJD(t, s, jdSrv.URL)

	llmSrv := newLLMErrorServer(t)
	aiCfg := &config.AIConfig{BaseURL: llmSrv.URL, Model: "test", Timeout: 5 * time.Second}
	mux := NewRouter(s, aiCfg)

	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/analyze", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadGateway {
		t.Errorf("expected 502, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAnalyze_Timeout_Returns504(t *testing.T) {
	s := newMockStore()
	jdSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<h1>Job</h1>"))
	}))
	defer jdSrv.Close()

	a := seedAppWithJD(t, s, jdSrv.URL)

	llmSrv := newLLMSlowServer(t, 300*time.Millisecond)
	aiCfg := &config.AIConfig{BaseURL: llmSrv.URL, Model: "test", Timeout: 50 * time.Millisecond}
	mux := NewRouter(s, aiCfg)

	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/analyze", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusGatewayTimeout {
		t.Errorf("expected 504, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAnalyze_Overwrite_ReplacesExistingJDAnalysis(t *testing.T) {
	s := newMockStore()
	jdSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<h1>New Job</h1>"))
	}))
	defer jdSrv.Close()

	a := seedAppWithJD(t, s, jdSrv.URL)
	a.JDAnalysis = &domain.JDAnalysis{RoleName: "OldRole", RawMarkdown: "old"}
	s.applications[a.ID] = a

	analysis := map[string]interface{}{
		"required_skills": []string{"Go"},
		"company_name":    "NewCo",
		"role_name":       "NewRole",
	}
	llmSrv := stubLLMForHandler(t, analysis)
	aiCfg := &config.AIConfig{BaseURL: llmSrv.URL, Model: "test", Timeout: 10 * time.Second}
	mux := NewRouter(s, aiCfg)

	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/analyze", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if s.applications[a.ID].JDAnalysis.RoleName != "NewRole" {
		t.Errorf("expected JDAnalysis overwritten with NewRole, got %q", s.applications[a.ID].JDAnalysis.RoleName)
	}
}

func TestDraft_LLMError_Returns502(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	a.JDAnalysis = &domain.JDAnalysis{RoleName: "Engineer", RawMarkdown: "# Engineer"}
	s.applications[a.ID] = a
	s.resume = &domain.MasterResume{}

	llmSrv := newLLMErrorServer(t)
	aiCfg := &config.AIConfig{BaseURL: llmSrv.URL, Model: "test", Timeout: 5 * time.Second}
	mux := NewRouter(s, aiCfg)

	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/draft", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadGateway {
		t.Errorf("expected 502, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDraft_Timeout_Returns504(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	a.JDAnalysis = &domain.JDAnalysis{RoleName: "Engineer", RawMarkdown: "# Engineer"}
	s.applications[a.ID] = a
	s.resume = &domain.MasterResume{}

	llmSrv := newLLMSlowServer(t, 300*time.Millisecond)
	aiCfg := &config.AIConfig{BaseURL: llmSrv.URL, Model: "test", Timeout: 50 * time.Millisecond}
	mux := NewRouter(s, aiCfg)

	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/draft", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusGatewayTimeout {
		t.Errorf("expected 504, got %d: %s", w.Code, w.Body.String())
	}
}

func TestScore_LLMError_Returns502(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	a.JDAnalysis = &domain.JDAnalysis{RoleName: "Engineer", RawMarkdown: "# Engineer"}
	s.applications[a.ID] = a

	llmSrv := newLLMErrorServer(t)
	aiCfg := &config.AIConfig{BaseURL: llmSrv.URL, Model: "test", Timeout: 5 * time.Second}
	mux := NewRouter(s, aiCfg)

	body, _ := json.Marshal(map[string]interface{}{"resume": map[string]interface{}{}})
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/score", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadGateway {
		t.Errorf("expected 502, got %d: %s", w.Code, w.Body.String())
	}
}

func TestScore_Timeout_Returns504(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	a.JDAnalysis = &domain.JDAnalysis{RoleName: "Engineer", RawMarkdown: "# Engineer"}
	s.applications[a.ID] = a

	llmSrv := newLLMSlowServer(t, 300*time.Millisecond)
	aiCfg := &config.AIConfig{BaseURL: llmSrv.URL, Model: "test", Timeout: 50 * time.Millisecond}
	mux := NewRouter(s, aiCfg)

	body, _ := json.Marshal(map[string]interface{}{"resume": map[string]interface{}{}})
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/score", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusGatewayTimeout {
		t.Errorf("expected 504, got %d: %s", w.Code, w.Body.String())
	}
}

func TestScore_Overwrite_ReplacesExistingResumeScore(t *testing.T) {
	s := newMockStore()
	a := seedApp(t, s)
	a.JDAnalysis = &domain.JDAnalysis{RoleName: "Engineer", RawMarkdown: "# Engineer"}
	a.ResumeScore = &domain.ResumeScore{Score: 10, Likelihood: "low"}
	s.applications[a.ID] = a

	scoreResp := map[string]interface{}{
		"score":      90,
		"likelihood": "high",
		"strengths":  []string{"Go"},
		"gaps":       []string{},
	}
	mux := newAIHandlerWithStub(t, s, scoreResp)

	body, _ := json.Marshal(map[string]interface{}{"resume": map[string]interface{}{}})
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/score", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if s.applications[a.ID].ResumeScore.Score != 90 {
		t.Errorf("expected ResumeScore overwritten with 90, got %d", s.applications[a.ID].ResumeScore.Score)
	}
}
