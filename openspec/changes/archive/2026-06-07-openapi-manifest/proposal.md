## Why

Job Assassin's HTTP API has no machine-readable description, making it difficult for clients, tools, and users to discover available endpoints, understand request/response shapes, or generate client code. Serving an OpenAPI 3.x manifest at standard well-known paths gives any OpenAPI-aware tool immediate access to the full API contract.

## What Changes

- Add an OpenAPI 3.x JSON manifest served at `GET /openapi.json`
- Add the same manifest in YAML form at `GET /openapi.yaml` and `GET /openapi.yml`
- The manifest covers all existing endpoints: resume (`GET /resume`, `PUT /resume`) and applications (`GET /applications`, `POST /applications`, `GET /applications/{id}`, `PUT /applications/{id}`, `DELETE /applications/{id}`, `POST /applications/{id}/advance`, `POST /applications/{id}/accept`, `POST /applications/{id}/reject`)
- Each endpoint entry includes request body schema (where applicable) and response body schema

## Capabilities

### New Capabilities
- `openapi-manifest`: Serving a machine-readable OpenAPI 3.x description of all HTTP endpoints at `/openapi.json`, `/openapi.yaml`, and `/openapi.yml`

### Modified Capabilities

## Impact

- New routes registered in `internal/handler/router.go`
- New handler file(s) in `internal/handler/`
- No changes to existing endpoint behavior or data storage
- No new external dependencies required (Go's standard library covers JSON and can produce YAML with a lightweight encoder, or the manifest can be stored as static content)
