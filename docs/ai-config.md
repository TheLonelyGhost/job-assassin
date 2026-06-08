# AI Configuration

Job Assassin can connect to any OpenAI-compatible LLM backend (such as [Ollama](https://ollama.com/) or [LiteLLM](https://litellm.ai/)) by adding an `ai {}` block to `server.hcl`.

## Enabling AI

Add an `ai {}` block to `~/.config/job-assassin/server.hcl`:

```hcl
ai {
  base_url = "http://localhost:11434/v1"
  model    = "qwen2.5:14b"
}
```

The presence of the `ai {}` block enables AI features. Remove or comment out the block to disable them — no `enabled = false` field is needed.

## Fields

| Field | Required | Default | Description |
|-------|----------|---------|-------------|
| `base_url` | yes | — | Base URL of the OpenAI-compatible API (e.g., `http://localhost:11434/v1`) |
| `model` | yes | — | Default model for all agents; overridden per-agent by `hitman {}`, `ghostwriter {}`, or `handler {}` sub-blocks |
| `supports_tools` | no | `false` | Set to `true` if the model supports OpenAI tool-calling; enables LLM-driven web fetching |
| `timeout` | no | `"120s"` | Per-call timeout as a Go duration string (e.g., `"60s"`, `"2m"`) |

If `base_url` is not a valid URL, `model` is missing, or `timeout` is not a valid Go duration, the server exits with a descriptive error before binding.

## Per-Agent Model Overrides

Each AI agent (Hitman, Ghostwriter, Handler) can use a different model by adding an optional sub-block inside `ai {}`:

| Sub-block | Agent | Description |
|-----------|-------|-------------|
| `hitman {}` | Hitman | Override the model used for job description analysis |
| `ghostwriter {}` | Ghostwriter | Override the model used for resume tailoring |
| `handler {}` | Handler | Override the model used for resume scoring |

Each sub-block accepts a single optional `model` field. When absent or empty, the agent falls back to the top-level `ai.model`.

```hcl
ai {
  base_url = "http://localhost:11434/v1"
  model    = "qwen2.5:14b"

  hitman {
    model = "llama3.1:70b"
  }

  ghostwriter {
    model = "mistral:latest"
  }

  handler {
    model = "phi3:medium"
  }
}
```

## Example Configurations

### Ollama (local, recommended)

```hcl
ai {
  base_url = "http://localhost:11434/v1"
  model    = "qwen2.5:14b"
  timeout  = "120s"
}
```

Recommended model for MacBook Air M3 (16 GB): `qwen2.5:14b`  
Fallback for 8 GB: `qwen2.5:7b`

Install the model: `ollama pull qwen2.5:14b`

### LiteLLM proxy

```hcl
ai {
  base_url = "http://localhost:4000/v1"
  model    = "gpt-4o-mini"
}
```

### With tool-calling enabled

```hcl
ai {
  base_url       = "http://localhost:11434/v1"
  model          = "qwen2.5:14b"
  supports_tools = true
  timeout        = "90s"
}
```

When `supports_tools = true`, the Hitman agent passes a `webfetch` tool definition to the LLM and lets the model decide when to fetch the job description URL. When `false` (the default), the server fetches the URL itself and passes the Markdown content directly to the model.

## Checking AI Status

`GET /config` returns `{"ai_enabled": true}` when the `ai {}` block is present. The application editor uses this to decide whether to show the AI panel.
