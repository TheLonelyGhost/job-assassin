## 1. Dependencies

- [x] 1.1 Add `github.com/hashicorp/hcl/v2` and `github.com/zclconf/go-cty` to `go.mod` via `go get`
- [x] 1.2 Run `go mod tidy` to populate `go.sum`

## 2. Server Config Parsing

- [x] 2.1 Create `internal/config/server.go` with `ServerConfig` struct (`Address string`, `Port int`) and `ListenBlock` struct for `hclsimple` tags
- [x] 2.2 Implement `ParseServerConfig(configDir string) (*ServerConfig, error)` that reads `server.hcl` from `configDir`, returns defaults when absent
- [x] 2.3 Apply defaults: `Address = "127.0.0.1"`, `Port = 8983` when fields are omitted
- [x] 2.4 Validate `Address` is one of `127.0.0.1` or `::1`; return descriptive error otherwise
- [x] 2.5 Validate `Port` is in range 1–65535; return descriptive error otherwise
- [x] 2.6 Add `ResolveConfigDir(configDir string) (string, error)` to resolve `$XDG_CONFIG_HOME/job-assassin` (fallback `~/.config/job-assassin`) — analogous to existing `Resolve` for data dir

## 3. Tests

- [x] 3.1 Write tests for `ParseServerConfig`: file absent returns defaults
- [x] 3.2 Write tests for `ParseServerConfig`: valid file with both fields applied
- [x] 3.3 Write tests for `ParseServerConfig`: valid file with only `port` — address defaults
- [x] 3.4 Write tests for `ParseServerConfig`: invalid address returns error
- [x] 3.5 Write tests for `ParseServerConfig`: port out of range returns error
- [x] 3.6 Write tests for `ParseServerConfig`: malformed HCL returns parse error
- [x] 3.7 Write tests for `ResolveConfigDir`: explicit arg, `$XDG_CONFIG_HOME` set, neither set

## 4. Wiring

- [x] 4.1 Update `cmd/serve.go` to call `config.ResolveConfigDir("")` and `config.ParseServerConfig(cfgDir)` on startup
- [x] 4.2 Replace hard-coded `":8080"` with `fmt.Sprintf("%s:%d", serverCfg.Address, serverCfg.Port)`, using `net.JoinHostPort` for correct IPv6 bracketing

## 5. Formatting and Verification

- [x] 5.1 Run `gofmt -s -w .`
- [x] 5.2 Run full test suite and confirm coverage >= 80%
