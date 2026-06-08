# Spec: Application Tracking

## Purpose

Defines CRUD operations for job application records and their persistence as flat files on disk.

## Requirements

### Requirement: Create application
The system SHALL create a new job application record when a POST request is made to `/applications` with a JD URL. The application SHALL be assigned a UUID v4 identifier and its `spotted_at` timestamp SHALL be set to the current server time.

#### Scenario: Valid creation request
- **WHEN** a POST request is made to `/applications` with a JSON body containing a `jd_url` field
- **THEN** the system creates an application with a new UUID, sets `spotted_at` to now, and returns HTTP 201 with the created application

#### Scenario: Missing jd_url
- **WHEN** a POST request is made to `/applications` without a `jd_url` field
- **THEN** the system returns HTTP 400

### Requirement: List applications
The system SHALL return all stored application records when a GET request is made to `/applications`.

#### Scenario: Applications exist
- **WHEN** a GET request is made to `/applications`
- **THEN** the system returns HTTP 200 with a JSON array of all application objects

#### Scenario: No applications stored
- **WHEN** a GET request is made to `/applications` and no application files exist
- **THEN** the system returns HTTP 200 with an empty JSON array

### Requirement: Read single application
The system SHALL return a single application record by ID when a GET request is made to `/applications/{id}`.

#### Scenario: Application exists
- **WHEN** a GET request is made to `/applications/{id}` for a known ID
- **THEN** the system returns HTTP 200 with the application object

#### Scenario: Application not found
- **WHEN** a GET request is made to `/applications/{id}` for an unknown ID
- **THEN** the system returns HTTP 404

### Requirement: Update application
The system SHALL allow updating the `jd_url` and/or `resume` fields of an application via PUT to `/applications/{id}`.

#### Scenario: Valid update
- **WHEN** a PUT request is made to `/applications/{id}` with a JSON body containing `jd_url` and/or `resume`
- **THEN** the system updates those fields, sets `updated_at` to now, and returns HTTP 200 with the updated application

#### Scenario: Application not found
- **WHEN** a PUT request is made to `/applications/{id}` for an unknown ID
- **THEN** the system returns HTTP 404

### Requirement: Delete application
The system SHALL permanently remove an application record when a DELETE request is made to `/applications/{id}`.

#### Scenario: Application exists
- **WHEN** a DELETE request is made to `/applications/{id}` for a known ID
- **THEN** the system removes the application file from disk and returns HTTP 204

#### Scenario: Application not found
- **WHEN** a DELETE request is made to `/applications/{id}` for an unknown ID
- **THEN** the system returns HTTP 404

### Requirement: Application persisted as flat file
The system SHALL store each application as `<data-dir>/applications/<uuid>.json`.

#### Scenario: Application created
- **WHEN** a new application is created
- **THEN** the file `<data-dir>/applications/<uuid>.json` exists and contains the application JSON

#### Scenario: Write is atomic
- **WHEN** an application is written
- **THEN** a partial write MUST NOT leave a corrupt file at the target path

### Requirement: Application carries optional JDAnalysis
The `Application` domain type SHALL include an optional `jd_analysis` field of type `JDAnalysis`. When absent, the field SHALL serialize as omitted (not null). Existing application JSON files on disk without this field SHALL deserialize successfully with `jd_analysis` set to nil.

#### Scenario: New application has no JDAnalysis
- **WHEN** a new application is created via POST /applications
- **THEN** the returned application has no `jd_analysis` field

#### Scenario: Existing file without jd_analysis loads cleanly
- **WHEN** the server starts and reads an application JSON file that has no `jd_analysis` key
- **THEN** the application loads without error with `jd_analysis` equal to nil

#### Scenario: JDAnalysis persisted as part of application file
- **WHEN** Hitman runs successfully for an application
- **THEN** the application's JSON file on disk contains the `jd_analysis` object

### Requirement: Application carries optional ResumeScore
The `Application` domain type SHALL include an optional `resume_score` field of type `ResumeScore`. When absent, the field SHALL serialize as omitted (not null). Existing application JSON files on disk without this field SHALL deserialize successfully with `resume_score` set to nil.

#### Scenario: New application has no ResumeScore
- **WHEN** a new application is created via POST /applications
- **THEN** the returned application has no `resume_score` field

#### Scenario: Existing file without resume_score loads cleanly
- **WHEN** the server starts and reads an application JSON file that has no `resume_score` key
- **THEN** the application loads without error with `resume_score` equal to nil

#### Scenario: ResumeScore persisted as part of application file
- **WHEN** Handler runs successfully for an application
- **THEN** the application's JSON file on disk contains the `resume_score` object
