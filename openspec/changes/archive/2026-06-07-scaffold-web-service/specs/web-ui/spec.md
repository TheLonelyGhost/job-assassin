## ADDED Requirements

### Requirement: Web UI served by Go binary
The system SHALL serve a plain HTML + vanilla JS web UI from the same HTTP server as the API. UI assets SHALL be embedded in the binary at build time using `go:embed`.

#### Scenario: Root path serves UI
- **WHEN** a GET request is made to `/`
- **THEN** the system returns the `index.html` file with HTTP 200

#### Scenario: Binary runs standalone
- **WHEN** the compiled binary is executed
- **THEN** the web UI is accessible without any external asset files on disk

### Requirement: UI lists all applications
The web UI SHALL display all stored job applications, showing at minimum the JD URL and current phase for each.

#### Scenario: Applications present
- **WHEN** the user loads the UI
- **THEN** all applications are fetched from `GET /applications` and rendered in the page

#### Scenario: No applications
- **WHEN** the user loads the UI and no applications exist
- **THEN** the UI displays an empty state message

### Requirement: UI supports creating an application
The web UI SHALL allow the user to create a new application by entering a JD URL.

#### Scenario: Create via UI
- **WHEN** the user submits the create form with a JD URL
- **THEN** a POST request is made to `/applications` and the new application appears in the list

### Requirement: UI supports advancing and terminating application phases
The web UI SHALL allow the user to advance, accept, or reject an application from the application detail view.

#### Scenario: Advance phase
- **WHEN** the user clicks the advance action for a non-terminal application
- **THEN** a POST request is made to `/applications/{id}/advance` and the updated phase is reflected in the UI

#### Scenario: Accept application
- **WHEN** the user clicks accept for an application in the offer phase
- **THEN** a POST request is made to `/applications/{id}/accept` and the terminal state is reflected in the UI

#### Scenario: Reject application
- **WHEN** the user clicks reject for an eligible application
- **THEN** a POST request is made to `/applications/{id}/reject` and the terminal state is reflected in the UI
