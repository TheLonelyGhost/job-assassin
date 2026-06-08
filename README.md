# Job Assassin

A local HTTPS server for tracking job applications throughout the hiring process — from first spotting a listing to accepting an offer. Job Assassin stores all data on your machine and serves a web UI at `https://localhost:8983`.

> Why "Job _Assassin_"?

Because this is the next level up from "Job Hunting".

## Prerequisites

- Go 1.21 or later
- [Task](https://taskfile.dev/) (optional, for using the provided task runner)

## Installation

```sh
git clone https://github.com/thelonelyghost/job-assassin.git
cd job-assassin
task build
```

This produces a `bin/job-assassin` binary. Copy it anywhere on your `$PATH`.

Alternatively, install directly with Go:

```sh
go install github.com/thelonelyghost/job-assassin@latest
```

## Quick Start

```sh
job-assassin
```

On first run, Job Assassin generates self-signed TLS credentials and starts listening on `https://127.0.0.1:8983`. Open your browser to that address to use the web UI.

> **Note:** The generated certificate is self-signed. Your browser will show a security warning on first visit — this is expected for local-only use.

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-data-dir` | `$XDG_DATA_HOME/job-assassin` | Directory for storing application data |

## Configuration

Job Assassin looks for a configuration file at `$XDG_CONFIG_HOME/job-assassin/server.hcl` (default: `~/.config/job-assassin/server.hcl`).

Example `server.hcl`:

```hcl
listen {
  address = "127.0.0.1"
  port    = 8983
}
```

Both fields are optional; the defaults above apply if the file is absent.

## AI Features (Optional)

Job Assassin can connect to any OpenAI-compatible LLM backend (Ollama, LiteLLM, OpenAI) to power a three-stage resume pipeline:

- **Hitman** — fetches and parses the job description, extracting skills and qualifications
- **Ghostwriter** — tailors your master resume to the job description
- **Handler** — scores your resume against the job description (0–100)

Add an `ai {}` block to `server.hcl` to enable these features:

```hcl
ai {
  base_url = "http://localhost:11434/v1"
  model    = "qwen2.5:14b"
}
```

See [AI Configuration](docs/ai-config.md) and [AI Agents](docs/ai-agents.md) for details.

## Documentation

- [AI Agents](docs/ai-agents.md) — Hitman, Ghostwriter, and Handler pipeline
- [AI Configuration](docs/ai-config.md) — configuring the LLM backend
- [Application Lifecycle](docs/application-lifecycle.md) — phases an application moves through
- [Application Tracking](docs/application-tracking.md) — creating and managing applications via the API
- [Master Resume](docs/master-resume.md) — storing and retrieving your base resume
- [OpenAPI Manifest](docs/openapi-manifest.md) — machine-readable API description at `/openapi.json`, `/openapi.yaml`, `/openapi.yml`
- [Resume Editor](docs/resume-editor.md) — using the generic and application-scoped editors
- [Server Configuration](docs/server-config.md) — configuring the listen address and port
- [TLS Credential Bootstrap](docs/tls-credential-bootstrap.md) — how TLS certificates are generated
- [Web UI](docs/web-ui.md) — using the browser interface
