package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/thelonelyghost/job-assassin/internal/domain"
)

func stubLLMServer(t *testing.T, responseBody interface{}) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		b, _ := json.Marshal(responseBody)
		resp := ChatResponse{Choices: []Choice{{Message: Message{Role: "assistant", Content: string(b)}}}}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func noopFetch(_ string, _ time.Duration) (string, error) {
	return "# Job Title\n\nWe need Go skills.", nil
}

func TestStripMarkdownFences(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "no fences", input: `{"key":"val"}`, want: `{"key":"val"}`},
		{name: "fences without lang", input: "```\n{\"key\":\"val\"}\n```", want: `{"key":"val"}`},
		{name: "fences with json lang", input: "```json\n{\"key\":\"val\"}\n```", want: `{"key":"val"}`},
		{name: "no closing fence", input: "```json\n{\"key\":\"val\"}", want: `{"key":"val"}`},
		{name: "whitespace around", input: "  ```\n{\"key\":\"val\"}\n```  ", want: `{"key":"val"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := stripMarkdownFences(tc.input)
			if got != tc.want {
				t.Errorf("stripMarkdownFences(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestHitman_FetchFirst(t *testing.T) {
	analysis := map[string]interface{}{
		"required_skills":  []string{"Go", "Docker"},
		"preferred_skills": []string{"Kubernetes"},
		"qualifications":   []string{"3+ years experience"},
		"keywords":         []string{"backend"},
		"company_name":     "Acme",
		"role_name":        "Software Engineer",
	}
	srv := stubLLMServer(t, analysis)
	c := NewClient(srv.URL, "test", 10*time.Second)

	app := &domain.Application{JDURL: "https://example.com/job"}
	result, err := Hitman(context.Background(), c, "", app, false, noopFetch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RoleName != "Software Engineer" {
		t.Errorf("unexpected role name: %q", result.RoleName)
	}
	if result.RawMarkdown == "" {
		t.Error("expected RawMarkdown to be set")
	}
	if result.AnalyzedAt.IsZero() {
		t.Error("expected AnalyzedAt to be set")
	}
}

func TestHitman_SupportsTools(t *testing.T) {
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		callCount++
		if callCount == 1 {
			resp := ChatResponse{Choices: []Choice{{Message: Message{
				Role: "assistant",
				ToolCalls: []ToolCall{{
					ID:       "tc1",
					Type:     "function",
					Function: ToolCallFunction{Name: "webfetch", Arguments: `{"url":"https://example.com/job"}`},
				}},
			}}}}
			_ = json.NewEncoder(w).Encode(resp)
		} else {
			result := map[string]interface{}{
				"required_skills": []string{"Go"},
				"company_name":    "Acme",
				"role_name":       "Engineer",
			}
			b, _ := json.Marshal(result)
			resp := ChatResponse{Choices: []Choice{{Message: Message{Role: "assistant", Content: string(b)}}}}
			_ = json.NewEncoder(w).Encode(resp)
		}
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test", 10*time.Second)
	app := &domain.Application{JDURL: "https://example.com/job"}
	result, err := Hitman(context.Background(), c, "", app, true, noopFetch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RawMarkdown == "" {
		t.Error("expected RawMarkdown to be captured from tool call")
	}
}

func TestGhostwriter_Success(t *testing.T) {
	resume := map[string]interface{}{
		"basics": map[string]string{"name": "Jane Doe"},
	}
	srv := stubLLMServer(t, resume)
	c := NewClient(srv.URL, "test", 10*time.Second)

	app := &domain.Application{
		JDURL: "https://example.com/job",
		JDAnalysis: &domain.JDAnalysis{
			RoleName:    "Engineer",
			CompanyName: "Acme",
			RawMarkdown: "# Engineer at Acme",
		},
	}
	masterResume := &domain.MasterResume{}

	result, err := Ghostwriter(context.Background(), c, "", app, masterResume)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil resume")
	}
}

func TestGhostwriter_NoJDAnalysis(t *testing.T) {
	c := NewClient("http://localhost", "test", 10*time.Second)
	app := &domain.Application{JDURL: "https://example.com/job"}
	_, err := Ghostwriter(context.Background(), c, "", app, &domain.MasterResume{})
	if err == nil {
		t.Fatal("expected error when JDAnalysis is nil")
	}
}

func TestHandler_Success(t *testing.T) {
	score := map[string]interface{}{
		"score":      85,
		"likelihood": "high",
		"strengths":  []string{"Go experience"},
		"gaps":       []string{"No Kubernetes"},
	}
	srv := stubLLMServer(t, score)
	c := NewClient(srv.URL, "test", 10*time.Second)

	app := &domain.Application{
		JDURL: "https://example.com/job",
		JDAnalysis: &domain.JDAnalysis{
			RoleName:    "Engineer",
			RawMarkdown: "# Engineer",
		},
	}
	resume := &domain.JSONResume{}

	result, err := Handler(context.Background(), c, "", app, resume)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Score != 85 {
		t.Errorf("expected score 85, got %d", result.Score)
	}
	if result.Likelihood != "high" {
		t.Errorf("expected 'high', got %q", result.Likelihood)
	}
	if result.ScoredAt.IsZero() {
		t.Error("expected ScoredAt to be set")
	}
}

func TestHandler_NoJDAnalysis(t *testing.T) {
	c := NewClient("http://localhost", "test", 10*time.Second)
	app := &domain.Application{JDURL: "https://example.com/job"}
	_, err := Handler(context.Background(), c, "", app, &domain.JSONResume{})
	if err == nil {
		t.Fatal("expected error when JDAnalysis is nil")
	}
}
