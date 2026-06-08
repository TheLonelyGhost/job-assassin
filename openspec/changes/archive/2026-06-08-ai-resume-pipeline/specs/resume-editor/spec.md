## ADDED Requirements

### Requirement: Application-scoped editor route
The system SHALL serve a second JSON Resume editor page at `GET /applications/{id}/editor`. This page SHALL be embedded in the binary at build time using `go:embed` and served by an explicit route handler. The existing generic editor at `GET /editor` SHALL remain unchanged.

#### Scenario: Application editor path serves page
- **WHEN** a GET request is made to `/applications/{id}/editor` for a known application ID
- **THEN** the system returns the application editor HTML page with HTTP 200 and `Content-Type: text/html`

#### Scenario: Application not found
- **WHEN** a GET request is made to `/applications/{id}/editor` for an unknown application ID
- **THEN** the system returns HTTP 404

#### Scenario: Binary runs standalone
- **WHEN** the compiled binary is executed
- **THEN** both `/editor` and `/applications/{id}/editor` are accessible without any external asset files on disk

### Requirement: Application editor loads application context on mount
The application editor page SHALL, on load, issue a `GET /applications/{id}` request (where `{id}` is taken from the page URL) and use the result to populate the JD URL display and pre-populate the resume form if the application has a saved resume.

#### Scenario: Application has a saved resume
- **WHEN** the user navigates to `/applications/{id}/editor` and the application has a `resume` field
- **THEN** the resume form is pre-populated with the application's resume data

#### Scenario: Application has no saved resume
- **WHEN** the user navigates to `/applications/{id}/editor` and the application has no `resume` field
- **THEN** the resume form is empty and ready for input

### Requirement: Application editor displays read-only JD URL
The application editor page SHALL display the application's `jd_url` as a read-only text field. The user SHALL NOT be able to edit the JD URL from this page.

#### Scenario: JD URL displayed
- **WHEN** the user views the application editor
- **THEN** the application's `jd_url` is shown in a read-only field

### Requirement: Application editor provides Save to Application action
The application editor page SHALL provide a "Save to Application" button that submits the current form's generated JSON to `PUT /applications/{id}` with `{"resume": <generatedJSON>}` and updates the application's resume.

#### Scenario: Successful save
- **WHEN** the user clicks "Save to Application"
- **THEN** a PUT request is made to `/applications/{id}` with the current form JSON and the application's resume is updated

#### Scenario: Save failure
- **WHEN** the PUT request fails
- **THEN** the editor displays an inline error message

### Requirement: Application editor shows AI panel when AI is enabled
The application editor page SHALL, on load, issue a `GET /config` request. When `ai_enabled` is `true`, the page SHALL render an AI panel containing the read-only JD URL field, a loading spinner (hidden by default), and three buttons: "Hitman", "Ghostwriter", and "Handler". When `ai_enabled` is `false`, the AI panel SHALL NOT be rendered.

#### Scenario: AI enabled — panel shown
- **WHEN** the user navigates to `/applications/{id}/editor` and `GET /config` returns `{"ai_enabled": true}`
- **THEN** the AI panel with Hitman, Ghostwriter, and Handler buttons is visible

#### Scenario: AI disabled — panel hidden
- **WHEN** the user navigates to `/applications/{id}/editor` and `GET /config` returns `{"ai_enabled": false}`
- **THEN** no AI panel is rendered

### Requirement: AI panel shows loading spinner during agent calls
While any AI agent call is in progress, the application editor SHALL disable all three agent buttons and display a loading spinner. When the call completes (success or error), the spinner SHALL be hidden and the buttons re-enabled.

#### Scenario: Spinner shown during call
- **WHEN** the user clicks an agent button and the request is pending
- **THEN** the loading spinner is visible and all agent buttons are disabled

#### Scenario: Spinner hidden after completion
- **WHEN** the agent call returns (success or error)
- **THEN** the loading spinner is hidden and the agent buttons are re-enabled

### Requirement: Hitman button triggers JD analysis
Clicking the "Hitman" button in the AI panel SHALL issue a `POST /applications/{id}/analyze` request and display the returned `JDAnalysis` in a collapsible results panel below the buttons.

#### Scenario: Successful analysis displayed
- **WHEN** the user clicks "Hitman" and the call succeeds
- **THEN** the JDAnalysis result (required skills, preferred skills, qualifications, role name, company name) is shown in the results panel

#### Scenario: Analysis error displayed
- **WHEN** the user clicks "Hitman" and the call fails
- **THEN** an inline error message is shown in the results panel

### Requirement: Ghostwriter button triggers resume draft
Clicking the "Ghostwriter" button in the AI panel SHALL issue a `POST /applications/{id}/draft` request. On success, the returned resume SHALL be used to populate the editor form (equivalent to pasting the JSON into the paste textarea). On HTTP 422, the editor SHALL display an error indicating Hitman must be run first.

#### Scenario: Successful draft populates form
- **WHEN** the user clicks "Ghostwriter" and the call succeeds
- **THEN** the editor form is populated with the returned resume JSON

#### Scenario: Hitman not run — error shown
- **WHEN** the user clicks "Ghostwriter" and the server returns HTTP 422
- **THEN** an inline error message is shown indicating Hitman must be run first

### Requirement: Handler button triggers resume scoring
Clicking the "Handler" button in the AI panel SHALL generate the current form JSON, issue a `POST /applications/{id}/score` request with `{"resume": <currentFormJSON>}` as the body, and display the returned `ResumeScore` in the results panel. On HTTP 422, the editor SHALL display an error indicating Hitman must be run first.

#### Scenario: Successful score displayed
- **WHEN** the user clicks "Handler" and the call succeeds
- **THEN** the ResumeScore (score, likelihood, strengths, gaps) is shown in the results panel

#### Scenario: Hitman not run — error shown
- **WHEN** the user clicks "Handler" and the server returns HTTP 422
- **THEN** an inline error message is shown indicating Hitman must be run first

### Requirement: Generic editor unchanged
The existing `GET /editor` page SHALL NOT include application context, AI panel, JD URL field, or "Save to Application" button. It SHALL continue to function as a standalone JSON Resume editor.

#### Scenario: Generic editor has no AI features
- **WHEN** the user navigates to `/editor`
- **THEN** no AI panel, no JD URL field, and no "Save to Application" button are present
