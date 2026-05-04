# Cloud / agent map (read this first)

Use **per-package `CLOUD.md`** files instead of loading full sources when planning changes.

| Package | Path |
|--------|------|
| Persisted config | [internal/appconfig/CLOUD.md](internal/appconfig/CLOUD.md) |
| GCP + ADC + Windows password | [internal/gcp/CLOUD.md](internal/gcp/CLOUD.md) |
| GCE Linux SSH metadata / keys | [internal/gcessh/CLOUD.md](internal/gcessh/CLOUD.md) |
| IAP tunnel runtime | [internal/iaptunnel/CLOUD.md](internal/iaptunnel/CLOUD.md) |
| macOS Keychain CLI | [internal/mackeychain/CLOUD.md](internal/mackeychain/CLOUD.md) |
| Post-tunnel clients (FreeRDP / SSH) | [internal/session/CLOUD.md](internal/session/CLOUD.md) |
| Windows App bookmarks | [internal/winapp/CLOUD.md](internal/winapp/CLOUD.md) |
| Wails `App` + orchestration | [internal/ui/CLOUD.md](internal/ui/CLOUD.md) |
| MCP server (Claude integration) | [internal/mcpserver/CLOUD.md](internal/mcpserver/CLOUD.md) |

## Entry points

- **`main.go`** (`package main`) — Wails desktop app. `wails.Run` with `Bind: ui.NewApp()`. Frontend calls `window.go.ui.App.<Method>(...)`.
- **`cmd/iap-mcp/main.go`** (`package main`) — Standalone Model Context Protocol server over stdio. Reuses `*ui.App` headless; registers tools via `mcpserver.New`. Wired into Claude Desktop / Claude Code / Cursor (see `README.md`).

## Skills bundle

`skills/*/SKILL.md` — end-user Claude Skills that drive the MCP server. Each describes when to use which tools. See `skills/README.md` for install paths.
