package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func makeResponse(content string) ChatResponse {
	return ChatResponse{Choices: []Choice{{Message: Message{Role: "assistant", Content: content}}}}
}

func makeToolCallResponse(id, name, args string) ChatResponse {
	return ChatResponse{Choices: []Choice{{Message: Message{
		Role: "assistant",
		ToolCalls: []ToolCall{{
			ID:       id,
			Type:     "function",
			Function: ToolCallFunction{Name: name, Arguments: args},
		}},
	}}}}
}

func TestChatCompletion_HappyPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(makeResponse(`{"result":"ok"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-model", 10*time.Second)
	content, err := c.ChatCompletion(context.Background(), ChatRequest{
		Messages:       []Message{{Role: "user", Content: "hello"}},
		ResponseFormat: ResponseFormat{Type: "json_object"},
	}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(content, "ok") {
		t.Errorf("unexpected content: %q", content)
	}
}

func TestChatCompletion_ToolCallLoop(t *testing.T) {
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		callCount++
		if callCount == 1 {
			_ = json.NewEncoder(w).Encode(makeToolCallResponse("tc1", "webfetch", `{"url":"https://example.com"}`))
		} else {
			_ = json.NewEncoder(w).Encode(makeResponse(`{"done":true}`))
		}
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-model", 10*time.Second)
	handlerCalled := false
	content, err := c.ChatCompletion(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "fetch it"}},
	}, func(name, args string) (string, error) {
		handlerCalled = true
		if name != "webfetch" {
			t.Errorf("unexpected tool name: %s", name)
		}
		return "# Example Page", nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !handlerCalled {
		t.Error("tool handler was not called")
	}
	if callCount != 2 {
		t.Errorf("expected 2 LLM calls, got %d", callCount)
	}
	if !strings.Contains(content, "done") {
		t.Errorf("unexpected content: %q", content)
	}
}

func TestChatCompletion_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"server exploded"}}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-model", 10*time.Second)
	_, err := c.ChatCompletion(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "hi"}},
	}, nil)
	if err == nil {
		t.Fatal("expected error for 500 response")
	}
	if !strings.Contains(err.Error(), "server exploded") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestChatCompletion_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		_ = json.NewEncoder(w).Encode(makeResponse("too late"))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-model", 50*time.Millisecond)
	_, err := c.ChatCompletion(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "hi"}},
	}, nil)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestChatCompletion_EmptyChoices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ChatResponse{Choices: []Choice{}})
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-model", 10*time.Second)
	_, err := c.ChatCompletion(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "hi"}},
	}, nil)
	if err == nil {
		t.Fatal("expected error for empty choices")
	}
}
