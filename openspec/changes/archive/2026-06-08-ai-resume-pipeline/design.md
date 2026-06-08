## Context

Job Assassin is a local HTTPS server (Go stdlib, no framework) with a flat-file store, an embedded web UI (plain HTML + vanilla JS), and an HCL config file. It has no existing LLM integration and a minimal dependency set (HCL parser, JSON schema validator). The application domain object already carries a `jd_url` field and an optional `resume` field — the raw material for the AI pipeline. The resume editor at `/editor` is a standalone form with no application context.

The change adds a three-stage AI pipeline: (1) fetch and parse a job description into structured data, (2) tailor the master resume for that job, and (3) score the tailored resume against the job description. Each stage maps to one LLM call. The pipeline is surfaced in a new application-scoped editor at `/applications/{id}/editor`.

## Goals / Non-Goals

**Goals:**
- Enable any OpenAI-compatible backend (Ollama, LiteLLM, OpenAI) via `server.hcl`
- Three explicit agent actions the user triggers one at a time from the editor UI
- JD web fetching done server-side (HTML→Markdown), with optional LLM tool-calling mode for models that support it
- Graceful degradation: app fully functional when `ai {}` block is absent
- Loading spinner during AI calls; configurable per-call timeout
- Ghostwriter and Handler require Hitman to have run first (enforced at the HTTP layer)
- All new API fields are `omitempty`; no breaking changes to existing endpoints

**Non-Goals:**
- Streaming LLM responses to the browser (synchronous response only)
- Background job queuing or async polling
- Multi-model routing or per-agent model overrides
- Automatic re-running agents when JD URL or master resume changes
- Any cloud-specific auth (API keys go in `base_url` as standard OpenAI-compat convention or left to the proxy)

## Decisions

### Decision 1: Fetch-first vs. tool-calling for web fetch

**Chosen:** Fetch-first by default (`supports_tools = false`). Server fetches the JD URL, converts HTML to Markdown, and passes the Markdown as a user message. When `supports_tools = true`, the server exposes a `webfetch` tool definition to the LLM and executes calls in a synchronous tool-call loop.

**Rationale:** Most local models (Qwen 2.5, Llama 3.x) have inconsistent tool-calling quality in quantized form. Fetch-first works with any model, requires no special model capability, and is simpler to implement and test. Tool-calling is an opt-in upgrade for users with models that handle it well.

**Alternative considered:** Always use tool-calling. Rejected because it excludes non-tool-capable models and adds implementation complexity for the common case.

### Decision 2: Single LLM client using stdlib `net/http`

**Chosen:** A thin `internal/llm/client.go` using only `net/http` and `encoding/json`. No SDK.

**Rationale:** The OpenAI-compat `/v1/chat/completions` API is a simple JSON POST. An SDK adds a dependency with its own update cycle and potential incompatibilities with Ollama/LiteLLM quirks. A bespoke 100-line client is fully auditable and covers exactly what's needed (chat completion, JSON mode, tool-call loop).

**Alternative considered:** `github.com/sashabaranov/go-openai`. Rejected due to unnecessary surface area and another `go.mod` entry.

### Decision 3: One new Go dependency for HTML→Markdown

**Chosen:** `github.com/JohannesKaufmann/html-to-markdown` for the server-side web fetcher.

**Rationale:** No Go stdlib equivalent exists. This library is the most mature and actively maintained Go equivalent of the TypeScript `turndown` library used in opencode's webfetch. It strips scripts/styles, preserves structure, and handles encoding. The alternative (`golang.org/x/net/html` + manual walker) would require significant bespoke code and is less robust.

**Alternative considered:** `k3a/html2text`. Rejected — it strips all Markdown-meaningful formatting (headings, lists), producing flat text that loses structural signal useful to the LLM.

### Decision 4: `DraftResume` (Ghostwriter output) is not persisted

**Chosen:** Ghostwriter returns the tailored `JSONResume` in the HTTP response body. The frontend populates the editor form with it. The user edits and then explicitly saves via "Save to Application" (`PUT /applications/{id}`).

**Rationale:** The draft is an intermediate artifact for the user to review and refine, not a ground-truth record. Persisting it would require another field on `Application`, complicate the data model, and create confusion about which resume is "the" resume. The explicit save action preserves user agency.

**Alternative considered:** Persisting `draft_resume` as a separate field alongside `resume`. Rejected — two resume fields on Application creates ambiguity about which one is used for scoring and display.

### Decision 5: `/applications/{id}/editor` as a separate HTML file

**Chosen:** A new `web/static/application-editor.html` served by a new handler, distinct from `web/static/editor.html`.

