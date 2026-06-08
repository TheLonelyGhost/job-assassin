# Spec: Web UI

## Purpose

Defines the embedded web UI served by the Go binary, including application listing, creation, and phase management interactions.

## Requirements

### Requirement: Web UI served by Go binary
The system SHALL serve a plain HTML + vanilla JS web UI from the same HTTP server as the API. UI assets SHALL be embedded in the binary at build time using `go:embed`. The web UI SHALL include the main application tracker page at `/` and the JSON Resume editor page at `/editor`.

#### Scenario: Root path serves UI
- **WHEN** a GET request is made to `/`
- **THEN** the system returns the `index.html` file with HTTP 200

#### Scenario: Editor path serves UI
- **WHEN** a GET request is made to `/editor`
- **THEN** the system returns the editor page with HTTP 200

#### Scenario: Binary runs standalone
- **WHEN** the compiled binary is executed
- **THEN** both the main UI and the editor are accessible without any external asset files on disk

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

### Requirement: Editor page served by Go binary
The system SHALL serve the JSON Resume editor page at `GET /editor` via an explicit Go route handler. The editor page SHALL be embedded in the binary at build time using `go:embed`. The existing FileServer catch-all SHALL NOT be relied upon to serve the editor page.

#### Scenario: Editor path serves page
- **WHEN** a GET request is made to `/editor`
- **THEN** the system returns the editor HTML page with HTTP 200 and `Content-Type: text/html`

### Requirement: Main page links to editor from JSON Resume input contexts
The main page (`/`) SHALL include a link to `/editor` wherever a form input expects a JSON Resume string. The link SHALL open the editor in a new browser tab.

#### Scenario: Master resume input includes editor link
- **WHEN** the user views the main page
- **THEN** a link to `/editor` with `target="_blank"` is present adjacent to any JSON Resume string input on that page

### Requirement: Application-scoped editor route registered
The system SHALL register `GET /applications/{id}/editor` as an explicit route handler in the router. This route SHALL serve the application editor HTML page (a distinct embedded asset from the generic editor).

#### Scenario: Application editor route responds
- **WHEN** a GET request is made to `/applications/{id}/editor`
- **THEN** the system returns HTTP 200 with `Content-Type: text/html`

### Requirement: GET /config endpoint registered
The system SHALL register `GET /config` as an explicit route handler in the router. This route SHALL return a JSON object with server capability flags.

#### Scenario: Config endpoint responds
- **WHEN** a GET request is made to `/config`
- **THEN** the system returns HTTP 200 with a JSON body containing at minimum `"ai_enabled"`

### Requirement: AI agent endpoints registered
The system SHALL register the following routes: `POST /applications/{id}/analyze`, `POST /applications/{id}/draft`, and `POST /applications/{id}/score`.

#### Scenario: Analyze endpoint registered
- **WHEN** a POST request is made to `/applications/{id}/analyze`
- **THEN** the system routes the request to the Hitman handler (not a 404 or 405)

#### Scenario: Draft endpoint registered
- **WHEN** a POST request is made to `/applications/{id}/draft`
- **THEN** the system routes the request to the Ghostwriter handler

#### Scenario: Score endpoint registered
- **WHEN** a POST request is made to `/applications/{id}/score`
- **THEN** the system routes the request to the Handler handler
