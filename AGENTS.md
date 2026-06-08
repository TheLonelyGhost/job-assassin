# AI Agent Instructions

## Naming

Continue "Job Assassin" naming (as a play on words for "Job Hunt") for subsequent
components, variables, and structs unless unambiguous and well-known industry term
exists.

## Versioning

Follow [semver rules](https://semver.org/spec/v2.0.0.html). A git tag matching `v*`
must exist matching each released version of the application.

## Development

Use [Taskfile](https://taskfile.dev/) as a task runner to compile, run tests, run
static analysis tools, and release new versions. Static analysis uses [`golangci-lint`](https://golangci-lint.run/),
`nilaway`, and `govulncheck`.

Change is incomplete unless **_ALL_** these conditions are satisfied:

1. Code compiles without errors
2. All tests succeed
3. Test coverage >= 80%
4. `gofmt -s -w .` has been run

## Documentation

End-user documentation lives in `README.md` (project root) and `docs/*.md` (one file per
capability, named to match the corresponding `openspec/specs/<capability>/` directory).

Any change that alters user-facing behavior **_MUST_** include updates to `README.md` or
the relevant `docs/*.md` file(s) in the same changeset.

## OpenAPI Specification

The OpenAPI manifest is defined in `internal/handler/openapi.go` as a Go data structure
and served at `/openapi.json`, `/openapi.yaml`, and `/openapi.yml`.

Any change that adds, removes, or modifies an HTTP endpoint **_MUST_** update the
manifest in the same changeset, including request body schemas, response schemas, and
error responses.

## Rules

- Structure as standard Go application
- **_ALWAYS_** confirm before removing functionality
- Annotate making an assumption, qualifying it with confidence level
- Ask clarifying questions
