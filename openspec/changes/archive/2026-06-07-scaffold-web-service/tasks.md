## 1. Project Initialization

- [x] 1.1 Initialize Go module (`go mod init github.com/thelonelyghost/job-assassin`)
- [x] 1.2 Create `Taskfile.yml` with `build`, `test`, `lint`, `fmt`, and `run` tasks
- [x] 1.3 Create top-level `main.go` that calls `cmd.Execute()`

## 2. CLI Entrypoint

- [x] 2.1 Create `cmd/serve.go` with `--data-dir` flag definition and `Execute()` function
- [x] 2.2 Create `internal/config/config.go` with XDG data directory resolution (falls back to `~/.local/share/job-assassin/`) and `--data-dir` override
- [x] 2.3 Write tests for XDG resolution logic covering: explicit flag, `$XDG_DATA_HOME` set, neither set

## 3. Domain Types

- [x] 3.1 Create `internal/domain/errors.go` with sentinel errors: `ErrNotFound`, `ErrInvalidTransition`
- [x] 3.2 Create `internal/domain/resume.go` with `MasterResume` and `JSONResume` types matching JSON Resume schema structure
- [x] 3.3 Create `internal/domain/application.go` with `Phase` type, phase constants (`PhaseSpotted` through `PhaseOffer`), and `Phases` struct with nullable timestamps
- [x] 3.4 Implement `Application` struct with `ID`, `JDURL`, `Resume`, `Phases`, `CreatedAt`, `UpdatedAt` fields
- [x] 3.5 Implement `Application.Advance()` method enforcing phase sequence and returning `ErrInvalidTransition` for invalid moves
- [x] 3.6 Implement `Application.Accept()` method (requires `offer_at` set, no terminal state) returning `ErrInvalidTransition` on violation
- [x] 3.7 Implement `Application.Reject()` method (requires at least `applied_at` set, no terminal state) returning `ErrInvalidTransition` on violation
- [x] 3.8 Write unit tests for all phase transition paths including invalid transitions and terminal state exclusivity

## 4. Flat-File Store

- [x] 4.1 Create `internal/store/store.go` defining the `Storer` interface with methods: `GetMasterResume`, `PutMasterResume`, `ListApplications`, `GetApplication`, `CreateApplication`, `UpdateApplication`, `DeleteApplication`
- [x] 4.2 Create `internal/store/flatfile.go` implementing `Storer` with atomic write-then-rename pattern
- [x] 4.3 Implement `FlatFileStore.GetMasterResume` and `PutMasterResume` targeting `<data-dir>/master-resume.json`
- [x] 4.4 Implement `FlatFileStore.CreateApplication` generating UUID v4 via `crypto/rand` and writing to `<data-dir>/applications/<uuid>.json`
- [x] 4.5 Implement `FlatFileStore.ListApplications` reading all `.json` files from `<data-dir>/applications/`
- [x] 4.6 Implement `FlatFileStore.GetApplication`, `UpdateApplication`, `DeleteApplication`
- [x] 4.7 Write tests for store operations using a temp directory

## 5. HTTP Handlers

- [x] 5.1 Create `internal/handler/router.go` wiring all routes on `http.NewServeMux()` using Go 1.22+ method+path patterns
- [x] 5.2 Create `internal/handler/resume.go` implementing `GET /resume` and `PUT /resume` handlers
- [x] 5.3 Create `internal/handler/application.go` implementing `GET /applications`, `POST /applications`, `GET /applications/{id}`, `PUT /applications/{id}`, `DELETE /applications/{id}`
- [x] 5.4 Implement `POST /applications/{id}/advance`, `POST /applications/{id}/accept`, `POST /applications/{id}/reject` handlers mapping domain errors to HTTP 409
- [x] 5.5 Add shared JSON response helpers (encode response, decode request, write error) in `internal/handler/`
- [x] 5.6 Write handler tests using `httptest` covering success and error paths for each endpoint

## 6. Embedded Web UI

- [x] 6.1 Create `web/embed.go` with `//go:embed static` directive exporting the embedded filesystem
- [x] 6.2 Create `web/static/index.html` with a single-page vanilla JS UI that fetches `GET /applications` on load and renders the list with JD URL and current phase
- [x] 6.3 Add create-application form to UI (JD URL input, submit calls `POST /applications`)
- [x] 6.4 Add per-application actions to UI: advance, accept, reject buttons calling appropriate endpoints
- [x] 6.5 Mount embedded file server in router for all non-API paths
- [x] 6.6 Verify binary serves UI with no external asset files present

## 7. Wiring and Integration

- [x] 7.1 Wire config, store, and handler together in `cmd/serve.go`; create data directories on startup if they don't exist
- [x] 7.2 Run `gofmt -s -w .` and verify no formatting issues remain
- [x] 7.3 Run full test suite and confirm coverage >= 80%
- [x] 7.4 Build binary and perform manual end-to-end smoke test: create application, advance phases, accept/reject
