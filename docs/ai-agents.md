# AI Agents

Job Assassin includes an optional AI pipeline for analyzing job descriptions and tailoring resumes. The pipeline has three agents, each triggered manually from the application editor at `/applications/{id}/editor`.

## Prerequisites

1. AI must be configured in `server.hcl` (see [AI Configuration](ai-config.md))
2. An application must exist with a `jd_url`
3. **Hitman must be run before Ghostwriter or Handler**

## The Three Agents

### Hitman — Job Description Analyzer

**Endpoint:** `POST /applications/{id}/analyze`

Fetches the application's job description URL, converts the page to Markdown, and sends it to the configured LLM to extract structured information:

- `required_skills` — hard requirements
- `preferred_skills` — nice-to-haves
- `qualifications` — education, certifications, years of experience
- `keywords` — important technologies and domain terms
- `company_name` — the hiring company
- `role_name` — the job title
- `raw_markdown` — full Markdown text of the fetched job description page
- `analyzed_at` — timestamp of when the analysis was performed

The result is persisted on the application as `jd_analysis`. Re-running Hitman overwrites the previous analysis.

**Response:** `JDAnalysis` object (HTTP 200)

**Errors:**
- `404` — application not found
- `502` — AI backend error or failed to fetch/parse the JD
- `503` — AI not configured
- `504` — AI request timed out

### Ghostwriter — Resume Tailor

**Endpoint:** `POST /applications/{id}/draft`

Requires Hitman to have run first. Takes the stored `JDAnalysis` and the master resume, then asks the LLM to produce a tailored `JSONResume` document that emphasizes relevant experience and uses job description keywords.

The draft is returned in the response body — it is **not automatically saved** to the application. The application editor populates the resume form with the draft so the user can review, edit, and save explicitly.

**Response:** `{"resume": {...JSONResume...}}` (HTTP 200)

**Errors:**
- `404` — application not found
- `422` — Hitman has not been run (no `jd_analysis` on application)
- `502` — AI backend error or malformed response
- `503` — AI not configured
- `504` — AI request timed out

### Handler — Resume Scorer

**Endpoint:** `POST /applications/{id}/score`

**Request body:** `{"resume": {...JSONResume...}}`

Requires Hitman to have run first. Scores the **provided resume** (from the request body, not the persisted `application.resume`) against the stored `JDAnalysis`. This allows scoring an unsaved draft before committing it.

Returns a `ResumeScore` with:
- `score` — 0–100 integer
- `likelihood` — `"low"`, `"medium"`, or `"high"`
- `strengths` — resume elements that match the job
- `gaps` — skills or qualifications the job requires that are missing
- `scored_at` — timestamp of when the score was produced

The score is persisted on the application as `resume_score`. Re-running Handler overwrites the previous score.

**Response:** `ResumeScore` object (HTTP 200)

**Errors:**
- `400` — missing `resume` in request body
- `404` — application not found
- `422` — Hitman has not been run
- `502` — AI backend error or malformed response
- `503` — AI not configured
- `504` — AI request timed out

## Recommended Workflow

1. Create or open an application from the main page
2. Click **Edit Resume** to open the application editor
3. Click **Hitman** — wait for the JD analysis to appear
4. Click **Ghostwriter** — the form populates with a tailored resume draft
5. Review and edit the draft as needed
6. Click **Handler** — review the compatibility score and gaps
7. Make any final edits, then click **Save to Application**
