## ADDED Requirements

### Requirement: HCL2 server configuration file
The system SHALL read an optional HCL2 configuration file at `$XDG_CONFIG_HOME/job-assassin/server.hcl` (falling back to `~/.config/job-assassin/server.hcl`) on startup to configure the HTTP listener. When the file is absent, default values SHALL apply without error.

#### Scenario: File absent — defaults apply
- **WHEN** no `server.hcl` file exists in the XDG config directory
- **THEN** the system starts successfully using the default address `127.0.0.1` and default port `8983`

#### Scenario: File present — values applied
- **WHEN** a valid `server.hcl` exists with a `listen` block specifying `address` and `port`
- **THEN** the server binds to the configured `address:port`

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
