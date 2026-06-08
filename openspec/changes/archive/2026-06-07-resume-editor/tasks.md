## 1. Go Dependency and Schema File

- [x] 1.1 Download the JSON Resume v1.0.0 schema from `https://raw.githubusercontent.com/jsonresume/resume-schema/master/schema.json` and commit it to `internal/schema/schema.json`
- [x] 1.2 Add `github.com/santhosh-tekuri/jsonschema/v6` to `go.mod` and `go.sum` via `go get`

## 2. Schema Validation Package

- [x] 2.1 Create `internal/schema/jsonresume.go` with a `//go:embed schema.json` directive, a `ValidationError` struct (`Location`, `Message` string fields), and a package-level `sync.Once` that compiles the schema using `jsonschema.NewCompiler` and `jsonschema.UnmarshalJSON` + `c.AddResource` + `c.Compile`
- [x] 2.2 Implement `Validate(body []byte) (valid bool, errs []ValidationError, err error)` in `internal/schema/jsonresume.go`: unmarshal body with `jsonschema.UnmarshalJSON`, call `schema.Validate`, map `*jsonschema.ValidationError` `BasicOutput().Errors` to `[]ValidationError` with JSON pointer locations
- [x] 2.3 Handle empty/nil body in `Validate` by treating it as an empty JSON object (`{}`) before validation
- [x] 2.4 Write unit tests in `internal/schema/jsonresume_test.go` covering: valid document returns `(true, nil, nil)`, schema-invalid document returns `(false, non-empty errors, nil)`, malformed JSON returns `(false, nil, non-nil err)`, empty body returns `(true, nil, nil)`

## 3. Validate HTTP Handler

- [x] 3.1 Create `internal/handler/validate.go` with a `validateHandler` struct (no fields) and a `validate` method on `*http.ResponseWriter, *http.Request`
- [x] 3.2 In `validate`: read raw request body bytes; on JSON parse failure return HTTP 400 with `{"valid": false, "errors": [{"location": "", "message": "invalid JSON"}]}`; on schema failure return HTTP 422 with `{"valid": false, "errors": [...]}` mapped from `schema.ValidationError`; on success return HTTP 200 with `{"valid": true}`
- [x] 3.3 Register `POST /resume/validate` in `internal/handler/router.go` using `validateHandler`
- [x] 3.4 Write handler tests in `internal/handler/handler_test.go` (or a new `validate_test.go`) covering: valid JSON Resume → 200, schema-invalid JSON → 422 with errors array, malformed JSON → 400 with error message, empty body → 200

## 4. Editor HTTP Handler

- [x] 4.1 Create `internal/handler/editor.go` with an `editorHandler` struct and a `serve` method that reads `editor.html` from `web.StaticFS` and writes it with `Content-Type: text/html` and HTTP 200
- [x] 4.2 Register `GET /editor` in `internal/handler/router.go` using `editorHandler`
- [x] 4.3 Write a handler test asserting `GET /editor` returns HTTP 200 and `Content-Type: text/html`

## 5. OpenAPI Manifest Update

- [x] 5.1 Add `POST /resume/validate` to the `openAPIDocument` in `internal/handler/openapi.go` with request body schema (`JSONResume`), 200 response schema (`{"valid": true}`), 422 response schema (`{"valid": false, "errors": [...]}`), and 400 response schema
- [x] 5.2 Add a `ValidationResult` component schema to `openAPIDocument` with `valid` (boolean, required) and `errors` (array of objects with `location` and `message` string fields, optional)
- [x] 5.3 Update the existing OpenAPI manifest test to assert `/resume/validate` is present in the paths

## 6. Editor Static Page — Basics Section and Page Structure

- [x] 6.1 Create `web/static/editor.html` with page structure: title "JSON Resume Editor", input textarea (paste-in at top), section forms container, action buttons ("Generate JSON", "Validate"), validation result area, read-only output textarea
- [x] 6.2 Implement the `basics` section form with individual text inputs for `name`, `label`, `image`, `email`, `phone`, `url`, `summary`; a `location` sub-form for `address`, `postalCode`, `city`, `countryCode`, `region`; and a `profiles` list with add/delete card controls (fields: `network`, `username`, `url`)
- [x] 6.3 Implement the input textarea `change` handler: parse JSON, on success populate all form fields; on parse error display inline error and leave fields unchanged; on empty input reset all fields

## 7. Editor Static Page — Array Sections

- [x] 7.1 Implement the `work` section: expandable cards with fields `name`, `location`, `description`, `position`, `url`, `startDate`, `endDate`, `summary`; plus a `highlights` string-array sub-list with add/delete per item
- [x] 7.2 Implement the `volunteer` section: cards with `organization`, `position`, `url`, `startDate`, `endDate`, `summary`; plus `highlights` string-array sub-list
- [x] 7.3 Implement the `education` section: cards with `institution`, `url`, `area`, `studyType`, `startDate`, `endDate`, `score`; plus `courses` string-array sub-list
- [x] 7.4 Implement the `awards` section: cards with `title`, `date`, `awarder`, `summary`
- [x] 7.5 Implement the `certificates` section: cards with `name`, `date`, `url`, `issuer`
- [x] 7.6 Implement the `publications` section: cards with `name`, `publisher`, `releaseDate`, `url`, `summary`
- [x] 7.7 Implement the `skills` section: cards with `name`, `level`; plus `keywords` string-array sub-list
- [x] 7.8 Implement the `languages` section: cards with `language`, `fluency`
- [x] 7.9 Implement the `interests` section: cards with `name`; plus `keywords` string-array sub-list
- [x] 7.10 Implement the `references` section: cards with `name`, `reference`
- [x] 7.11 Implement the `projects` section: cards with `name`, `description`, `url`, `startDate`, `endDate`, `entity`, `type`; plus `highlights`, `keywords`, `roles` string-array sub-lists

## 8. Editor Static Page — Meta Section, Generate, and Validate

- [x] 8.1 Implement the `meta` section as a raw JSON textarea (free-form object input)
- [x] 8.2 Implement `generateJSON()`: serialise all form state to a JSON Resume object (omitting `$schema`, omitting empty/null fields), write pretty-printed JSON to the read-only output textarea, and also update the input textarea with the same string
- [x] 8.3 Implement the "Validate" button handler: call `generateJSON()`, POST result to `/resume/validate`, display success indicator on 200, display each error's `location` and `message` on 422/400
- [x] 8.4 Ensure "Generate JSON" and "Validate" are independent — "Generate JSON" never waits on or triggers validation

## 9. index.html Link to Editor

- [x] 9.1 Add a note/link on `web/static/index.html` in the location where JSON Resume input will be expected, with text "Open JSON Resume Editor" pointing to `/editor` with `target="_blank" rel="noopener"`

## 10. Documentation

- [x] 10.1 Update `docs/web-ui.md` to document the editor page at `/editor`: how to use it, paste-in, generate, validate, and copy output
- [x] 10.2 Update `docs/master-resume.md` to document `POST /resume/validate`: request format, 200/400/422 responses, and error object shape
- [x] 10.3 Run `gofmt -s -w .` and verify all tests pass with `go test ./...`
