## Why

The web UI has no way to compose or edit a JSON Resume document — users must hand-craft raw JSON outside the application and paste it into API calls directly. A structured in-browser editor with server-side schema validation removes that friction and makes the master resume and per-application resume fields accessible to non-technical users.

## What Changes

- Add `GET /editor` serving a standalone HTML + vanilla JS page that provides a structured form UI for building and editing JSON Resume v1.0.0 documents
- Add `POST /resume/validate` that validates a submitted JSON Resume document against the embedded JSON Resume v1.0.0 schema and returns a pass/fail result with error details
- Embed the JSON Resume v1.0.0 schema as a committed file in the Go binary; validation is performed server-side using a Go JSON Schema library
- The editor page accepts an optional paste of an existing JSON Resume document (populating the form), allows structured editing of all sections, and outputs a copy-pasteable JSON Resume string
- The editor does not call any storage API directly; it is a pure construction and validation tool
- The master resume section on `index.html` gains a link to `/editor` (opens in a new tab) wherever a JSON Resume string input is expected
- The `meta` section is editable as a raw JSON textarea; the `$schema` field is not exposed in the editor

## Capabilities

### New Capabilities
- `resume-editor`: Structured browser-based editor for composing and validating JSON Resume v1.0.0 documents, served at `GET /editor`
- `resume-validation`: Server-side validation of a JSON Resume document against the embedded v1.0.0 schema via `POST /resume/validate`

### Modified Capabilities
- `web-ui`: New editor page at `/editor` served by the Go binary; existing pages gain links to `/editor` wherever JSON Resume string input is expected
- `master-resume`: New `POST /resume/validate` endpoint added alongside existing `GET /resume` and `PUT /resume`

## Impact

- New Go handler files: `internal/handler/editor.go`, `internal/handler/validate.go`
- New Go package: `internal/schema/` containing embedded `schema.json` and validator logic
- New static asset: `web/static/editor.html`
- New Go dependency: JSON Schema validation library (e.g., `github.com/santhosh-tekuri/jsonschema/v6`)
- Modified: `internal/handler/router.go` (two new routes)
- Modified: `internal/handler/openapi.go` (add `POST /resume/validate` to manifest)
- Modified: `web/static/index.html` (link to `/editor` in master resume section)
- Modified: `openspec/specs/web-ui/spec.md`, `openspec/specs/master-resume/spec.md`
- Modified: `docs/web-ui.md`, `docs/master-resume.md`
