## Context

Job Assassin's HTTP server currently binds to the hard-coded address `:8080` in `cmd/serve.go`. The XDG data directory is already resolved by `internal/config/config.go`. This change extends configuration to also resolve a HCL2 `server.hcl` file from the XDG _config_ directory (distinct from the XDG _data_ directory used for persistence), allowing users to control the listen address and port.

Tech constraints:
- Go 1.26+, stdlib-first; external dependencies only when justified
- HCL2 parsing requires `github.com/hashicorp/hcl/v2` and its cty dependency
- Address is restricted to loopback-only (`127.0.0.1`, `::1`) — no wildcard binds, single-user tool
- Default port is `8983` (not `8080`; avoids common dev-server conflicts)

## Goals / Non-Goals

**Goals:**
- Parse `server.hcl` from `$XDG_CONFIG_HOME/job-assassin/` (fallback `~/.config/job-assassin/`)
- Expose `listen { address = "..." port = N }` HCL block with sensible defaults
- Validate address is one of the permitted loopback values
- Wire the resolved listen address into `cmd/serve.go`
- Full test coverage of parsing, defaulting, and validation paths

**Non-Goals:**
- TLS/HTTPS configuration
- Wildcard or non-loopback addresses
- Multiple listener blocks
- Hot-reload of config (restart required to pick up changes)
- CLI flag to override listen address/port (out of scope)

## Decisions

### 1. HCL2 via `github.com/hashicorp/hcl/v2` with `hclsimple`

**Decision:** Use `hclsimple` (the struct-tag-based HCL2 decoder from the same module) rather than the lower-level `hclparse` API.

**Rationale:** `hclsimple.DecodeFile` maps directly onto a Go struct with HCL struct tags, eliminating hand-written attribute traversal. The schema is small and static; the added complexity of the low-level API is not justified.

**Alternatives considered:**
- Raw `hcl.Body` traversal: more flexible, but significantly more boilerplate for a two-field block. Rejected.
- `encoding/json` with a `.json` config file: simpler dependency story but doesn't meet the HCL2 requirement. Rejected.

---

### 2. Separate `ServerConfig` struct in `internal/config/`

**Decision:** Add `ServerConfig` and `ParseServerConfig` to `internal/config/`, keeping it alongside the existing `Config`/`Resolve` for data-dir resolution.

**Rationale:** Both concerns live in the same conceptual package (application configuration). Keeping them together avoids a new package and maintains the existing convention.

**Alternatives considered:**
- New `internal/serverconfig/` package: cleaner separation, but adds a package for two structs. Rejected (YAGNI).

---

### 3. Defaults applied when file is absent or fields are omitted

**Decision:** If `server.hcl` does not exist, `ParseServerConfig` returns default values (`127.0.0.1`, `8983`) without error. Missing fields within an existing file also fall back to defaults.

**Rationale:** Making the file optional preserves zero-config startup. Users only need the file when they want non-default behavior.

---

### 4. Address allowlist restricted to loopback values

**Decision:** `ParseServerConfig` returns an error if `address` is set to any value other than `127.0.0.1` or `::1`.

**Rationale:** Single-user personal tool. Binding to a non-loopback address exposes the API to the local network with no authentication layer. The allowlist enforces the documented security model.

---

### 5. XDG config directory (distinct from data directory)

**Decision:** `server.hcl` lives in `$XDG_CONFIG_HOME/job-assassin/` (fallback `~/.config/job-assassin/`), not in the data directory.

**Rationale:** Configuration files belong in `$XDG_CONFIG_HOME` per XDG spec; data files (applications, resume) belong in `$XDG_DATA_HOME`. Mixing them would violate the convention and complicate the `--data-dir` override semantics.

## Risks / Trade-offs

- **New external dependency** (`github.com/hashicorp/hcl/v2`, `github.com/zclconf/go-cty`) → Accepted; HCL2 parsing without a library is not feasible. Both are well-maintained HashiCorp projects.
- **IPv6 loopback (`::1`) may not be available on all platforms** → `ParseServerConfig` validates the value but does not test platform connectivity; a misconfigured address will cause `ListenAndServe` to fail at startup with a clear OS error.
- **Config file location is not configurable via flag** → Acceptable for the initial implementation; a `--config-dir` flag can be added in a future change if needed.
