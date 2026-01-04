## ETW Domain Controller Agent (Go)

This repository contains a Go implementation of a lightweight ETW agent intended to run on Windows domain controllers. The current prototype focuses on:

1. Loading startup subscriptions from a JSON configuration file.
2. Subscribing to the requested ETW providers via `github.com/bi-zone/etw`.
3. Logging every matching event to STDOUT while stubbing the rest of the architecture (config watcher, dispatcher, etc.) for future work.

> **Platform note**: ETW capture requires Windows. Build/test on Linux/macOS works via the stub manager, but running the real pipeline must be done on Windows with a MinGW toolchain available for CGO.

### Project layout

```
cmd/agent              # Entry point (flags, lifecycle wiring)
config/agent-config.json  # Sample startup config
internal/config        # JSON loading + validation
internal/agent         # Lifecycle orchestration + component stubs
internal/etw           # Platform-specific ETW manager implementation
internal/logging       # Thin wrapper on slog
```

### Configuration

`config/agent-config.json` lists the agent identity and ETW subscriptions. Each subscription must specify a provider (friendly name or GUID), channel, the event IDs of interest, and optional query metadata. Example:

```json
{
  "agent": {
    "name": "domain-controller-etw",
    "log_level": "info"
  },
  "subscriptions": [
    {
      "name": "security-logons",
      "channel": "Security",
      "provider": "Microsoft-Windows-Security-Auditing",
      "provider_guid": "{54849625-5478-4994-a5ba-3e3b0328c30d}",
      "event_ids": [4624, 4625]
    }
  ]
}
```

### Building

```bash
go build ./...
```

For Windows + CGO (required for ETW), ensure MinGW is installed and environment variables are exported, e.g.:

```powershell
$env:CGO_ENABLED = "1"
$env:CC = "x86_64-w64-mingw32-gcc"
go build ./cmd/agent
```

### Running

From the repository root on Windows:

```powershell
go run ./cmd/agent --config config/agent-config.json
```

The agent will print each matched event to the console with metadata and parsed properties. Use the JSON config to add or remove subscriptions.

### Next steps

* Implement the placeholder lifecycle components (config watcher, session supervisor, dispatcher, etc.).
* Add pluggable output sinks (file, syslog, HTTPS).
* Introduce automated tests once additional logic beyond wiring and logging exists.
