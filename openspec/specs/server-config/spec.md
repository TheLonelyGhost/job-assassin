## Purpose

Defines how the server reads and validates its HCL2 configuration file to configure the HTTPS listener.

## Requirements

### Requirement: HCL2 server configuration file
The system SHALL read an optional HCL2 configuration file at `$XDG_CONFIG_HOME/job-assassin/server.hcl` (falling back to `~/.config/job-assassin/server.hcl`) on startup to configure the HTTPS listener. When the file is absent, default values SHALL apply without error.

#### Scenario: File absent — defaults apply
- **WHEN** no `server.hcl` file exists in the XDG config directory
- **THEN** the system starts successfully using the default address `127.0.0.1` and default port `8983`

#### Scenario: File present — values applied
- **WHEN** a valid `server.hcl` exists with a `listen` block specifying `address` and `port`
- **THEN** the server binds to the configured `address:port` over TLS

#### Scenario: File present — partial fields
- **WHEN** `server.hcl` exists but only `port` is set (no `address`)
- **THEN** `address` defaults to `127.0.0.1` and the configured `port` is used

### Requirement: Configurable listen address
The system SHALL accept any valid IPv4 or IPv6 address string as `listen.address`. The default SHALL be `127.0.0.1` (IPv4 loopback). Any value that is not a valid IP address SHALL be rejected with a descriptive error at startup.

#### Scenario: IPv4 loopback accepted
- **WHEN** `server.hcl` contains `listen { address = "127.0.0.1" }`
- **THEN** the server binds to `127.0.0.1:<port>`

#### Scenario: IPv6 loopback accepted
- **WHEN** `server.hcl` contains `listen { address = "::1" }`
- **THEN** the server binds to `[::1]:<port>`

#### Scenario: Non-loopback IPv4 accepted
- **WHEN** `server.hcl` contains `listen { address = "0.0.0.0" }`
- **THEN** the server binds to `0.0.0.0:<port>`

#### Scenario: Non-loopback IPv6 accepted
- **WHEN** `server.hcl` contains `listen { address = "::" }`
- **THEN** the server binds to `[::]:<port>`

#### Scenario: Invalid address string rejected
- **WHEN** `server.hcl` contains `listen { address = "not-an-ip" }` or any non-IP value
- **THEN** the system exits with a descriptive error message before binding

### Requirement: Configurable listen port
The system SHALL accept a `listen.port` value between 1 and 65535. The default port SHALL be `8983`. Values outside this range SHALL be rejected with a descriptive error at startup.

#### Scenario: Custom port applied
- **WHEN** `server.hcl` contains `listen { port = 9000 }`
- **THEN** the server binds to `<address>:9000`

#### Scenario: Default port used when omitted
- **WHEN** `server.hcl` contains a `listen` block without a `port` field
- **THEN** the server binds to `<address>:8983`

#### Scenario: Port out of range rejected
- **WHEN** `server.hcl` contains `listen { port = 0 }` or `listen { port = 99999 }`
- **THEN** the system exits with a descriptive error message before binding

### Requirement: Invalid HCL syntax rejected
The system SHALL reject a malformed `server.hcl` file with a descriptive parse error at startup, without starting the HTTP listener.

#### Scenario: Malformed HCL
- **WHEN** `server.hcl` contains invalid HCL syntax
- **THEN** the system exits with a descriptive error indicating the file and parse failure

### Requirement: Optional AI configuration block
The system SHALL accept an optional `ai {}` block in `server.hcl` with the following fields: `base_url` (required string), `model` (required string, default model for all agents), `supports_tools` (optional boolean, default `false`), `timeout` (optional Go duration string, default `"120s"`), and optional `hitman {}`, `ghostwriter {}`, and `handler {}` sub-blocks each accepting a `model` string field to override the default model for that agent. When the `ai {}` block is absent, AI features are disabled and the server behaves identically to its pre-AI state.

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

#### Scenario: AI block with per-agent model override — accepted
- **WHEN** `server.hcl` contains agent sub-blocks such as `ai { model = "default" hitman { model = "llama3.1:70b" } }`
- **THEN** the server starts successfully and routes each agent to its configured model
