# `package session`

After an IAP **local TCP port** is listening, opens a **remote client** (FreeRDP or Terminal+SSH). No Wails / no `*ui.App`.

## Types

| Name | Fields (summary) |
|------|-------------------|
| `PostTunnelInput` | `ConnectionID`, `ProjectID`, `InstanceName`, `Zone`, `Username`, `SSHIdentityPath`, `LocalPort`, Windows: `RDPPassword`, `RDPUserSpec`, `FreeRDPW`, `FreeRDPH`, `OnFreeRDPLog func(string)` |
| `Toolkit` | Holds one `PostTunnelLauncher` (abstract factory product) |

## Interfaces

```go
type PostTunnelLauncher interface {
    Open(inp PostTunnelInput) error
}
```

Implementations (unexported structs): `linuxSSHLauncher`, `windowsFreeRDPLauncher`.

## Functions

| Function | Input | Output |
|----------|-------|--------|
| `NormalizePlatform(p string)` | `Favorite.Platform` style string | `"linux"` or `"windows"` |
| `NewToolkit(platform string)` | Platform string | `(Toolkit, error)` — unknown → error |
| `(Toolkit) PostTunnel()` | — | `PostTunnelLauncher` |
| `SSHConnectionUser(savedUsername string)` | Saved username or empty | Default user (`$USER` or `root`) |
| `SSHCommandLine(localPort int, sshIdentityPath, user string)` | Port, optional `-i` path, user | `(string, error)` |
| `AppleScriptEscapeDoubleQuoted(s string)` | Raw string | Escaped for AppleScript |
| `ResolveSDLFreeRDPPath()` | — | Path or `""` |
| `FreeRDPInstalled()` | — | `(path string, ok bool)` |
| `BuildFreeRDPArgs(...)` | Port, user, password, labels, WxH | `[]string` for `sdl-freerdp` |
| `StartFreeRDPDetached(path, args []string, onLog func(string))` | Binary, args, optional line logger | `error` |
| `FixRDPUserSpec(username string)` | Plain user | Adds `.\` prefix when no domain |

## External deps

Stdlib only (`os`, `os/exec`, `strings`, `fmt`, …). No third-party imports in this package.
