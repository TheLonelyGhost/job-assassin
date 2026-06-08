## Context

Job Assassin has a set of HTTP endpoints registered in `internal/handler/router.go`. There is no machine-readable API description. This design covers how to add an OpenAPI 3.x manifest served at three well-known paths: `/openapi.json`, `/openapi.yaml`, and `/openapi.yml`.

The project currently has no YAML library dependency. The only existing dependencies are the HCL parser (for config) and standard Go tooling.

## Goals / Non-Goals

**Goals:**
- Serve a valid OpenAPI 3.1 document at `/openapi.json` (JSON), `/openapi.yaml`, and `/openapi.yml` (YAML)
- Cover all current endpoints with accurate request/response schemas
- Keep the manifest in sync with actual handler behavior (authored by hand, not auto-generated)
- Avoid introducing a new runtime dependency solely for YAML serialization

**Non-Goals:**
- Auto-generating the manifest from Go types or annotations
- Serving interactive UI (Swagger UI, Redoc) — that is a separate concern
- Validating incoming requests against the OpenAPI schema at runtime
- Supporting OpenAPI 2.x (Swagger)

## Decisions

**Store the manifest as static Go source (embedded string or struct)**
The manifest is authored as a Go data structure (`openAPIDoc`) that is marshalled to JSON on startup and held in memory. The three route handlers serve from this in-memory value.

Alternatives considered:
- *Static file on disk*: Requires the file to ship alongside the binary; breaks `go install`.
- *Embedded file via `//go:embed`*: Requires maintaining a separate `.json` file that can drift from the Go domain types. The Go struct approach keeps schema and code in the same language.
- *Auto-generation via reflection/annotations*: Significant added complexity; the API surface is small enough that hand-authoring is straightforward and more explicit.

**Produce YAML by transcoding from the in-memory JSON representation**
Rather than adding a YAML library, the YAML endpoints (`/openapi.yaml`, `/openapi.yml`) convert the already-marshalled JSON to YAML using a small hand-rolled transcoder limited to the subset of JSON types used by OpenAPI (objects, arrays, strings, numbers, booleans, null). This keeps the dependency count zero.

Alternatives considered:
- *Add `gopkg.in/yaml.v3`*: Clean solution, but adds a new dependency for a single use case (serialisation of a known-shape document).
- *Store a separate hand-authored YAML file*: Two sources of truth that can drift.

**Register routes directly in `NewRouter`**
The three manifest routes are registered in the existing `NewRouter` function alongside the application and resume routes. No new router type or middleware is needed.

**OpenAPI version: 3.1.0**
3.1.0 aligns JSON Schema fully and is the current stable version. No tooling in this project targets 3.0.x specifically.

## Risks / Trade-offs

- **Manifest drift** → The manifest is hand-authored; if endpoints change, it must be updated manually. Mitigated by the `user-documentation` convention (doc/spec updates required with behavior changes) and can later be caught by a test that exercises the manifest routes.
- **YAML transcoder correctness** → A hand-rolled JSON→YAML converter has a limited scope. If the manifest shape ever uses types outside objects/arrays/strings/numbers/booleans/null (e.g., binary keys), the transcoder may need updating. This is extremely unlikely for an OpenAPI document. Mitigation: unit-test the transcoder against the actual manifest.
- **No request validation** → Serving the manifest does not enforce the schemas. Clients may still send malformed requests. This is out of scope and can be addressed separately.
