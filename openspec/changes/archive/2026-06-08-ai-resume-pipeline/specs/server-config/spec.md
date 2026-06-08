## ADDED Requirements

### Requirement: Optional AI configuration block
The system SHALL accept an optional `ai {}` block in `server.hcl` with the following fields: `base_url` (required string), `model` (required string), `supports_tools` (optional boolean, default `false`), and `timeout` (optional Go duration string, default `"120s"`). When the `ai {}` block is absent, AI features are disabled and the server behaves identically to its pre-AI state.

#### Scenario: AI block absent — server starts normally
- **WHEN** `server.hcl` does not contain an `ai {}` block
- **THEN** the server starts successfully without AI features

#### Scenario: AI block present with required fields — server starts with AI enabled
- **WHEN** `server.hcl` contains `ai { base_url = "http://localhost:11434/v1" model = "qwen2.5:14b" }`
- **THEN** the server starts successfully with AI features enabled

#### Scenario: AI block missing base_url — rejected at startup
- **WHEN** `server.hcl` contains an `ai {}` block without `base_url`
- **THEN** the system exits with a descriptive error before binding

#### Scenario: AI block missing model — rejected at startup
- **WHEN** `server.hcl` contains an `ai {}` block without `model`
- **THEN** the system exits with a descriptive error before binding

#### Scenario: AI block with invalid timeout — rejected at startup
- **WHEN** `server.hcl` contains `ai { timeout = "not-a-duration" }`
- **THEN** the system exits with a descriptive error before binding

#### Scenario: AI block with supports_tools — accepted
- **WHEN** `server.hcl` contains `ai { supports_tools = true }`
- **THEN** the server starts successfully and uses tool-calling mode for Hitman
