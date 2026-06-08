## ADDED Requirements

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
