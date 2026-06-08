# Server Configuration

Job Assassin reads an optional HCL configuration file to control which address and port it listens on.

## Configuration File Location

Job Assassin looks for its configuration at:

```
$XDG_CONFIG_HOME/job-assassin/server.hcl
```

If `$XDG_CONFIG_HOME` is not set, the default path is:

```
~/.config/job-assassin/server.hcl
```

The file is optional. If absent, built-in defaults are used.

## Options

```hcl
listen {
  address = "127.0.0.1"
  port    = 8983
}
```

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `address` | string | `127.0.0.1` | IP address to listen on. Must be a valid IP (not a hostname). |
| `port` | int | `8983` | TCP port to listen on. Must be in the range 1–65535. |

Both fields inside the `listen` block are optional individually.

## Override via Flag

The `-data-dir` flag overrides where application data is stored, but the config directory (and therefore `server.hcl`) is always resolved from `$XDG_CONFIG_HOME`. There is no flag to override the config file path directly.

## Example: Listen on all interfaces

```hcl
listen {
  address = "0.0.0.0"
  port    = 9000
}
```

> **Warning:** Binding to `0.0.0.0` exposes the server on all network interfaces. Only do this on a trusted network, and ensure your TLS certificate covers the relevant hostnames or IPs.
