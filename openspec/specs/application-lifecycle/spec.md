# Spec: Application Lifecycle

## Purpose

Defines the rules governing how job applications move through a fixed ordered phase sequence, including advancement, acceptance, rejection, and terminal state enforcement.

## Requirements

### Requirement: Fixed phase enum
The system SHALL enforce a fixed ordered phase sequence: `spotted → applied → screening → interview → offer`. The terminal states are `accepted` and `rejected`. Phase timestamps are set server-side and SHALL NOT be accepted from client input.

#### Scenario: Phase order is enforced
- **WHEN** an advance request is made for an application
- **THEN** the system sets the timestamp for the next phase in sequence and returns the updated application

#### Scenario: Advance from terminal state
- **WHEN** an advance request is made for an application already in a terminal state (`accepted` or `rejected`)
- **THEN** the system returns HTTP 409

#### Scenario: Advance past offer
- **WHEN** an advance request is made for an application in the `offer` phase
- **THEN** the system returns HTTP 409 (use accept or reject instead)

### Requirement: Advance phase
The system SHALL advance an application to the next phase in sequence when a POST is made to `/applications/{id}/advance`. The timestamp for the new phase SHALL be set to the current server time.

#### Scenario: Valid advance
- **WHEN** a POST request is made to `/applications/{id}/advance` and the application is in a non-terminal, pre-offer phase
- **THEN** the next phase timestamp is set to now, `updated_at` is set to now, and HTTP 200 is returned with the updated application

#### Scenario: Application not found
- **WHEN** a POST request is made to `/applications/{id}/advance` for an unknown ID
- **THEN** the system returns HTTP 404

### Requirement: Accept application
The system SHALL mark an application as accepted when a POST is made to `/applications/{id}/accept`. This is only valid from the `offer` phase. `accepted_at` SHALL be set to the current server time.

#### Scenario: Accept from offer phase
- **WHEN** a POST request is made to `/applications/{id}/accept` and the application has reached the `offer` phase
- **THEN** `accepted_at` is set to now, `updated_at` is set to now, and HTTP 200 is returned

#### Scenario: Accept without offer
- **WHEN** a POST request is made to `/applications/{id}/accept` and `offer_at` is not set
- **THEN** the system returns HTTP 409

#### Scenario: Accept already terminal
- **WHEN** a POST request is made to `/applications/{id}/accept` and the application already has `accepted_at` or `rejected_at` set
- **THEN** the system returns HTTP 409

### Requirement: Reject application
The system SHALL mark an application as rejected when a POST is made to `/applications/{id}/reject`. Rejection is valid from `applied`, `screening`, `interview`, or `offer` phases. `rejected_at` SHALL be set to the current server time.

#### Scenario: Reject from valid phase
- **WHEN** a POST request is made to `/applications/{id}/reject` and the application has at least `applied_at` set and no terminal timestamp
- **THEN** `rejected_at` is set to now, `updated_at` is set to now, and HTTP 200 is returned

#### Scenario: Reject from spotted only
- **WHEN** a POST request is made to `/applications/{id}/reject` and only `spotted_at` is set
- **THEN** the system returns HTTP 409 (use delete to remove a spotted application)

#### Scenario: Reject already terminal
- **WHEN** a POST request is made to `/applications/{id}/reject` and the application already has `accepted_at` or `rejected_at` set
- **THEN** the system returns HTTP 409

### Requirement: Terminal state exclusivity
The system SHALL enforce that `accepted_at` and `rejected_at` are mutually exclusive. An application MUST NOT have both set.

#### Scenario: Cannot accept a rejected application
- **WHEN** a POST request is made to `/applications/{id}/accept` and `rejected_at` is already set
- **THEN** the system returns HTTP 409

#### Scenario: Cannot reject an accepted application
- **WHEN** a POST request is made to `/applications/{id}/reject` and `accepted_at` is already set
- **THEN** the system returns HTTP 409

### Requirement: Rejection phase inference
The phase at which rejection occurred SHALL be inferrable from the timestamps present on the application record without an explicit rejection-phase field.

#### Scenario: Rejected after screening
- **WHEN** an application has `spotted_at`, `applied_at`, `screening_at`, and `rejected_at` set, with `interview_at` null
- **THEN** it is understood to have been rejected after the screening phase
