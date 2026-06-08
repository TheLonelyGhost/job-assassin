# Master Resume

Job Assassin stores a single master resume in [JSONResume](https://jsonresume.org/schema/) format. This serves as a base you can attach (in whole or in part) to individual applications.

## Endpoints

### Get the master resume

```
GET /resume
```

Returns the stored resume object (HTTP 200), or HTTP 404 if no master resume has been saved yet.

### Save the master resume

```
PUT /resume
Content-Type: application/json

{ ... }
```

Replaces the stored resume with the provided JSONResume document. The full schema is accepted; all fields are optional.

## JSONResume Fields

The master resume follows the [JSONResume schema](https://jsonresume.org/schema/). Commonly used top-level fields:

| Field | Description |
|-------|-------------|
| `basics` | Name, contact info, summary |
| `work` | Work history entries |
| `education` | Education history |
| `skills` | Skills list |
| `projects` | Personal or professional projects |
| `certificates` | Certifications |
| `languages` | Spoken languages |
| `interests` | Interests / hobbies |
| `references` | References |
| `publications` | Published works |
| `volunteer` | Volunteer experience |
| `awards` | Awards and recognitions |
| `meta` | Schema metadata |

### Validate a JSON Resume document

```
POST /resume/validate
Content-Type: application/json

{ ... }
```

Validates the submitted JSON body against the embedded JSON Resume v1.0.0 schema. This endpoint is stateless — it does not read from or write to the stored master resume.

**Responses**

| Status | Meaning |
|--------|---------|
| `200` | Document conforms to the schema. Body: `{"valid": true}` |
| `400` | Body is not valid JSON. Body: `{"valid": false, "errors": [{"location": "", "message": "invalid JSON"}]}` |
| `422` | Body is valid JSON but fails schema validation. Body: `{"valid": false, "errors": [...]}` |

Each error object in the `errors` array has:

| Field | Type | Description |
|-------|------|-------------|
| `location` | string | JSON pointer path to the failing field (e.g., `/basics/email`) |
| `message` | string | Human-readable description of the validation failure |

**Example — valid document:**

```json
POST /resume/validate
{"basics": {"name": "Jane Doe"}}

HTTP 200
{"valid": true}
```

**Example — schema violation:**

```json
POST /resume/validate
{"basics": {"email": 12345}}

HTTP 422
{"valid": false, "errors": [{"location": "/basics/email", "message": "expected string"}]}
```

**Example — malformed JSON:**

```
POST /resume/validate
{not json

HTTP 400
{"valid": false, "errors": [{"location": "", "message": "invalid JSON"}]}
```

> **Tip:** Use the [JSON Resume Editor](/editor) at `/editor` to compose and validate documents interactively in the browser.

## Attaching a Resume to an Application

When updating an application (`PUT /applications/{id}`), include a `resume` field with a JSONResume object. This snapshot is stored with the application independently of the master resume.

See [Application Tracking](application-tracking.md) for the full update API.
