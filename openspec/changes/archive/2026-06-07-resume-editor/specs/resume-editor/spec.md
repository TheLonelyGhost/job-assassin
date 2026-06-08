## ADDED Requirements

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
