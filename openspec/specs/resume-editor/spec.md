# Spec: Resume Editor

## Purpose

Defines the JSON Resume editor page served by the Go binary, providing a structured form-based interface for building and editing JSON Resume documents.

## Requirements

### Requirement: Editor served by Go binary
The system SHALL serve the JSON Resume editor as a plain HTML + vanilla JS page at `GET /editor`, embedded in the binary at build time using `go:embed`.

#### Scenario: Editor path serves page
- **WHEN** a GET request is made to `/editor`
- **THEN** the system returns the editor HTML page with HTTP 200

#### Scenario: Binary runs standalone
- **WHEN** the compiled binary is executed
- **THEN** the editor is accessible at `/editor` without any external asset files on disk

### Requirement: Editor accepts paste of existing JSON Resume
The editor page SHALL provide a textarea input at the top of the page where the user may optionally paste an existing JSON Resume document. When the input field changes, the editor SHALL parse the pasted JSON and populate all form fields with its contents.

#### Scenario: Valid JSON Resume pasted
- **WHEN** the user pastes a valid JSON Resume string into the input textarea
- **THEN** all structured form fields are populated with values from the pasted document

#### Scenario: Invalid JSON pasted
- **WHEN** the user pastes a string that is not valid JSON into the input textarea
- **THEN** the editor displays an inline parse error and leaves existing form fields unchanged

#### Scenario: Input textarea cleared
- **WHEN** the user clears the input textarea
- **THEN** all form fields are reset to empty

### Requirement: Editor provides structured form for all JSON Resume sections
The editor SHALL render a structured form covering all JSON Resume v1.0.0 top-level sections: `basics`, `work`, `volunteer`, `education`, `awards`, `certificates`, `publications`, `skills`, `languages`, `interests`, `references`, `projects`, and `meta`. The `$schema` field SHALL NOT be exposed in the editor.

#### Scenario: Basics section
- **WHEN** the user views the editor
- **THEN** a `basics` section is present with individual inputs for `name`, `label`, `image`, `email`, `phone`, `url`, `summary`, and sub-forms for `location` and `profiles`

#### Scenario: Array sections
- **WHEN** the user views any array section (work, volunteer, education, awards, certificates, publications, skills, languages, interests, references, projects)
- **THEN** the section displays a list of entry cards, each expandable for editing, with add and delete controls

#### Scenario: String-array sub-fields
- **WHEN** a section entry contains a string-array field (e.g., `highlights`, `keywords`, `courses`, `roles`)
- **THEN** the field is rendered as a list of text inputs with add and delete controls for individual items

#### Scenario: Meta section as raw JSON textarea
- **WHEN** the user views the `meta` section
- **THEN** it is rendered as a raw JSON textarea accepting any valid JSON object

### Requirement: Editor generates copy-pasteable JSON Resume output
The editor SHALL provide a "Generate JSON" action that serializes the current form state into a JSON Resume document string and writes it to a read-only output textarea. The user SHALL be able to copy the output string for use in other form fields.

#### Scenario: Generate JSON from populated form
- **WHEN** the user clicks "Generate JSON"
- **THEN** the output textarea is populated with a JSON Resume document reflecting the current form state

#### Scenario: Generate JSON with empty form
- **WHEN** the user clicks "Generate JSON" with all fields empty
- **THEN** the output textarea is populated with an empty JSON object (`{}`)

#### Scenario: Output textarea is read-only
- **WHEN** the output textarea is populated
- **THEN** the user cannot directly edit the output textarea content

#### Scenario: Output updates input textarea
- **WHEN** the user clicks "Generate JSON"
- **THEN** the input textarea at the top of the page is also updated with the generated JSON string

### Requirement: Editor supports server-side JSON Resume validation
The editor SHALL provide a "Validate" action that submits the current form's generated JSON to `POST /resume/validate` and displays the result inline.

#### Scenario: Valid document
- **WHEN** the user clicks "Validate" and the generated JSON conforms to the JSON Resume v1.0.0 schema
- **THEN** the editor displays a success indicator

#### Scenario: Invalid document
- **WHEN** the user clicks "Validate" and the generated JSON does not conform to the JSON Resume v1.0.0 schema
- **THEN** the editor displays each validation error with its location and message

#### Scenario: Validate and Generate are independent
- **WHEN** the user clicks "Generate JSON" without clicking "Validate"
- **THEN** the output textarea is populated regardless of schema validity

### Requirement: Editor page links to itself only from external pages
Pages that contain form inputs expecting a JSON Resume string SHALL include a link to `/editor` that opens in a new browser tab. The editor page itself SHALL NOT link back to itself.

#### Scenario: Link from JSON Resume input context
- **WHEN** a page contains an input that accepts a JSON Resume string
- **THEN** that page includes an "Open JSON Resume Editor" link pointing to `/editor` with `target="_blank"`

#### Scenario: No self-link on editor page
- **WHEN** the user is viewing `/editor`
- **THEN** no link to `/editor` is present on the page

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
