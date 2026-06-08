# Web UI

Job Assassin includes a browser-based interface available at `https://127.0.0.1:8983` (or whatever address and port you configured).

## Accessing the UI

Start the server and navigate to:

```
https://127.0.0.1:8983
```

On first visit your browser may show a certificate warning because the TLS certificate is self-signed. See [TLS Credential Bootstrap](tls-credential-bootstrap.md) for instructions on trusting the certificate to suppress this warning.

## Features

### Tracking a new job

Enter the URL of a job description in the input field at the top of the page and click **Track Job**. The application is added immediately in the `spotted` phase.

### Viewing applications

All tracked applications are displayed in a table showing:

- **Job URL** — a clickable link to the original job description
- **Phase** — the current phase of the application (e.g., `spotted`, `applied`, `interview`)
- **Actions** — buttons available for the current state

### Advancing an application

Click **Advance** to move the application to the next phase. The button is available for any non-terminal application that has not yet reached the `offer` phase. See [Application Lifecycle](application-lifecycle.md) for the full phase sequence.

### Accepting an offer

Once an application reaches the `offer` phase, an **Accept** button appears. Click it to mark the application as accepted.

### Rejecting an application

A **Reject** button is available for any application that has been at least `applied` and is not yet terminal. Click it to close out the application as rejected.

### Deleting an application

Click **Delete** to permanently remove an application from the list. This action cannot be undone.

## Limitations

- There is no authentication; anyone who can reach the server address can use the UI.

## JSON Resume Editor

The web UI includes a structured editor for composing and validating [JSON Resume](https://jsonresume.org/schema/) documents, available at `/editor`.

### Accessing the editor

Navigate to:

```
https://127.0.0.1:8983/editor
```

Or click the **Open JSON Resume Editor** link on the main page.

### Using the editor

**Paste an existing resume**

Paste any existing JSON Resume document into the textarea at the top of the page. The editor parses the JSON and populates all form fields automatically. If the JSON is invalid a parse error is shown inline and the fields are left unchanged. Clearing the textarea resets all fields.

**Edit structured fields**

The editor provides form fields for all JSON Resume v1.0.0 sections: `basics` (including `location` and `profiles`), `work`, `volunteer`, `education`, `awards`, `certificates`, `publications`, `skills`, `languages`, `interests`, `references`, `projects`, and `meta`.

Array sections (e.g., `work`, `education`) show a list of cards. Use **+ Add** to add an entry and **Delete** to remove one. Fields within a card that accept multiple string values (e.g., `highlights`, `keywords`, `courses`) show their own add/remove controls.

The `meta` section is a raw JSON textarea; enter any valid JSON object.

**Generate JSON**

Click **Generate JSON** to serialise the current form state into a JSON Resume document. The result appears in the read-only output textarea at the bottom and is also written back to the paste textarea at the top. Empty and null fields are omitted. The `$schema` field is never emitted.

**Validate**

Click **Validate** to POST the generated JSON to `POST /resume/validate` and display the result inline. A green banner indicates a valid document. A red banner lists each validation error with its JSON pointer location and message.

**Copy output**

Select all text in the read-only output textarea and copy it for use in API calls or other tools.
