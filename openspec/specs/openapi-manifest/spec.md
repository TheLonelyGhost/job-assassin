## Purpose

Serves the OpenAPI 3.1.0 manifest at standard endpoints (`/openapi.json`, `/openapi.yaml`, `/openapi.yml`) describing the full application API surface including endpoints, request bodies, and response schemas.

## Requirements

### Requirement: OpenAPI manifest served as JSON
The server SHALL serve a valid OpenAPI 3.1.0 document in JSON format at `GET /openapi.json`.

#### Scenario: JSON manifest is accessible
- **WHEN** a client sends `GET /openapi.json`
- **THEN** the server SHALL respond with HTTP `200 OK`, `Content-Type: application/json`, and a body that is a valid OpenAPI 3.1.0 JSON document

#### Scenario: JSON manifest contains openapi version field
- **WHEN** a client requests `GET /openapi.json`
- **THEN** the response body SHALL contain `"openapi": "3.1.0"`

### Requirement: OpenAPI manifest served as YAML
The server SHALL serve the same OpenAPI 3.1.0 document in YAML format at both `GET /openapi.yaml` and `GET /openapi.yml`.

#### Scenario: YAML manifest accessible at /openapi.yaml
- **WHEN** a client sends `GET /openapi.yaml`
- **THEN** the server SHALL respond with HTTP `200 OK`, `Content-Type: text/yaml`, and a body that is a valid YAML representation of the OpenAPI document

#### Scenario: YAML manifest accessible at /openapi.yml
- **WHEN** a client sends `GET /openapi.yml`
- **THEN** the server SHALL respond with HTTP `200 OK`, `Content-Type: text/yaml`, and a body that is a valid YAML representation of the OpenAPI document

#### Scenario: JSON and YAML manifests are equivalent
- **WHEN** both `/openapi.json` and `/openapi.yaml` are requested
- **THEN** both SHALL describe the same set of paths, operations, and schemas

### Requirement: Manifest covers all application endpoints
The OpenAPI manifest SHALL include path entries and operation objects for every application tracking endpoint.

#### Scenario: All application paths present
- **WHEN** a client retrieves the manifest
- **THEN** it SHALL contain path entries for: `GET /applications`, `POST /applications`, `GET /applications/{id}`, `PUT /applications/{id}`, `DELETE /applications/{id}`, `POST /applications/{id}/advance`, `POST /applications/{id}/accept`, and `POST /applications/{id}/reject`

### Requirement: Manifest covers all resume endpoints
The OpenAPI manifest SHALL include path entries and operation objects for both resume endpoints.

#### Scenario: Resume paths present
- **WHEN** a client retrieves the manifest
- **THEN** it SHALL contain path entries for `GET /resume` and `PUT /resume`

### Requirement: Request body schemas defined where applicable
For every operation that accepts a request body, the manifest SHALL include a `requestBody` with a JSON Schema describing the expected body.

#### Scenario: POST /applications has requestBody schema
- **WHEN** a client retrieves the manifest
- **THEN** the `POST /applications` operation SHALL include a `requestBody` schema with `jd_url` as a required string field

#### Scenario: PUT /applications/{id} has requestBody schema
- **WHEN** a client retrieves the manifest
- **THEN** the `PUT /applications/{id}` operation SHALL include a `requestBody` schema describing optional `jd_url` and `resume` fields

#### Scenario: PUT /resume has requestBody schema
- **WHEN** a client retrieves the manifest
- **THEN** the `PUT /resume` operation SHALL include a `requestBody` schema describing the JSONResume structure

### Requirement: Response body schemas defined for all operations
Every operation in the manifest SHALL include at least one response entry with a schema describing the response body.

#### Scenario: Success responses have schemas
- **WHEN** a client retrieves the manifest
- **THEN** every operation SHALL have a response entry for its primary success status code (e.g., `200`, `201`, `204`) with a schema or explicit empty body indication

#### Scenario: Error responses documented
- **WHEN** a client retrieves the manifest
- **THEN** operations that can return `400`, `404`, or `409` SHALL document those response codes with an error schema containing an `error` string field
