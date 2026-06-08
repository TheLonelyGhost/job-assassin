## 1. Dependencies and Domain Types

- [x] 1.1 Add `github.com/JohannesKaufmann/html-to-markdown` to `go.mod` and `go.sum`
- [x] 1.2 Create `internal/domain/ai.go` with `JDAnalysis` and `ResumeScore` types
- [x] 1.3 Add `JDAnalysis *JDAnalysis` and `ResumeScore *ResumeScore` fields (both `omitempty`) to `Application` in `internal/domain/application.go`

## 2. Config: AI Block Parsing

- [x] 2.1 Add `AIConfig` struct to `internal/config/server.go` with fields: `BaseURL` (string, required), `Model` (string, required), `SupportsTools` (bool, optional, default false), `Timeout` (time.Duration, optional, default 120s)
- [x] 2.2 Add `hclAIBlock` struct and wire it into `hclServerFile` as an optional block
- [x] 2.3 Parse `timeout` as a Go duration string; reject invalid values at startup with a descriptive error
- [x] 2.4 Validate `base_url` and `model` are non-empty when block is present; exit with error if either is missing
- [x] 2.5 Expose `AIConfig *AIConfig` on `ServerConfig`; set to `nil` when `ai {}` block is absent
- [x] 2.6 Write tests for AI block parsing: absent block, valid block, missing base_url, missing model, invalid timeout

## 3. LLM Package: HTTP Client

- [x] 3.1 Create `internal/llm/client.go` with `Client` struct holding `baseURL`, `model`, `timeout`
- [x] 3.2 Implement `ChatCompletion(ctx, req ChatRequest) (ChatResponse, error)` using stdlib `net/http` and `encoding/json`
- [x] 3.3 Implement synchronous tool-call loop in `ChatCompletion`: if response contains `tool_calls`, execute each tool, append results to messages, and re-send until no tool calls or max 5 iterations
- [x] 3.4 Handle HTTP error responses (non-2xx) as descriptive errors
- [x] 3.5 Apply `timeout` as the context deadline for each outbound LLM HTTP call
- [x] 3.6 Write unit tests for `ChatCompletion` using an `httptest.Server` stub (happy path, tool-call loop, timeout, error response)

## 4. LLM Package: Web Fetcher

- [x] 4.1 Create `internal/llm/fetch.go` with `FetchAsMarkdown(url string, timeout time.Duration) (string, error)`
- [x] 4.2 Issue HTTP GET with a browser-like `User-Agent` header and 30 s default fetch timeout (capped at the AI timeout)
- [x] 4.3 Detect `Content-Type: text/html` and convert to Markdown using `html-to-markdown`; return raw body for non-HTML responses
- [x] 4.4 Return descriptive errors for non-2xx responses and network failures
- [x] 4.5 Write unit tests using `httptest.Server` (HTML page, non-HTML response, non-2xx, timeout)

## 5. LLM Package: Agent Prompts

- [x] 5.1 Create `internal/llm/prompts.go` with exported system prompt constants/functions for Hitman, Ghostwriter, and Handler
- [x] 5.2 Hitman prompt: instructs LLM to extract `required_skills`, `preferred_skills`, `qualifications`, `keywords`, `company_name`, `role_name` from the provided Markdown; requires JSON output matching `JDAnalysis` schema (excluding `raw_markdown` and `analyzed_at`)
- [x] 5.3 Ghostwriter prompt: instructs LLM to produce a tailored `JSONResume` document from the provided master resume and job description analysis; requires JSON output matching JSON Resume v1.0.0 schema
- [x] 5.4 Handler prompt: instructs LLM to score the provided resume against the job description on a 0–100 scale; requires JSON output matching `ResumeScore` schema (excluding `scored_at`)

## 6. LLM Package: Agent Implementations

- [x] 6.1 Create `internal/llm/agents.go` with `Hitman`, `Ghostwriter`, and `Handler` functions
- [x] 6.2 `Hitman(ctx, client, app, supportsTools, fetchFn)`: fetch JD URL (or pass tool def if supportsTools), call LLM, unmarshal JDAnalysis, set `RawMarkdown` and `AnalyzedAt`
- [x] 6.3 `Ghostwriter(ctx, client, app, masterResume)`: build message from JDAnalysis + master resume, call LLM, unmarshal JSONResume
- [x] 6.4 `Handler(ctx, client, app, resume)`: build message from JDAnalysis + resume, call LLM, unmarshal ResumeScore, set `ScoredAt`
- [x] 6.5 Return descriptive errors for LLM parse failures (HTTP 502 semantics surfaced to caller)
- [x] 6.6 Write unit tests for each agent using stubbed `Client` and `fetchFn`

## 7. Handler: Config and AI Endpoints

