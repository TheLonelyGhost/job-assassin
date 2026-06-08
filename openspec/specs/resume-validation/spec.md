# Spec: Resume Validation

## Purpose

Defines stateless validation of a submitted JSON Resume document against the JSON Resume v1.0.0 schema.

## Requirements

### Requirement: Validate JSON Resume document against schema
The system SHALL expose a `POST /resume/validate` endpoint that accepts a JSON body and validates it against the embedded JSON Resume v1.0.0 schema. The JSON Resume v1.0.0 schema SHALL be committed to the repository and embedded in the Go binary at build time.

#### Scenario: Valid JSON Resume document
- **WHEN** a POST request is made to `/resume/validate` with a body that conforms to the JSON Resume v1.0.0 schema
- **THEN** the system returns HTTP 200 with `{ "valid": true }`

#### Scenario: JSON Resume document fails schema validation
- **WHEN** a POST request is made to `/resume/validate` with a body that is valid JSON but does not conform to the JSON Resume v1.0.0 schema
- **THEN** the system returns HTTP 422 with `{ "valid": false, "errors": [ ... ] }` where each error includes a `location` (JSON pointer) and `message` string

#### Scenario: Malformed JSON body
- **WHEN** a POST request is made to `/resume/validate` with a body that is not valid JSON
- **THEN** the system returns HTTP 400 with `{ "valid": false, "errors": [ { "location": "", "message": "invalid JSON" } ] }`

#### Scenario: Empty body treated as empty object
- **WHEN** a POST request is made to `/resume/validate` with an empty body
- **THEN** the system returns HTTP 200 with `{ "valid": true }` because the JSON Resume schema has no required top-level fields

### Requirement: Validation is stateless
The `POST /resume/validate` endpoint SHALL NOT read from or write to any stored data. It SHALL only assess conformance of the submitted document against the schema.

#### Scenario: Validation does not affect stored master resume
- **WHEN** a POST request is made to `/resume/validate` with any body
- **THEN** the stored master resume on disk is unchanged
