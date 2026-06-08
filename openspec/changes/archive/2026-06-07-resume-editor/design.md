## Context

Job Assassin is a local HTTPS Go binary serving a vanilla JS web UI and a JSON API. The UI currently has no way to compose or edit a JSON Resume document — users must hand-craft raw JSON externally. Two existing endpoints (`GET /resume`, `PUT /resume`) accept JSON Resume documents, and the `PUT /applications/{id}` endpoint optionally accepts one too, but no UI surfaces these fields.

The project uses `go:embed` to bundle all static web assets into the binary. UI pages are plain HTML files in `web/static/`. The router uses Go 1.22 method-qualified patterns (`"GET /path"`). All API handlers live in `internal/handler/`, share `writeJSON`/`writeError`/`decodeJSON` helpers, and follow a consistent struct-per-resource handler pattern. Tests use an in-package `mockStore` via `httptest`.

The JSON Resume schema is an external specification at draft-07 of JSON Schema. No JSON Schema validation library currently exists in the module.

## Goals / Non-Goals

**Goals:**
- Serve a structured JSON Resume editor page at `GET /editor` via an explicit Go route
- Add `POST /resume/validate` for server-side JSON Schema validation against the embedded JSON Resume v1.0.0 schema
- Embed the JSON Resume v1.0.0 schema as a committed file in the binary; compile it once at startup
- Keep the editor as plain HTML + vanilla JS — no build toolchain, no frontend framework
- Add a link to `/editor` on `index.html` wherever a JSON Resume string input is expected

**Non-Goals:**
- Application-level resume attachment UI (editing the `resume` field on `PUT /applications/{id}` via the browser) — a future change
- Serving Swagger UI or any interactive API explorer
- Client-side JSON Schema validation — validation is server-side only
- Persisting or loading resume data from the editor page directly — it is a pure construction tool
- Supporting JSON Resume versions other than v1.0.0

## Decisions

**Explicit `GET /editor` route rather than FileServer catch-all**

The existing `http.FileServer` catch-all serves only exact filenames (e.g., `/editor.html`) and does not resolve `/editor` to `editor.html`. An explicit `mux.HandleFunc("GET /editor", ...)` handler registered before the FileServer correctly serves the page at the clean URL. The handler reads `editor.html` from `web.StaticFS` and serves it with `Content-Type: text/html`. This is consistent with how all named routes are registered in `NewRouter`.

Alternatives considered:
- *`web/static/editor/index.html`*: FileServer redirects `GET /editor` → `GET /editor/` (301), introducing a trailing-slash inconsistency with every other route in the application.
- *`web/static/editor.html` served at `/editor.html`*: Works but exposes the `.html` extension, which is an ugly URL.

**New `internal/schema` package for validation logic**

Schema loading, compilation, and the `Validate` function live in `internal/schema/`. The package embeds `schema.json` via `//go:embed` and compiles the schema once using `sync.Once` at the package level. The `Validate(body []byte) (valid bool, errors []ValidationError, err error)` function is the single public surface: it accepts a raw JSON body and returns structured results. This keeps validation logic decoupled from the HTTP handler layer.

The `validateHandler` in `internal/handler/validate.go` calls `schema.Validate`, maps the result to the wire format, and writes the response. It holds no state and takes no constructor arguments — consistent with the stateless `openapiHandler`.

Alternatives considered:
- *Inline validation in `resumeHandler`*: Couples schema logic to the resume handler; harder to test in isolation.
- *Initialise schema in `NewRouter`*: Passes a dependency through the router, adding complexity for a stateless operation.

**`github.com/santhosh-tekuri/jsonschema/v6` as the JSON Schema library**

This library correctly handles JSON Schema draft-07 (the metaschema declared in the JSON Resume v1.0.0 schema), produces structured `ValidationError` values with `InstanceLocation` (JSON pointer paths), and has no transitive dependencies beyond `golang.org/x/text`. It is available as a Go module and was verified to compile and validate correctly against the JSON Resume schema in a scratch test.

