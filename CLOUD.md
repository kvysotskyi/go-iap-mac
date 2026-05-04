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

**Entry:** `main.go` (`package main`) — embeds `frontend/`, `wails.Run`, `Bind: ui.NewApp()`. Frontend calls `window.go.ui.App.<Method>(...)`.
