## Context

Job Assassin is a greenfield Go web service for tracking job applications. The repository is empty. This design covers the full scaffold: project layout, domain model, persistence, HTTP API, and embedded UI.

Tech constraints established before this design:
- Go 1.22+ (stdlib only, no external router)
- Flat-file persistence (JSON files on disk, XDG data dir or `--data-dir`)
- Single-user, no auth
- Plain HTML + vanilla JS UI embedded in the binary
- Standard Go layout with `cmd/` for CLI, `internal/` for packages

## Goals / Non-Goals

**Goals:**
- Establish a compilable, testable Go project structure
- Define domain types (`Application`, `Phase`, `MasterResume`) with transition logic
- Implement flat-file store with atomic-safe writes
- Wire all HTTP endpoints using Go 1.22+ `net/http` pattern routing
- Embed a minimal web UI that can list and manage applications
- Provide a `Taskfile.yml` covering build, test, lint, format

**Non-Goals:**
- AI-assisted resume tailoring (future change)
- Multi-user support or authentication
- Database-backed persistence
- External frontend build pipeline

## Decisions

### 1. Single JSON file per application (not split meta + resume files)

**Decision:** Each application is stored as one `<uuid>.json` file containing JD URL, tailored resume, and all phase timestamps.

**Rationale:** Atomic reads and writes are simpler with one file. The master resume is already a separate file; splitting application data further adds coordination complexity with no benefit at this scale.

**Alternatives considered:**
- `<uuid>/meta.json` + `<uuid>/resume.json`: cleaner separation but requires two-file coordination on every read/write. Rejected.

---

### 2. Phase transitions owned by domain layer, store is dumb persistence

**Decision:** `Application` has `Advance()`, `Accept()`, and `Reject()` methods that enforce transition rules and set timestamps. The store only serializes/deserializes.

**Rationale:** Keeps business rules co-located with the type, not scattered across handlers or store. Makes transition logic independently testable.

**Transition rules:**
```
spotted → applied → screening → interview → offer → accepted (terminal)
                                                   ↘ rejected (terminal)
rejected may also follow: applied, screening, interview
accepted_at and rejected_at are mutually exclusive
each phase requires the prior non-terminal phase to be non-zero
```

---

### 3. stdlib `net/http` with Go 1.22+ pattern routing

**Decision:** Use `http.NewServeMux()` with Go 1.22 method+path patterns (e.g., `"POST /applications/{id}/advance"`).

**Rationale:** Go 1.26 is in use. No external dependency needed. Path parameter extraction via `r.PathValue("id")`.

**Alternatives considered:**
- `chi`: cleaner middleware API but adds an external dependency. Rejected per requirement.
- Manual prefix matching: verbose and error-prone. Rejected.

---

### 4. XDG data directory with `--data-dir` override

**Decision:** Default data directory is `$XDG_DATA_HOME/job-assassin/` (falling back to `~/.local/share/job-assassin/`). Overridable via `--data-dir` flag parsed in `cmd/serve.go`.

**Rationale:** Follows Unix conventions for personal tool data. Override flag supports testing and non-standard environments.

---

### 5. Flat-file writes use write-then-rename for atomicity

**Decision:** Write JSON to a temp file in the same directory, then `os.Rename()` to the target path.

**Rationale:** `os.Rename()` is atomic on POSIX filesystems. Prevents partially-written files from being read if the process dies mid-write.

---

### 6. `go:embed` for web UI assets

**Decision:** `web/embed.go` uses `//go:embed static` to embed the `web/static/` directory. The HTTP server mounts this as a file server under `/`.

**Rationale:** Single binary deployment. No separate asset distribution.

---

### 7. UUID v4 for application IDs

**Decision:** Use `crypto/rand`-based UUID v4 generation (implemented in-package, no external UUID library).

**Rationale:** Avoids external dependency. UUID v4 is collision-resistant and filesystem-safe. A short hand-rolled generator using `crypto/rand` is straightforward in Go.

---

## Project Layout

```
job-assassin/
├── main.go                        thin entrypoint, calls cmd.Execute()
├── go.mod
├── Taskfile.yml
├── cmd/
│   └── serve.go                   --data-dir flag, config wiring, http.ListenAndServe
├── internal/
│   ├── config/
│   │   └── config.go              XDG resolution, Config struct
│   ├── domain/
│   │   ├── application.go         Application, Phase, transition methods
│   │   ├── resume.go              MasterResume, JSONResume types
│   │   └── errors.go              sentinel errors (ErrNotFound, ErrInvalidTransition)
│   ├── store/
│   │   ├── store.go               Storer interface
│   │   └── flatfile.go            flat-file implementation
│   └── handler/
│       ├── router.go              mux wiring, middleware
│       ├── resume.go              GET/PUT /resume
│       └── application.go         all /applications/* handlers
└── web/
    ├── embed.go                   //go:embed static
    └── static/
        └── index.html             single-page vanilla JS UI
```

---

## HTTP API

| Method | Path                              | Description                        |
|--------|-----------------------------------|------------------------------------|
| GET    | `/resume`                         | Read master resume                 |
| PUT    | `/resume`                         | Replace master resume              |
| GET    | `/applications`                   | List all applications              |
| POST   | `/applications`                   | Create (spotted_at = now)          |
| GET    | `/applications/{id}`              | Read one application               |
| PUT    | `/applications/{id}`              | Update jd_url and/or resume        |
| DELETE | `/applications/{id}`              | Delete application                 |
| POST   | `/applications/{id}/advance`      | Advance to next phase              |
| POST   | `/applications/{id}/accept`       | Terminal accept                    |
| POST   | `/applications/{id}/reject`       | Terminal reject                    |

All request/response bodies are JSON. Timestamps are RFC3339. Phase null fields are omitted or null in JSON.

---

## Risks / Trade-offs

- **Concurrent writes** → flat files have no locking; two simultaneous requests could corrupt a file. Mitigation: single-user tool, accept this limitation; document it. A future change could add a simple mutex in the store.
- **No schema migration** → if the Application JSON shape changes, old files may fail to deserialize. Mitigation: keep the schema stable; add a version field in a future change if needed.
- **Large resume JSON** → no size limit on stored resume blobs. Mitigation: acceptable for personal use; not a concern at this scale.
- **Vanilla JS UI** → no type safety, no component model. Mitigation: acceptable for a personal single-page tool; complexity is bounded by the API surface.
