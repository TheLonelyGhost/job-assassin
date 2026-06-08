package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/thelonelyghost/job-assassin/internal/domain"
)

// FetchFn is a function type for fetching a URL and returning its content as text.
type FetchFn func(url string, timeout time.Duration) (string, error)

var webfetchToolDef = Tool{
	Type: "function",
	Function: ToolFunction{
		Name:        "webfetch",
		Description: "Fetch a web page and return its content as Markdown text",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"url":{"type":"string","description":"The URL to fetch"}},"required":["url"]}`),
	},
}

func stripMarkdownFences(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	idx := strings.Index(s, "\n")
	if idx != -1 {
		s = s[idx+1:]
	}
	if last := strings.LastIndex(s, "```"); last != -1 {
		s = s[:last]
	}
	return strings.TrimSpace(s)
}

// Hitman analyzes a job description URL and returns structured analysis.
func Hitman(ctx context.Context, client *Client, model string, app *domain.Application, supportsTools bool, fetch FetchFn) (*domain.JDAnalysis, error) {
	var userContent string

	var rawMarkdown string

	if supportsTools {
		var capturedMarkdown string
		toolHandler := func(name, arguments string) (string, error) {
			if name != "webfetch" {
				return "", fmt.Errorf("unknown tool: %s", name)
			}
			var args struct {
				URL string `json:"url"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("parse webfetch args: %w", err)
			}
			md, err := fetch(args.URL, client.timeout)
			if err != nil {
				return "", err
			}
			capturedMarkdown = md
			return md, nil
		}
		req := ChatRequest{
			Model: model,
			Messages: []Message{
				{Role: "system", Content: HitmanSystemPrompt},
				{Role: "user", Content: fmt.Sprintf("Analyze the job description at this URL: %s", app.JDURL)},
			},
			ResponseFormat: ResponseFormat{Type: "json_object"},
			Tools:          []Tool{webfetchToolDef},
		}
		content, err := client.ChatCompletion(ctx, req, toolHandler)
		if err != nil {
			return nil, err
		}
		userContent = content
		rawMarkdown = capturedMarkdown
	} else {
		md, err := fetch(app.JDURL, client.timeout)
		if err != nil {
			return nil, fmt.Errorf("fetch jd: %w", err)
		}
		rawMarkdown = md

		req := ChatRequest{
			Model: model,
			Messages: []Message{
				{Role: "system", Content: HitmanSystemPrompt},
				{Role: "user", Content: md},
			},
			ResponseFormat: ResponseFormat{Type: "json_object"},
		}
		content, err := client.ChatCompletion(ctx, req, nil)
		if err != nil {
			return nil, err
		}
		userContent = content
	}

	userContent = stripMarkdownFences(userContent)

	analysis := &domain.JDAnalysis{
		AnalyzedAt: time.Now().UTC(),
	}
	if err := json.Unmarshal([]byte(userContent), analysis); err != nil {
		return nil, fmt.Errorf("llm: parse jd analysis: %w", err)
	}
	analysis.RawMarkdown = rawMarkdown
	return analysis, nil
}

// Ghostwriter tailors a master resume to match a specific job description.
func Ghostwriter(ctx context.Context, client *Client, model string, app *domain.Application, masterResume *domain.MasterResume) (*domain.JSONResume, error) {
	if app.JDAnalysis == nil {
		return nil, fmt.Errorf("ghostwriter: jd analysis required")
	}

	analysisJSON, err := json.Marshal(app.JDAnalysis)
	if err != nil {
		return nil, fmt.Errorf("ghostwriter: marshal analysis: %w", err)
	}
	resumeJSON, err := json.Marshal(masterResume)
	if err != nil {
		return nil, fmt.Errorf("ghostwriter: marshal resume: %w", err)
	}

	userMsg := fmt.Sprintf("Job Description Analysis:\n%s\n\nMaster Resume (JSON Resume format):\n%s", string(analysisJSON), string(resumeJSON))

	req := ChatRequest{
		Model: model,
		Messages: []Message{
			{Role: "system", Content: GhostwriterSystemPrompt},
			{Role: "user", Content: userMsg},
		},
		ResponseFormat: ResponseFormat{Type: "json_object"},
	}

	content, err := client.ChatCompletion(ctx, req, nil)
	if err != nil {
		return nil, err
	}

	content = stripMarkdownFences(content)

	var resume domain.JSONResume
	if err := json.Unmarshal([]byte(content), &resume); err != nil {
		return nil, fmt.Errorf("llm: parse tailored resume: %w", err)
	}
	return &resume, nil
}

// Handler scores how well a resume matches a job description.
func Handler(ctx context.Context, client *Client, model string, app *domain.Application, resume *domain.JSONResume) (*domain.ResumeScore, error) {
	if app.JDAnalysis == nil {
		return nil, fmt.Errorf("handler: jd analysis required")
	}

	analysisJSON, err := json.Marshal(app.JDAnalysis)
	if err != nil {
		return nil, fmt.Errorf("handler: marshal analysis: %w", err)
	}
	resumeJSON, err := json.Marshal(resume)
	if err != nil {
		return nil, fmt.Errorf("handler: marshal resume: %w", err)
	}

	userMsg := fmt.Sprintf("Job Description Analysis:\n%s\n\nResume (JSON Resume format):\n%s", string(analysisJSON), string(resumeJSON))

	req := ChatRequest{
		Model: model,
		Messages: []Message{
			{Role: "system", Content: HandlerSystemPrompt},
			{Role: "user", Content: userMsg},
		},
		ResponseFormat: ResponseFormat{Type: "json_object"},
	}

	content, err := client.ChatCompletion(ctx, req, nil)
	if err != nil {
		return nil, err
	}

	content = stripMarkdownFences(content)

	score := &domain.ResumeScore{
		ScoredAt: time.Now().UTC(),
	}
	if err := json.Unmarshal([]byte(content), score); err != nil {
		return nil, fmt.Errorf("llm: parse resume score: %w", err)
	}
	return score, nil
}
