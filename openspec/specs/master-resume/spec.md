# Spec: Master Resume

## Purpose

Defines how the master resume is stored, retrieved, and replaced as a JSON Resume-formatted document.

## Requirements

### Requirement: Read master resume
The system SHALL expose the stored master resume as a JSON Resume-formatted document via HTTP GET.

#### Scenario: Master resume exists
- **WHEN** a GET request is made to `/resume`
- **THEN** the system returns HTTP 200 with the master resume as a JSON Resume object

#### Scenario: No master resume stored
- **WHEN** a GET request is made to `/resume` and no master resume file exists on disk
- **THEN** the system returns HTTP 404

### Requirement: Replace master resume
The system SHALL accept a JSON Resume-formatted document via HTTP PUT and persist it as the master resume, replacing any previously stored version.

#### Scenario: Valid JSON Resume provided
- **WHEN** a PUT request is made to `/resume` with a valid JSON Resume body
- **THEN** the system persists the document to disk and returns HTTP 200

#### Scenario: Invalid JSON body
- **WHEN** a PUT request is made to `/resume` with a malformed JSON body
- **THEN** the system returns HTTP 400 without modifying stored data

### Requirement: Master resume persisted as flat file
The system SHALL store the master resume as `master-resume.json` in the configured data directory.

#### Scenario: Data directory exists
- **WHEN** the master resume is written
- **THEN** the file `<data-dir>/master-resume.json` contains the JSON Resume document

#### Scenario: Write is atomic
- **WHEN** the master resume is written
- **THEN** a partial write MUST NOT leave a corrupt file at the target path

### Requirement: Validate JSON Resume document
The system SHALL expose a `POST /resume/validate` endpoint that accepts a JSON Resume document and validates it against the JSON Resume v1.0.0 schema. See the `resume-validation` capability spec for full requirements.

#### Scenario: Validation endpoint is reachable
- **WHEN** a POST request is made to `/resume/validate`
- **THEN** the system processes the request and returns a validation result (not HTTP 404 or 405)