Alternatives considered:
- *Hand-rolled validation*: Draft-07 includes `$ref`, `format`, `allOf`, `additionalProperties` — implementing all correctly is high-effort and fragile.
- *`github.com/qri-io/jsonschema`*: Also available; less maintained and the `BasicOutput` structured error API of `santhosh-tekuri/jsonschema/v6` is cleaner to map to the wire format.

**Wire format for `POST /resume/validate` responses**

Success: `HTTP 200` with `{"valid": true}`.
Schema failure: `HTTP 422` with `{"valid": false, "errors": [{"location": "/path", "message": "..."}]}`.
Malformed JSON: `HTTP 400` with `{"valid": false, "errors": [{"location": "", "message": "invalid JSON"}]}`.

Schema failures use 422 (Unprocessable Entity) because the body is syntactically valid JSON — the request was understood but the document does not conform to the schema. Malformed JSON uses 400 (Bad Request) because the body cannot be parsed at all. The JS client distinguishes the two only to display the error list; in both cases `valid: false` is present in the response body.

**Editor page layout: input textarea at top, structured form in middle, output at bottom**

The paste-in textarea (input) sits at the top. On `change`, it parses the JSON and populates the form. The structured form covers all 13 JSON Resume sections. "Generate JSON" serialises the form state to the output textarea and also writes back to the input textarea (round-trip). "Validate" calls `POST /resume/validate` with the current generated JSON and displays inline results. The two actions are independent — "Generate JSON" never blocks on validation.

The `meta` section is a raw JSON textarea rather than structured fields, consistent with its free-form schema definition. The `$schema` field is never emitted in generated output.

**Schema file committed at `internal/schema/schema.json`**

The JSON Resume v1.0.0 schema is downloaded once and committed to the repository. It is embedded at build time via `//go:embed schema.json` in `internal/schema/jsonresume.go`. This avoids any network dependency at build or runtime and pins the exact schema version. The schema file is not auto-updated; a deliberate commit is required to change schema versions.

**No master resume section on `index.html` in this change**

The `index.html` currently has no UI for `GET /resume` or `PUT /resume`. The only link to `/editor` this change adds to `index.html` is a contextual note directing users to the editor for constructing resume JSON. Building a full master resume management section (load, display, save via `PUT /resume`) is a separate, follow-on concern. This change scopes only to: (a) the editor page itself, (b) the validate endpoint, and (c) an `/editor` link on `index.html` in the location where JSON Resume input will eventually be expected.

## Risks / Trade-offs

- **Schema compilation panic at startup** → The schema is compiled once via `sync.Once`; a malformed committed `schema.json` would panic. Mitigation: a unit test that exercises `schema.Validate` with a known-valid document catches this at CI time before it can reach production.
- **Editor page complexity** → The structured form for 13 sections with nested sub-forms and string-array fields is a significant amount of vanilla JS DOM manipulation. No abstractions (framework, templating) are available. Mitigation: consistent patterns for the array-section card UI reduce per-section code; the `basics` section is the outlier (flat fields + sub-objects), everything else follows the same card-list pattern.
- **Input/output round-trip fidelity** → Pasting a JSON Resume and immediately clicking "Generate JSON" must produce semantically equivalent output. Unknown fields not modelled in the form are silently dropped. Mitigation: document this limitation; the JSON Resume spec allows `additionalProperties: true`, so extra fields are valid but the editor does not preserve them.
- **New Go module dependency** → Adding `github.com/santhosh-tekuri/jsonschema/v6` is the first external non-HCL dependency. Mitigation: the library is well-maintained, has a stable API, and brings `golang.org/x/text` as its only transitive dependency, which is already present in the module graph.

## Open Questions

- None — all design decisions were resolved in the explore session prior to this document.
