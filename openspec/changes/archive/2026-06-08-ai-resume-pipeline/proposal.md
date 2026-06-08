## Why

Job Assassin tracks job applications but provides no help writing or tailoring the resume for each one. Users must manually compare job descriptions against their master resume and craft a targeted document — a time-consuming, repetitive task that is well-suited to LLM assistance. Integrating a configurable, OpenAI-compatible LLM backend unlocks a three-stage AI pipeline directly inside the existing application editor workflow.

## What Changes

- New `ai {}` block in `server.hcl` configures an OpenAI-compatible LLM backend (base URL, model, optional tool-calling mode, timeout)
- New `GET /config` endpoint exposes server capabilities (including `ai_enabled`) to the frontend
- New `GET /applications/{id}/editor` route serves an application-scoped resume editor with AI controls
- Three new AI agent endpoints on applications: `POST /applications/{id}/analyze` (Hitman), `POST /applications/{id}/draft` (Ghostwriter), `POST /applications/{id}/score` (Handler)
- `Application` domain object gains two optional AI result fields: `jd_analysis` and `resume_score`
- New internal `llm` package: OpenAI-compatible HTTP client, HTML-to-Markdown web fetcher, and the three agent implementations
- Loading spinner shown in the editor UI during AI calls (which may take 10–60 s on local models)

## Capabilities

### New Capabilities

- `ai-config`: `ai {}` HCL block in `server.hcl`; `GET /config` endpoint; AI enablement semantics (block presence = enabled)
- `ai-agents`: Three AI agent HTTP endpoints (Hitman, Ghostwriter, Handler) and their domain types (`JDAnalysis`, `ResumeScore`)

### Modified Capabilities

- `server-config`: Adds the optional `ai {}` block with `base_url`, `model`, `supports_tools`, and `timeout` fields
- `resume-editor`: Adds `/applications/{id}/editor` as a second, application-scoped editor route with AI panel and "Save to Application" action; existing `/editor` is unchanged
- `web-ui`: Registers the new `/applications/{id}/editor` route and the `GET /config` endpoint
- `application-tracking`: `Application` object gains optional `jd_analysis` and `resume_score` fields; these are persisted as part of the flat-file record

## Impact

- **New Go dependency**: `github.com/JohannesKaufmann/html-to-markdown` (HTML→Markdown conversion for web fetching)
- **New internal packages**: `internal/llm/` (client, fetcher, agents, prompts)
- **New handler**: `internal/handler/ai.go`, `internal/handler/config.go`
- **New domain types**: `internal/domain/ai.go`
- **New config types**: `internal/config/server.go` extended
- **New static asset**: `web/static/application-editor.html`
- **API additive only**: No existing endpoints are modified; all new fields are `omitempty`
- **No breaking changes**
