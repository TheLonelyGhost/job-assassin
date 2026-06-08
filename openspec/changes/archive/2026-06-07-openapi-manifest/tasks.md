## 1. OpenAPI Document Definition

- [x] 1.1 Create `internal/handler/openapi.go` defining the OpenAPI 3.1.0 document as a Go data structure covering all paths, operations, request body schemas, and response schemas
- [x] 1.2 Add the `Application` object schema (id, jd_url, resume, phases, created_at, updated_at) to the OpenAPI components
- [x] 1.3 Add the `Phases` object schema (all phase timestamp fields) to the OpenAPI components
- [x] 1.4 Add the `MasterResume` / JSONResume object schema to the OpenAPI components
- [x] 1.5 Add the `Error` object schema (`{"error": string}`) to the OpenAPI components

## 2. JSON→YAML Transcoder

- [x] 2.1 Implement a `jsonToYAML` helper in `internal/handler/openapi.go` (or a separate file) that converts an arbitrary JSON-compatible value to YAML text without external dependencies — **superseded**: JSON is valid YAML; YAML endpoints serve JSON body directly
- [x] 2.2 Write unit tests for `jsonToYAML` covering objects, arrays, strings, numbers, booleans, and null — **superseded**: replaced by `TestOpenAPIYAML_BodyIsValidJSON`

## 3. HTTP Handlers and Routes

- [x] 3.1 Implement an `openapiHandler` that marshals the document to JSON on first call and caches the result
- [x] 3.2 Implement a YAML handler that serves the transcoded YAML form
- [x] 3.3 Register `GET /openapi.json`, `GET /openapi.yaml`, and `GET /openapi.yml` in `internal/handler/router.go`

## 4. Tests

- [x] 4.1 Write handler tests asserting `GET /openapi.json` returns `200`, `Content-Type: application/json`, and a body containing `"openapi":"3.1.0"`
- [x] 4.2 Write handler tests asserting `GET /openapi.yaml` and `GET /openapi.yml` return `200` and `Content-Type: text/yaml`
- [x] 4.3 Write a test asserting the manifest contains all required path keys (`/applications`, `/applications/{id}`, `/resume`)

## 5. Documentation

- [x] 5.1 Create `docs/openapi-manifest.md` describing the three manifest endpoints and how to use them
- [x] 5.2 Add a reference to the OpenAPI manifest endpoints in `README.md`
