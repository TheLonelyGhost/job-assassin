## Why

The web service currently runs over plain HTTP. HTTPS is required for HTTP/2 support and a range of browser security features (e.g., Service Workers, Secure cookies, mixed-content policies). Serving over HTTPS by default — with auto-generated self-signed credentials when none exist — establishes a consistent TLS baseline without requiring manual setup from users.

## What Changes

- The server now binds using `http.ListenAndServeTLS` instead of `http.ListenAndServe`; TLS is always on with no HTTP fallback
- On first run, if `tls/server.bundle.crt` or `tls/server.pem` are absent, the server auto-generates a full PKI (root CA + server leaf cert) under `$XDG_CONFIG_HOME/job-assassin/tls/`
- A `slog` warning is emitted whenever insecure self-signed credentials are auto-generated
- Server leaf certificate includes IP SANs for `127.0.0.1` and `::1`, and DNS SANs for `localhost` and `*.localhost`
- Root CA certificate validity is 10 years; server leaf certificate validity is 45 days (aligned with impending browser maximum validity requirements)
- Private key files (`root.pem`, `server.pem`) are written with permissions `0600`; public files use `0644`
- Certificate bundle (`server.bundle.crt`) is the PEM concatenation of leaf cert followed by root CA cert

## Capabilities

### New Capabilities

- `tls-credential-bootstrap`: Auto-generation of self-signed TLS credentials (root CA keypair and server keypair) on first run when credentials are absent, with structured warning logging

### Modified Capabilities

- `server-config`: The server now speaks HTTPS; the spec must reflect that the listener is TLS-only and describe the TLS credential resolution behavior

## Impact

- `cmd/serve.go`: Switch from `http.ListenAndServe` to `http.ListenAndServeTLS`; add `slog` logger; call credential bootstrap before server start
- `internal/tls/` (new package): All PKI generation logic lives here
- `internal/config/server.go`: TLS credential paths derived from `configDir`; no new HCL fields (paths are conventional)
- No new external dependencies — `crypto/x509`, `crypto/rsa`, `crypto/rand`, `encoding/pem` are all stdlib
