# Application Tracking

Job Assassin exposes a REST API for managing job applications. All requests and responses use JSON.

## Base URL

```
https://127.0.0.1:8983
```

## Endpoints

### List all applications

```
GET /applications
```

Returns an array of all application objects.

### Create an application

```
POST /applications
Content-Type: application/json

{"jd_url": "https://example.com/jobs/123"}
```

`jd_url` (string, required) — URL of the job description. The application is created in the `spotted` phase automatically.

Returns the created application with HTTP `201 Created`.

### Get an application

```
GET /applications/{id}
```

Returns a single application by ID. Returns `404` if not found.

### Update an application

```
PUT /applications/{id}
Content-Type: application/json

{
  "jd_url": "https://example.com/jobs/456",
  "resume": { ... }
}
```

Both fields are optional. Omit any field you do not want to change.

- `jd_url` (string) — update the job description URL
- `resume` (object) — attach or replace the [JSONResume](https://jsonresume.org/schema/) snapshot for this application

### Delete an application

```
DELETE /applications/{id}
```

Permanently removes the application. Returns `204 No Content` on success.

### Advance an application

```
POST /applications/{id}/advance
```

Moves the application to the next phase. See [Application Lifecycle](application-lifecycle.md) for the phase order and rules.

### Accept an offer

```
POST /applications/{id}/accept
```

Marks the application as accepted. Requires the application to be in the `offer` phase.

### Reject an application

```
POST /applications/{id}/reject
```

Marks the application as rejected. Requires the application to have at least reached the `applied` phase.

## Application Object

```json
{
  "id": "01J...",
  "jd_url": "https://example.com/jobs/123",
  "resume": null,
  "jd_analysis": null,
  "resume_score": null,
  "phases": {
    "spotted_at": "2026-01-01T10:00:00Z",
    "applied_at": "2026-01-02T09:00:00Z",
    "screening_at": null,
    "interview_at": null,
    "offer_at": null,
    "accepted_at": null,
    "rejected_at": null
  },
  "created_at": "2026-01-01T10:00:00Z",
  "updated_at": "2026-01-02T09:00:00Z"
}
```

Phase timestamp fields are `null` until that phase is reached.

`jd_analysis` is populated when the [Hitman agent](ai-agents.md) runs successfully. `resume_score` is populated when the [Handler agent](ai-agents.md) runs successfully. Both fields are `null` (omitted) until their respective agents are triggered.
