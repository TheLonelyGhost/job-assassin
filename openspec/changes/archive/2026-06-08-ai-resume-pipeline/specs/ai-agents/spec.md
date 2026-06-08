# Spec: AI Agents

## Purpose

Defines the three AI agent HTTP endpoints — Hitman (JD analyzer), Ghostwriter (resume tailor), and Handler (resume scorer) — their request/response shapes, preconditions, domain types, and error behavior.

## ADDED Requirements

### Requirement: JDAnalysis domain type
The system SHALL define a `JDAnalysis` type with the following fields: `required_skills` ([]string), `preferred_skills` ([]string), `qualifications` ([]string), `keywords` ([]string), `company_name` (string), `role_name` (string), `raw_markdown` (string, the full Markdown text fetched from the JD URL), and `analyzed_at` (timestamp). This type is stored on the `Application` as `jd_analysis`.

#### Scenario: JDAnalysis persisted after Hitman
- **WHEN** Hitman runs successfully for an application
- **THEN** `app.jd_analysis` is non-nil and its `analyzed_at` reflects the time of the call

### Requirement: ResumeScore domain type
The system SHALL define a `ResumeScore` type with the following fields: `score` (integer 0–100), `likelihood` (string: "low", "medium", or "high"), `strengths` ([]string), `gaps` ([]string), and `scored_at` (timestamp). This type is stored on the `Application` as `resume_score`.

#### Scenario: ResumeScore persisted after Handler
- **WHEN** Handler runs successfully for an application
- **THEN** `app.resume_score` is non-nil and its `scored_at` reflects the time of the call

### Requirement: Hitman — POST /applications/{id}/analyze
The system SHALL provide a `POST /applications/{id}/analyze` endpoint that fetches the application's `jd_url`, converts the page to Markdown, sends it to the configured LLM with a system prompt instructing it to extract structured job description data, and persists the resulting `JDAnalysis` on the application. Subsequent calls SHALL overwrite the previous `JDAnalysis`.

#### Scenario: Successful analysis
- **WHEN** a POST request is made to `/applications/{id}/analyze` and the LLM returns a valid JDAnalysis
- **THEN** the system returns HTTP 200 with the `JDAnalysis` JSON and persists it on the application

#### Scenario: Application not found
- **WHEN** a POST request is made to `/applications/{id}/analyze` for an unknown ID
- **THEN** the system returns HTTP 404

#### Scenario: AI not configured
- **WHEN** a POST request is made to `/applications/{id}/analyze` and no `ai {}` block is present
- **THEN** the system returns HTTP 503 with a descriptive error

#### Scenario: JD URL fetch fails
- **WHEN** the JD URL cannot be fetched (network error, non-2xx response)
- **THEN** the system returns HTTP 502 with a descriptive error

#### Scenario: LLM returns malformed JSON
- **WHEN** the LLM response cannot be parsed as a valid `JDAnalysis`
- **THEN** the system returns HTTP 502 with a descriptive error

#### Scenario: LLM call times out
- **WHEN** the LLM does not respond within the configured timeout
- **THEN** the system returns HTTP 504 with a descriptive error

#### Scenario: Re-running Hitman overwrites prior analysis
- **WHEN** Hitman is run on an application that already has a `jd_analysis`
- **THEN** the existing `jd_analysis` is replaced with the new result

### Requirement: Ghostwriter — POST /applications/{id}/draft
The system SHALL provide a `POST /applications/{id}/draft` endpoint that sends the application's persisted `JDAnalysis` (including `raw_markdown`) and the master resume to the configured LLM with a system prompt instructing it to produce a tailored `JSONResume` document. The tailored resume SHALL be returned in the response body and SHALL NOT be automatically saved to the application.

#### Scenario: Successful draft
- **WHEN** a POST request is made to `/applications/{id}/draft` and the application has a `jd_analysis`
- **THEN** the system returns HTTP 200 with a `{"resume": {...JSONResume...}}` body

#### Scenario: Hitman not yet run
- **WHEN** a POST request is made to `/applications/{id}/draft` and `app.jd_analysis` is nil
- **THEN** the system returns HTTP 422 with an error indicating Hitman must be run first

#### Scenario: Application not found
- **WHEN** a POST request is made to `/applications/{id}/draft` for an unknown ID
- **THEN** the system returns HTTP 404

#### Scenario: AI not configured
- **WHEN** a POST request is made to `/applications/{id}/draft` and no `ai {}` block is present
- **THEN** the system returns HTTP 503 with a descriptive error

#### Scenario: LLM returns malformed JSON
- **WHEN** the LLM response cannot be parsed as a valid `JSONResume`
- **THEN** the system returns HTTP 502 with a descriptive error

#### Scenario: LLM call times out
- **WHEN** the LLM does not respond within the configured timeout
- **THEN** the system returns HTTP 504 with a descriptive error

#### Scenario: Draft not auto-saved
- **WHEN** Ghostwriter returns a draft resume
- **THEN** `app.resume` is unchanged until the user explicitly saves via PUT /applications/{id}

### Requirement: Handler — POST /applications/{id}/score
The system SHALL provide a `POST /applications/{id}/score` endpoint that accepts a `{"resume": {...JSONResume...}}` request body, sends the provided resume and the application's persisted `JDAnalysis` to the configured LLM with a system prompt instructing it to score compatibility, and persists the resulting `ResumeScore` on the application.

#### Scenario: Successful score
- **WHEN** a POST request is made to `/applications/{id}/score` with a valid resume body and the application has a `jd_analysis`
- **THEN** the system returns HTTP 200 with the `ResumeScore` JSON and persists it on the application

#### Scenario: Hitman not yet run
- **WHEN** a POST request is made to `/applications/{id}/score` and `app.jd_analysis` is nil
- **THEN** the system returns HTTP 422 with an error indicating Hitman must be run first

#### Scenario: Missing resume in request body
- **WHEN** a POST request is made to `/applications/{id}/score` without a `resume` field in the body
- **THEN** the system returns HTTP 400

#### Scenario: Application not found
- **WHEN** a POST request is made to `/applications/{id}/score` for an unknown ID
- **THEN** the system returns HTTP 404

#### Scenario: AI not configured
- **WHEN** a POST request is made to `/applications/{id}/score` and no `ai {}` block is present
- **THEN** the system returns HTTP 503 with a descriptive error

#### Scenario: LLM returns malformed JSON
- **WHEN** the LLM response cannot be parsed as a valid `ResumeScore`
- **THEN** the system returns HTTP 502 with a descriptive error

#### Scenario: LLM call times out
- **WHEN** the LLM does not respond within the configured timeout
- **THEN** the system returns HTTP 504 with a descriptive error

#### Scenario: Re-running Handler overwrites prior score
- **WHEN** Handler is run on an application that already has a `resume_score`
- **THEN** the existing `resume_score` is replaced with the new result

### Requirement: AI agent endpoints require AI to be configured
All three agent endpoints (`/analyze`, `/draft`, `/score`) SHALL return HTTP 503 when the `ai {}` block is absent from `server.hcl`, regardless of other request validity.

#### Scenario: 503 when AI not configured
- **WHEN** any agent endpoint is called and AI is not configured
- **THEN** the response is HTTP 503 with `{"error": "AI is not configured; add an ai {} block to server.hcl"}`
