## Purpose

Defines how the server automatically generates self-signed TLS credentials at startup when they are absent, ensuring the HTTPS listener can always start securely.

## Requirements

### Requirement: Auto-generate TLS credentials on first run
The system SHALL automatically generate self-signed TLS credentials under `<configDir>/tls/` when `<configDir>/tls/server.bundle.crt` or `<configDir>/tls/server.pem` is absent at startup. Generation SHALL produce five files: `root.pem`, `root.crt`, `server.pem`, `server.crt`, and `server.bundle.crt`. If both files already exist, generation SHALL be skipped entirely.

#### Scenario: Both credential files absent — generation runs
- **WHEN** neither `tls/server.bundle.crt` nor `tls/server.pem` exists in the config directory at startup
- **THEN** all five TLS files are generated and written to `tls/` before the server starts

#### Scenario: Only server.bundle.crt absent — generation runs
- **WHEN** `tls/server.pem` exists but `tls/server.bundle.crt` does not
- **THEN** all five TLS files are regenerated and written to `tls/`

#### Scenario: Only server.pem absent — generation runs
- **WHEN** `tls/server.bundle.crt` exists but `tls/server.pem` does not
- **THEN** all five TLS files are regenerated and written to `tls/`

#### Scenario: Both credential files present — generation skipped
- **WHEN** both `tls/server.bundle.crt` and `tls/server.pem` exist in the config directory
- **THEN** no new TLS files are generated and no warning is emitted

### Requirement: Warn when insecure self-signed credentials are generated
The system SHALL emit a structured `slog` warning-level log message when auto-generating TLS credentials, before starting the listener. The message SHALL clearly indicate that insecure self-signed certificates are in use.

#### Scenario: Warning emitted on generation
- **WHEN** TLS credential generation is triggered at startup
- **THEN** a `slog` warning is logged at level WARN before the server begins accepting connections

#### Scenario: No warning when credentials already exist
- **WHEN** both `tls/server.bundle.crt` and `tls/server.pem` already exist
- **THEN** no TLS-generation warning is logged

### Requirement: Root CA keypair — RSA 2048, valid 10 years
The system SHALL generate an RSA 2048-bit root CA private key (`root.pem`) and a self-signed root CA certificate (`root.crt`) with a validity period of 10 years from the time of generation. The root CA certificate SHALL have `IsCA = true` and key usage `CertSign` and `CRLSign`.

#### Scenario: Root CA generated with correct key size
- **WHEN** TLS credentials are auto-generated
- **THEN** `root.pem` contains an RSA private key of exactly 2048 bits

#### Scenario: Root CA certificate is self-signed and valid for 10 years
- **WHEN** TLS credentials are auto-generated
- **THEN** `root.crt` is a self-signed CA certificate valid for 10 years from generation time

### Requirement: Server keypair — RSA 2048, valid 45 days, signed by root CA
The system SHALL generate an RSA 2048-bit server private key (`server.pem`) and a server leaf certificate (`server.crt`) with a validity period of 45 days from the time of generation, signed by the root CA. The server certificate SHALL NOT be a CA certificate.

#### Scenario: Server key generated with correct key size
- **WHEN** TLS credentials are auto-generated
- **THEN** `server.pem` contains an RSA private key of exactly 2048 bits

#### Scenario: Server certificate valid for 45 days and signed by root CA
- **WHEN** TLS credentials are auto-generated
- **THEN** `server.crt` is a leaf certificate valid for 45 days from generation time, and verifies against `root.crt`

### Requirement: Server certificate SANs cover loopback addresses and localhost
The server leaf certificate SHALL include IP Subject Alternative Names for `127.0.0.1` and `::1`, and DNS Subject Alternative Names for `localhost` and `*.localhost`.

#### Scenario: IP SANs present
- **WHEN** TLS credentials are auto-generated
- **THEN** `server.crt` contains IP SANs for `127.0.0.1` and `::1`

#### Scenario: DNS SANs present
- **WHEN** TLS credentials are auto-generated
- **THEN** `server.crt` contains DNS SANs for `localhost` and `*.localhost`

### Requirement: Certificate bundle contains leaf followed by root CA
The system SHALL write `server.bundle.crt` as the PEM-encoded concatenation of `server.crt` followed by `root.crt`. This is the file used by the TLS listener.

#### Scenario: Bundle contains both certs in correct order
- **WHEN** TLS credentials are auto-generated
- **THEN** `server.bundle.crt` contains the server leaf cert PEM block followed immediately by the root CA cert PEM block

### Requirement: Private key files have permissions 0600
The system SHALL write `root.pem` and `server.pem` with file permissions `0600`. Public certificate files (`root.crt`, `server.crt`, `server.bundle.crt`) SHALL be written with permissions `0644`.

#### Scenario: Private key permissions enforced
- **WHEN** TLS credentials are auto-generated
- **THEN** `root.pem` and `server.pem` have file permissions `0600`

#### Scenario: Public cert permissions set
- **WHEN** TLS credentials are auto-generated
- **THEN** `root.crt`, `server.crt`, and `server.bundle.crt` have file permissions `0644`
