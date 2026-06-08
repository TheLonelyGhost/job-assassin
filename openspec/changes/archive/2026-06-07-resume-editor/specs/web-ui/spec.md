## ADDED Requirements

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

## MODIFIED Requirements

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
