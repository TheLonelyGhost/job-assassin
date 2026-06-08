# Resume Editor

Job Assassin provides two resume editor pages.

## Generic Editor — `/editor`

A standalone JSON Resume editor with no application context. Use it to build or edit a JSON Resume document from scratch. Open from the main page via "Open JSON Resume Editor".

Features:
- Paste existing JSON Resume to populate the form
- Structured form for all JSON Resume v1.0.0 sections
- "Generate JSON" to produce a formatted JSON string
- "Validate" to check the document against the JSON Resume schema

## Application Editor — `/applications/{id}/editor`

An application-scoped resume editor. Reached by clicking **Edit Resume** on any application in the main page.

Features (all of the generic editor, plus):
- **Loads application context** — pre-populates the form with the application's saved resume (if any)
- **Read-only JD URL** — displays the application's job description URL for reference
- **Save to Application** — saves the current form content as the application's resume via `PUT /applications/{id}`
- **AI panel** (visible only when AI is configured in `server.hcl`):
  - **Hitman** — analyzes the job description and extracts skills, qualifications, and keywords
  - **Ghostwriter** — tailors your master resume to the job description (populates the form; does not auto-save)
  - **Handler** — scores the current form content against the job description
  - Loading spinner during AI calls

See [AI Agents](ai-agents.md) for a full description of the pipeline.
