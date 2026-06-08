# Spec: AI Configuration

## Purpose

Defines the optional `ai {}` block in `server.hcl` and the `GET /config` endpoint that exposes server capability flags to the frontend.

## Requirements

### Requirement: Optional AI configuration block in server.hcl
The system SHALL read an optional `ai {}` block from `server.hcl`. When the block is present, AI features are enabled. When the block is absent, AI features are disabled and the system operates identically to its pre-AI behavior. No `enabled` field is required; block presence is the enablement signal.

#### Scenario: AI block absent — AI disabled
- **WHEN** `server.hcl` does not contain an `ai {}` block
- **THEN** the server starts successfully with AI features disabled

#### Scenario: AI block present — AI enabled
- **WHEN** `server.hcl` contains a valid `ai {}` block with `base_url` and `model`
- **THEN** the server starts successfully with AI features enabled

#### Scenario: AI block present — invalid base_url
- **WHEN** `server.hcl` contains an `ai {}` block with a `base_url` that is not a valid URL
- **THEN** the system exits with a descriptive error message before binding

#### Scenario: AI block present — missing required fields
- **WHEN** `server.hcl` contains an `ai {}` block without a `base_url` or without a `model`
- **THEN** the system exits with a descriptive error message before binding

### Requirement: AI block base_url field
The `ai {}` block SHALL require a `base_url` string field containing the base URL of an OpenAI-compatible API (e.g., `http://localhost:11434/v1`).

#### Scenario: Ollama base URL accepted
- **WHEN** `ai { base_url = "http://localhost:11434/v1" }` is configured
- **THEN** the system directs all LLM calls to `http://localhost:11434/v1/chat/completions`

#### Scenario: LiteLLM base URL accepted
- **WHEN** `ai { base_url = "http://localhost:4000/v1" }` is configured
- **THEN** the system directs all LLM calls to `http://localhost:4000/v1/chat/completions`

### Requirement: AI block model field
The `ai {}` block SHALL require a `model` string field naming the default model to use for all LLM calls. This value serves as the fallback for any agent that does not have a per-agent model override configured.

#### Scenario: Model name passed through to LLM API
- **WHEN** `ai { model = "qwen2.5:14b" }` is configured and no per-agent model override is set
- **THEN** all chat completion requests include `"model": "qwen2.5:14b"`

### Requirement: Per-agent model overrides
The `ai {}` block SHALL accept optional `hitman {}`, `ghostwriter {}`, and `handler {}` sub-blocks, each accepting a `model` string field. When a sub-block's `model` field is set, that agent uses the specified model instead of the top-level `ai.model`. When a sub-block is absent or its `model` field is empty, the agent falls back to the top-level `ai.model`.

#### Scenario: Hitman override — model used for Hitman only
- **WHEN** `ai { model = "qwen2.5:14b" hitman { model = "llama3.1:70b" } }` is configured
- **THEN** Hitman sends `"model": "llama3.1:70b"` and Ghostwriter and Handler each send `"model": "qwen2.5:14b"`

#### Scenario: Ghostwriter override — model used for Ghostwriter only
- **WHEN** `ai { model = "qwen2.5:14b" ghostwriter { model = "mistral:latest" } }` is configured
- **THEN** Ghostwriter sends `"model": "mistral:latest"` and Hitman and Handler each send `"model": "qwen2.5:14b"`

#### Scenario: Handler override — model used for Handler only
- **WHEN** `ai { model = "qwen2.5:14b" handler { model = "phi3:medium" } }` is configured
- **THEN** Handler sends `"model": "phi3:medium"` and Hitman and Ghostwriter each send `"model": "qwen2.5:14b"`

#### Scenario: All agents overridden independently
- **WHEN** `ai { model = "default-model" hitman { model = "model-a" } ghostwriter { model = "model-b" } handler { model = "model-c" } }` is configured
- **THEN** Hitman uses `"model-a"`, Ghostwriter uses `"model-b"`, and Handler uses `"model-c"`

#### Scenario: Agent sub-block absent — falls back to top-level model
- **WHEN** `ai { model = "qwen2.5:14b" }` is configured with no sub-blocks
- **THEN** all three agents use `"model": "qwen2.5:14b"`

#### Scenario: Agent sub-block present but model empty — falls back to top-level model
- **WHEN** an agent sub-block is present but its `model` field is not set
- **THEN** that agent falls back to the top-level `ai.model`

### Requirement: AI block supports_tools field
The `ai {}` block SHALL accept an optional boolean `supports_tools` field (default `false`). When `true`, the server exposes a `webfetch` tool definition to the LLM during Hitman calls and executes tool-call responses in a synchronous loop. When `false` or absent, the server fetches the JD URL itself and passes the result as message content.

#### Scenario: supports_tools absent — fetch-first mode
- **WHEN** `ai {}` block does not include `supports_tools`
- **THEN** the server fetches the JD URL, converts it to Markdown, and passes the Markdown as a user message

#### Scenario: supports_tools false — fetch-first mode
- **WHEN** `ai { supports_tools = false }` is configured
- **THEN** the server fetches the JD URL, converts it to Markdown, and passes the Markdown as a user message

#### Scenario: supports_tools true — tool-calling mode
- **WHEN** `ai { supports_tools = true }` is configured
- **THEN** the server includes a `webfetch` tool definition in the LLM request and executes any tool calls returned by the model before collecting the final response

### Requirement: AI block timeout field
The `ai {}` block SHALL accept an optional `timeout` string field in Go duration format (e.g., `"120s"`, `"2m"`), defaulting to `"120s"` when absent. This timeout applies to each individual LLM HTTP call.

#### Scenario: Timeout absent — default applied
- **WHEN** `ai {}` block does not include `timeout`
- **THEN** each LLM call is subject to a 120-second timeout

#### Scenario: Timeout configured — applied to LLM calls
- **WHEN** `ai { timeout = "60s" }` is configured
- **THEN** each LLM call is subject to a 60-second timeout

#### Scenario: LLM call exceeds timeout
- **WHEN** an LLM call does not return a response within the configured timeout
- **THEN** the corresponding agent endpoint returns HTTP 504 with a descriptive error

#### Scenario: Invalid timeout string rejected
- **WHEN** `ai { timeout = "not-a-duration" }` is configured
- **THEN** the system exits with a descriptive error message before binding

### Requirement: GET /config endpoint
The system SHALL serve a `GET /config` endpoint that returns a JSON object with server capability flags. The `ai_enabled` flag SHALL be `true` when the `ai {}` block is present in `server.hcl` and `false` otherwise.

#### Scenario: AI enabled
- **WHEN** a GET request is made to `/config` and the `ai {}` block is present
- **THEN** the system returns HTTP 200 with `{"ai_enabled": true}`

#### Scenario: AI disabled
- **WHEN** a GET request is made to `/config` and the `ai {}` block is absent
- **THEN** the system returns HTTP 200 with `{"ai_enabled": false}`
