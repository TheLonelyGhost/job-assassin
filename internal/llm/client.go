package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const maxToolIterations = 5

// Message represents a single message in a chat conversation.
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
}

// ToolCall represents a request from the model to invoke a tool.
type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function ToolCallFunction `json:"function"`
}

// ToolCallFunction holds the name and arguments for a tool invocation.
type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Tool defines a function that the model may call.
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction describes a callable function's schema.
type ToolFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// ResponseFormat specifies the expected response format (e.g. JSON).
type ResponseFormat struct {
	Type string `json:"type"`
}

// ChatRequest is the request body sent to the chat completions API.
type ChatRequest struct {
	Model          string         `json:"model"`
	Messages       []Message      `json:"messages"`
	ResponseFormat ResponseFormat `json:"response_format"`
	Tools          []Tool         `json:"tools,omitempty"`
	Stream         bool           `json:"stream"`
}

// Choice represents a single completion choice returned by the API.
type Choice struct {
	Message Message `json:"message"`
}

// ChatResponse is the response body from the chat completions API.
type ChatResponse struct {
	Choices []Choice `json:"choices"`
}

// ToolHandler processes a tool call and returns its result.
type ToolHandler func(name, arguments string) (string, error)

// Client is an OpenAI-compatible chat completion client.
type Client struct {
	baseURL    string
	model      string
	timeout    time.Duration
	httpClient *http.Client
}

// NewClient creates a new LLM client with the given endpoint and model.
func NewClient(baseURL, model string, timeout time.Duration) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		model:      model,
		timeout:    timeout,
		httpClient: &http.Client{},
	}
}

// ChatCompletion sends a chat request and handles tool call iterations.
func (c *Client) ChatCompletion(ctx context.Context, req ChatRequest, toolHandler ToolHandler) (string, error) {
	if req.Model == "" {
		req.Model = c.model
	}
	req.Stream = false

	for i := 0; i < maxToolIterations; i++ {
		callCtx, cancel := context.WithTimeout(ctx, c.timeout)
		resp, err := c.doRequest(callCtx, req)
		cancel()
		if err != nil {
			return "", err
		}

		if len(resp.Choices) == 0 {
			return "", fmt.Errorf("llm: empty choices in response")
		}
		msg := resp.Choices[0].Message

		if len(msg.ToolCalls) == 0 {
			return msg.Content, nil
		}

		if toolHandler == nil {
			return "", fmt.Errorf("llm: model returned tool calls but no tool handler provided")
		}

		req.Messages = append(req.Messages, msg)
		for _, tc := range msg.ToolCalls {
			result, err := toolHandler(tc.Function.Name, tc.Function.Arguments)
			if err != nil {
				result = fmt.Sprintf("error: %s", err.Error())
			}
			req.Messages = append(req.Messages, Message{
				Role:       "tool",
				Content:    result,
				ToolCallID: tc.ID,
			})
		}
	}

	return "", fmt.Errorf("llm: exceeded maximum tool call iterations (%d)", maxToolIterations)
}

func (c *Client) doRequest(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("llm: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("llm: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("llm: http request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errBody struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errBody)
		if errBody.Error.Message != "" {
			return nil, fmt.Errorf("llm: api error %d: %s", resp.StatusCode, errBody.Error.Message)
		}
		return nil, fmt.Errorf("llm: api error %d", resp.StatusCode)
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, fmt.Errorf("llm: decode response: %w", err)
	}
	return &chatResp, nil
}
