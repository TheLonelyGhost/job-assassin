## ADDED Requirements

### Requirement: Validate JSON Resume document
The system SHALL expose a `POST /resume/validate` endpoint that accepts a JSON Resume document and validates it against the JSON Resume v1.0.0 schema. See the `resume-validation` capability spec for full requirements.

#### Scenario: Validation endpoint is reachable
- **WHEN** a POST request is made to `/resume/validate`
- **THEN** the system processes the request and returns a validation result (not HTTP 404 or 405)
