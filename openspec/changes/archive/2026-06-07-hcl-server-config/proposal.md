## Why

Job Assassin currently hard-codes the HTTP listener to `:8080` with no way to change the bind address or port without recompiling. Users need to control which interface the server binds to (loopback-only for security, IPv4 vs. IPv6 depending on platform) and which port it listens on.

## What Changes

- Add `internal/config/server.hcl` file support: a HCL2 configuration file read from the XDG config directory (`$XDG_CONFIG_HOME/job-assassin/server.hcl`, falling back to `~/.config/job-assassin/server.hcl`)
- Introduce `listen` block in `server.hcl` with `address` (string) and `port` (number, default `8983`) fields
- Permitted `address` values: `127.0.0.1` (loopback IPv4), `::1` (loopback IPv6) — no wildcard binds
- Wire parsed config into `cmd/serve.go` so the server binds to the configured `address:port`
- Add HCL2 parsing dependency (`github.com/hashicorp/hcl/v2`, `github.com/zclconf/go-cty`)

## Capabilities

### New Capabilities

- `server-config`: Read HCL2 `server.hcl` from XDG config dir; expose `listen.address` and `listen.port`; default to `127.0.0.1:8983`; restrict address to loopback values only

### Modified Capabilities

## Impact

- New Go dependencies: `github.com/hashicorp/hcl/v2`, `github.com/zclconf/go-cty`
- `internal/config/` gains HCL parsing logic alongside existing XDG data-dir resolution
- `cmd/serve.go` updated to use parsed listen address instead of hard-coded `:8080`
- New file: `$XDG_CONFIG_HOME/job-assassin/server.hcl` (optional; defaults apply when absent)
