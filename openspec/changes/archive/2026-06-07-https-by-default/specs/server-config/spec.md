## MODIFIED Requirements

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
