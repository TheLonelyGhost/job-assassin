## Why

Job Assassin needs a working Go web service foundation before any job-tracking features can be built. The project is currently an empty repository — no application structure, no persistence layer, no HTTP server, no UI scaffolding. This change establishes that foundation.

## What Changes

- Initialize Go module and project layout following standard Go conventions
- Implement a `cmd/` CLI entrypoint with `--data-dir` flag and XDG data directory fallback
- Define domain types: `Application`, `Phase` enum, `MasterResume`
- Implement flat-file persistence store (read/write JSON files to disk)
- Wire stdlib `net/http` HTTP API with all application and resume endpoints
- Embed plain HTML + vanilla JS web UI served directly from the binary
- Add `Taskfile.yml` with build, test, lint, and format tasks

## Capabilities

### New Capabilities

- `master-resume`: Read and replace the master JSON Resume stored on disk
- `application-tracking`: Create, read, update, delete, and list job applications (each with a JD URL, tailored JSON Resume, and per-phase timestamps)
- `application-lifecycle`: Advance an application through a fixed phase enum (spotted → applied → screening → interview → offer → accepted/rejected) with server-side timestamps
- `web-ui`: Embedded plain HTML + vanilla JS frontend served by the Go binary

### Modified Capabilities

## Impact

- New Go module: `github.com/thelonelyghost/job-assassin`
- New packages: `cmd/`, `internal/config/`, `internal/domain/`, `internal/store/`, `internal/handler/`, `web/`
- Runtime dependency: writable directory at `$XDG_DATA_HOME/job-assassin/` (or `--data-dir` override)
- No external Go dependencies beyond stdlib (routing via Go 1.22+ `net/http` mux patterns)
- Binary embeds web assets via `go:embed`
