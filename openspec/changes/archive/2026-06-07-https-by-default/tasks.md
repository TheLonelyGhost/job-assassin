## 1. New `internal/tls` Package

- [x] 1.1 Create `internal/tls/tls.go` with package declaration and imports (`crypto/rand`, `crypto/rsa`, `crypto/x509`, `crypto/x509/pkix`, `encoding/pem`, `math/big`, `net`, `os`, `path/filepath`, `time`, `log/slog`)
- [x] 1.2 Implement `EnsureTLS(configDir string, logger *slog.Logger) error` — checks for `tls/server.bundle.crt` and `tls/server.pem`; skips generation if both exist; calls internal generate function if either is absent
- [x] 1.3 Implement root CA key generation: RSA 2048, written to `tls/root.pem` with permissions `0600`
- [x] 1.4 Implement root CA certificate generation: self-signed, `IsCA=true`, `KeyUsage=CertSign|CRLSign`, validity 10 years, written to `tls/root.crt` with permissions `0644`
- [x] 1.5 Implement server key generation: RSA 2048, written to `tls/server.pem` with permissions `0600`
- [x] 1.6 Implement server leaf cert generation: signed by root CA, `IsCA=false`, validity 45 days, IP SANs `127.0.0.1` + `::1`, DNS SANs `localhost` + `*.localhost`, written to `tls/server.crt` with permissions `0644`
- [x] 1.7 Implement `server.bundle.crt` write: PEM-concatenate `server.crt` followed by `root.crt`, write with permissions `0644`
- [x] 1.8 Ensure `tls/` directory is created with `os.MkdirAll` before writing any files
- [x] 1.9 Emit `slog` WARN via the passed-in logger when generation is triggered, before writing files

## 2. Tests for `internal/tls`

- [x] 2.1 Test: both files absent → all five files generated, correct permissions on `root.pem` and `server.pem`
- [x] 2.2 Test: only `server.bundle.crt` absent → generation runs
- [x] 2.3 Test: only `server.pem` absent → generation runs
- [x] 2.4 Test: both files present → generation skipped, no warning logged
- [x] 2.5 Test: generated `root.crt` is self-signed CA, valid for ~10 years, RSA 2048
- [x] 2.6 Test: generated `server.crt` is leaf (not CA), valid for ~45 days, signed by `root.crt`, RSA 2048
- [x] 2.7 Test: `server.crt` contains expected IP SANs (`127.0.0.1`, `::1`) and DNS SANs (`localhost`, `*.localhost`)
- [x] 2.8 Test: `server.bundle.crt` parses as two-cert chain with leaf first and root CA second
- [x] 2.9 Test: warning logged exactly once when generation runs; no warning when skipped

## 3. Wire TLS into `cmd/serve.go`

- [x] 3.1 Construct a `*slog.Logger` (text handler, `os.Stderr`) in `Execute()` before any config resolution
- [x] 3.2 Call `tls.EnsureTLS(cfgDir, logger)` after `config.ResolveConfigDir` succeeds; exit on error
- [x] 3.3 Replace `http.ListenAndServe(addr, mux)` with `http.ListenAndServeTLS(addr, certFile, keyFile, mux)` where `certFile = filepath.Join(cfgDir, "tls", "server.bundle.crt")` and `keyFile = filepath.Join(cfgDir, "tls", "server.pem")`

## 4. Update `server-config` Spec Language

- [x] 4.1 Confirm existing `server_test.go` tests still pass unchanged (no behavior changes to config parsing itself)

## 5. Final Verification

- [x] 5.1 Run `gofmt -s -w .`
- [x] 5.2 Run full test suite; confirm coverage >= 80%
- [x] 5.3 Run `golangci-lint`, `nilaway`, and `govulncheck` via Taskfile; resolve any findings
- [x] 5.4 Manually start server, confirm it listens on HTTPS and `server.bundle.crt` / `server.pem` are created on first run with correct permissions