**Rationale:** The two pages share ~70% of their form HTML but have genuinely different behavior: the application editor loads application data on mount, has a read-only JD URL display, has an AI panel (conditionally), and has a "Save to Application" button. A single file with heavy `if (hasAppContext)` branching is harder to read and test than two clean files. The shared JS form logic (card management, `generateJSON`, `validateResume`, etc.) is duplicated but remains vanilla JS — no build step is introduced.

**Alternative considered:** Single `editor.html` with `?app=id` query param and conditional rendering. Rejected — the branching logic would make both the HTML and the JS harder to reason about and test.

### Decision 6: `ai {}` block presence implies enablement

**Chosen:** If the `ai {}` block is present in `server.hcl`, AI is enabled. No separate `enabled = true/false` field. `AIConfig` is `nil` when the block is absent.

**Rationale:** Simpler mental model. To disable AI, remove the block or comment it out. An `enabled = false` within a present block adds a confusing double-negative state.

### Decision 7: Ghostwriter requires Hitman (HTTP 422 if not run)

**Chosen:** `POST /applications/{id}/draft` returns HTTP 422 with a descriptive error if `app.JDAnalysis == nil`.

**Rationale:** Ghostwriter needs the parsed JD (including the cached `RawMarkdown`) to produce a meaningful tailored resume. Running it without JD analysis would force a blind fetch, duplicate Hitman's work, or produce a generic result. Explicit sequencing with a clear error message is better than silent auto-chaining.

**Same applies to Handler:** `POST /applications/{id}/score` returns HTTP 422 if `app.JDAnalysis == nil`.

### Decision 8: Handler scores request-body resume, not persisted resume

**Chosen:** `POST /applications/{id}/score` accepts `{"resume": {...}}` in the request body and scores that content. It does not read `app.Resume`.

**Rationale:** The user may have run Ghostwriter and edited the draft in the form without saving. Scoring the unsaved form content is the primary use case (pre-save quality check). The frontend calls `generateJSON()` and includes it in the score request. `ResumeScore` is persisted on the application after scoring.

### Decision 9: `RawMarkdown` stored on `JDAnalysis`

**Chosen:** The Markdown text fetched from the JD URL is stored as `JDAnalysis.RawMarkdown`.

**Rationale:** Ghostwriter and Handler both need the full JD text. Storing it avoids re-fetching (JD pages can go offline or change), keeps the three agents independent after Hitman runs, and makes the application record self-contained.

### Decision 10: `GET /config` returns capability flags

**Chosen:** `GET /config` returns `{"ai_enabled": true|false}` (and is extensible for future capability flags).

**Rationale:** The application editor needs to know at page-load time whether to render the AI panel. Server-side capability discovery via a config endpoint is cleaner than baking a build-time flag into the HTML or trying to infer from a failed AI call.

## Risks / Trade-offs

**Long-running requests (10–60 s for local LLMs)** → Mitigation: configurable `timeout` field in `ai {}` block (default 120 s); browser connection stays open during the call; loading spinner gives user feedback. Go's stdlib HTTP server handles long-lived connections fine on a local machine.

**JS-rendered job description pages (LinkedIn, Workday)** → Mitigation: server-side fetch with a browser-like `User-Agent` handles most static and server-rendered JD pages. JS-heavy SPAs will produce incomplete Markdown. Users can work around this by providing a plain-text or PDF version of the JD (future: `jd_text` field on Application). This is a known limitation, not a blocker.

**LLM structured output quality varies by model** → Mitigation: use `response_format: {"type": "json_object"}` (supported by Ollama and OpenAI-compat APIs) and well-crafted system prompts with explicit JSON schema in the prompt. Parse errors from malformed LLM output return HTTP 502 with a descriptive message.

**HTML→Markdown one new dependency** → Mitigation: `JohannesKaufmann/html-to-markdown` is stable (v2), actively maintained, and MIT licensed. It has no transitive dependencies beyond `golang.org/x/net`.

**Duplicated editor form JS** → Mitigation: both editor pages are plain HTML files. Accepted trade-off for simplicity (no build step). If the form logic grows significantly, extracting shared JS to a third embedded file is straightforward.

**`RawMarkdown` storage size** → A typical job description is 2–8 KB as Markdown. Storing it on every application with a completed Hitman run adds negligible storage. The flat-file store writes one JSON file per application, so there is no schema migration concern.

## Migration Plan

All changes are additive:
- New `jd_analysis` and `resume_score` fields on `Application` are `omitempty` — existing application JSON files on disk are read without error; missing fields deserialize to `nil`
- New routes do not conflict with existing routes
- `server.hcl` without `ai {}` continues to work exactly as before
- No data migration required

Rollback: removing the `ai {}` block from `server.hcl` disables AI features. The new fields on stored applications are inert without AI enabled.

## Open Questions

_None remaining. All design decisions made during exploration._