- [x] 7.1 Create `internal/handler/config.go` with `configHandler` that returns `{"ai_enabled": bool}` based on whether `AIConfig` is non-nil; register `GET /config` in `router.go`
- [x] 7.2 Create `internal/handler/ai.go` with `aiHandler` struct holding `store`, `aiConfig`, `llmClient`
- [x] 7.3 Implement `analyze` (Hitman): load app, return 503 if AI not configured, call `llm.Hitman`, persist `JDAnalysis` on app, return result
- [x] 7.4 Implement `draft` (Ghostwriter): load app, 503 if AI not configured, 422 if `jd_analysis` nil, load master resume, call `llm.Ghostwriter`, return `{"resume": ...}` (do not persist)
- [x] 7.5 Implement `score` (Handler): load app, 503 if AI not configured, 422 if `jd_analysis` nil, decode request body resume, call `llm.Handler`, persist `ResumeScore` on app, return result
- [x] 7.6 Update `NewRouter` in `router.go` to accept `*config.AIConfig` parameter and register all new routes
- [x] 7.7 Instantiate `llmClient` from `AIConfig` in `main.go` (or equivalent startup), pass to `NewRouter`
- [x] 7.8 Write handler tests for each endpoint covering: success, 404, 422 (where applicable), 503 (AI not configured), 502 (LLM error), 504 (timeout)

## 8. Application Editor: Backend Route

- [x] 8.1 Create `web/static/application-editor.html` as a new embedded asset (copy editor.html as starting point)
- [x] 8.2 Create handler method `serveApplicationEditor` in `internal/handler/editor.go` (or a new file) that returns 404 for unknown IDs and serves `application-editor.html` otherwise
- [x] 8.3 Register `GET /applications/{id}/editor` in `router.go`
- [x] 8.4 Write handler test: valid ID returns 200 with text/html; unknown ID returns 404

## 9. Application Editor: Frontend — Base Functionality

- [x] 9.1 On page load, extract application ID from URL path (`/applications/{id}/editor`)
- [x] 9.2 Issue `GET /applications/{id}` to load application; display inline error if fetch fails
- [x] 9.3 Pre-populate resume form with `app.resume` if present (reuse `populateForm` logic from editor.html)
- [x] 9.4 Add "Save to Application" button that calls `generateJSON()` and issues `PUT /applications/{id}` with `{"resume": <json>}`; display success/error feedback

## 10. Application Editor: Frontend — AI Panel

- [x] 10.1 On page load, issue `GET /config`; render AI panel only if `ai_enabled` is true
- [x] 10.2 Render read-only JD URL field populated from `app.jd_url`
- [x] 10.3 Render Hitman, Ghostwriter, and Handler buttons with a hidden loading spinner element
- [x] 10.4 Implement spinner show/hide and button disable/enable around all three agent calls
- [x] 10.5 Implement Hitman button: POST `/applications/{id}/analyze`; on success display JDAnalysis in collapsible results panel; on error display inline error
- [x] 10.6 Implement Ghostwriter button: POST `/applications/{id}/draft`; on success call `populateForm` with returned resume; on 422 display "Run Hitman first" error; on other error display inline error
- [x] 10.7 Implement Handler button: call `generateJSON()`, POST `/applications/{id}/score` with `{"resume": <json>}`; on success display ResumeScore in results panel; on 422 display "Run Hitman first" error; on other error display inline error

## 11. Index Page: Link to Application Editor

- [x] 11.1 Add an "Edit Resume" link/button in the application list row in `web/static/index.html` that navigates to `/applications/{id}/editor` for each application

## 12. OpenAPI Manifest Update

- [x] 12.1 Add `GET /config` to the OpenAPI manifest in `internal/handler/openapi.go` with response schema `{"ai_enabled": boolean}`
- [x] 12.2 Add `GET /applications/{id}/editor` to the manifest (HTML response, 200/404)
- [x] 12.3 Add `POST /applications/{id}/analyze` with response schema matching `JDAnalysis`; document 404, 422 (N/A), 502, 503, 504
- [x] 12.4 Add `POST /applications/{id}/draft` with response schema `{"resume": JSONResume}`; document 404, 422, 502, 503, 504
- [x] 12.5 Add `POST /applications/{id}/score` with request body schema `{"resume": JSONResume}` and response schema matching `ResumeScore`; document 400, 404, 422, 502, 503, 504

## 13. Documentation

- [x] 13.1 Create `docs/ai-agents.md` documenting the three agents, their preconditions, and the workflow
- [x] 13.2 Create `docs/ai-config.md` documenting the `ai {}` block fields with an example `server.hcl`
- [x] 13.3 Update `README.md` to reference the new AI capabilities and docs
- [x] 13.4 Update `docs/resume-editor.md` (or create it) to document `/applications/{id}/editor`

## 14. Verification

- [x] 14.1 Run `go build ./...` — no errors
- [x] 14.2 Run `task test` (or equivalent) — all tests pass, coverage ≥ 80%
- [x] 14.3 Run `gofmt -s -w .` — no diff
- [x] 14.4 Run `task lint` (golangci-lint, nilaway, govulncheck) — no issues
- [x] 14.5 Manual smoke test: start server with Ollama running locally, track a job, run all three agents end-to-end via the application editor
