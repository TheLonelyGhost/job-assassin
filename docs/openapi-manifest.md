# OpenAPI Manifest

Job Assassin serves a machine-readable description of its HTTP API in [OpenAPI 3.1.0](https://spec.openapis.org/oas/v3.1.0) format at three well-known paths.

## Endpoints

| Path | Content-Type | Description |
|------|-------------|-------------|
| `GET /openapi.json` | `application/json` | OpenAPI document as JSON |
| `GET /openapi.yaml` | `text/yaml` | OpenAPI document as YAML (JSON payload — JSON is valid YAML) |
| `GET /openapi.yml` | `text/yaml` | Alias for `/openapi.yaml` |

All three endpoints return the same document content. No authentication is required.

## Usage

### Fetch the JSON manifest

```sh
curl -k https://127.0.0.1:8983/openapi.json
```

### Use with an OpenAPI tool

Most OpenAPI-aware tools (code generators, linters, mock servers) accept a URL directly:

```sh
# Example: validate with vacuum
vacuum lint https://127.0.0.1:8983/openapi.json

# Example: generate a client with openapi-generator
openapi-generator generate \
  -i https://127.0.0.1:8983/openapi.json \
  -g python \
  -o ./client
```

## Document Structure

The manifest covers all Job Assassin endpoints:

- `GET /resume`, `PUT /resume`
- `POST /resume/validate`
- `GET /applications`, `POST /applications`
- `GET /applications/{id}`, `PUT /applications/{id}`, `DELETE /applications/{id}`
- `POST /applications/{id}/advance`
- `POST /applications/{id}/accept`
- `POST /applications/{id}/reject`
- `POST /applications/{id}/analyze`
- `POST /applications/{id}/draft`
- `POST /applications/{id}/score`
- `GET /config`

Reusable schemas are defined under `components/schemas`:

| Schema | Description |
|--------|-------------|
| `Application` | A tracked job application |
| `Phases` | Phase timestamps for an application |
| `JSONResume` | Resume data in [JSONResume](https://jsonresume.org/schema/) format |
| `JDAnalysis` | Structured job description analysis produced by Hitman |
| `ResumeScore` | Compatibility score produced by Handler |
| `Error` | Error response `{"error": "..."}` |

## Keeping the Manifest Current

The manifest is defined as a Go data structure in `internal/handler/openapi.go`. Any change that adds, removes, or modifies an HTTP endpoint must update this file in the same changeset.
