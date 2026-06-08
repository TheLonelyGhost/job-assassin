## Context

The server currently listens with `http.ListenAndServe` — plain HTTP, no encryption. HTTP/2 requires TLS, and many browser security features (Service Workers, Secure cookies, mixed-content policies) require an HTTPS origin. Making TLS the only mode unblocks these capabilities for the web UI. Since this is a locally-installed tool with no central certificate authority, credentials must be auto-generated from stdlib crypto primitives at first run.

The config directory (`$XDG_CONFIG_HOME/job-assassin`, defaulting to `~/.config/job-assassin`) already holds `server.hcl`. The `tls/` subdirectory will live adjacent to it. No new HCL fields are needed; the TLS paths are always conventional.

## Goals / Non-Goals

**Goals:**
- Always-on TLS with no HTTP fallback
- Zero-friction first run: credentials auto-generated if absent
- Structured warning via `slog` when insecure self-signed credentials are generated
- All crypto via Go stdlib (`crypto/rsa`, `crypto/x509`, `crypto/rand`, `encoding/pem`)
- Private keys written `0600`; public material written `0644`

**Non-Goals:**
- Certificate rotation or renewal
- User-supplied CA or custom certificate paths
- Password-protected private keys
- Browser/OS trust store installation
- Intermediate CA (two-tier only: root CA signs server leaf directly)

## Decisions

### Decision: New `internal/tls` package for all PKI logic

All certificate and key generation lives in `internal/tls`, not in `internal/config`. The config package resolves paths; the tls package generates material at those paths.

*Alternatives considered:*
- `internal/config/tls.go` — simpler wiring but conflates configuration parsing with crypto operations, making the config package harder to test in isolation.

### Decision: `EnsureTLS(configDir string, logger *slog.Logger) error` as the single entry point

`cmd/serve.go` calls `tls.EnsureTLS(cfgDir, logger)` once before starting the server. Internally it checks whether both `tls/server.bundle.crt` and `tls/server.pem` already exist; only if either is absent does it run generation and emit the warning. This keeps `serve.go` simple and the generation logic self-contained.

*Alternatives considered:*
- Separate `NeedsTLS()` check + `Generate()` call in `serve.go` — splits logic that should be atomic and requires `serve.go` to know internal details.

### Decision: `*slog.Logger` constructed in `serve.go` and passed into `internal/tls`

`serve.go` constructs a `*slog.Logger` (writing to stderr, default text handler) and passes it to `EnsureTLS`. This keeps the tls package free of I/O decisions and makes it straightforward to inject a no-op logger in tests.

### Decision: Certificate validity — 10 years for root CA, 45 days for server leaf

Root CA is long-lived since it is not rotated. Server leaf is 45 days — aligned with impending browser maximum certificate validity requirements (CA/Browser Forum ballot moving toward 47-day max). No rotation mechanism is in scope; users who hit expiry must delete `tls/` and restart.

### Decision: Certificate bundle = leaf cert PEM + root CA cert PEM, concatenated

`server.bundle.crt` is written as `server.crt` content followed by `root.crt` content in a single file. This is the standard Go TLS chain format expected by `tls.LoadX509KeyPair`.

### Decision: IP SANs `127.0.0.1` and `::1`; DNS SANs `localhost` and `*.localhost`

Covers all typical local-access patterns regardless of whether the caller uses IPv4 loopback, IPv6 loopback, or the `localhost` hostname. `*.localhost` covers subdomains like `api.localhost` if used by the web UI.

### Decision: RSA 2048 for both root CA and server key

Matches the stated requirement. RSA 2048 is adequate for a local trust anchor that is never transmitted to external parties.

## Risks / Trade-offs

- **Server cert expires in 45 days with no auto-renewal** → Users must manually delete `tls/` and restart to regenerate. The warning log at generation time is the only signal. A future change could add expiry detection and warning on startup.
- **Root CA private key (`root.pem`) is unencrypted on disk at `0600`** → Acceptable for a local dev/personal tool; the threat model does not include multi-user systems. Document this clearly in the warning log message.
- **Deleting only one of the two files triggers full regeneration** → Root CA and server cert are always regenerated together. This keeps the logic simple at the cost of discarding a still-valid root CA. Partial state (e.g., valid root + expired server) is not handled.
- **Non-loopback bind address** → If `server.hcl` sets `address = "0.0.0.0"`, the server will be reachable on LAN but the cert only covers loopback SANs. Clients on other IPs will see a SAN mismatch. This is out of scope; the cert design is intentionally loopback-only.

## Migration Plan

First run after upgrade: `EnsureTLS` finds no `tls/server.bundle.crt` or `tls/server.pem`, generates all five files, logs a warning, then starts the HTTPS server normally. No manual steps required.

Rollback: not applicable — if TLS generation fails the server exits with an error. Partial writes are possible (files are written sequentially via `os.WriteFile`), but the existence check on `server.bundle.crt` and `server.pem` will trigger full regeneration on the next run, self-healing any partial state.
