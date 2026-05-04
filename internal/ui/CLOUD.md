# `package ui`

Wails **bound** desktop shell: config, ADC, tunnels, favorites, Windows App bookmarks, FreeRDP/SSH launch, Linux SSH keys, keychain.

**Frontend binding:** `window.go.ui.App` (package name `ui`). Only **exported** `App` methods and package-level helpers are callable from JS.

## `App` construction

| Function | Output |
|----------|--------|
| `NewApp()` | `*App` — empty tunnels map, `appconfig.Empty()`, `initConfigPath()` |

## Lifecycle (Wails hooks from `main`)

| Method | Input | Output | Notes |
|--------|-------|--------|--------|
| `Startup(ctx context.Context)` | Wails context | — | `loadConfig`, `initCredentials` (ADC), stores `ctx` |
| `Shutdown(ctx context.Context)` | — | — | `StopAllTunnels`, `saveConfig` |

## Auth & inventory

| Method | Input | Output |
|--------|-------|--------|
| `CheckAuth()` | — | `AuthStatus` |
| `FindGcloud()` | — | `GcloudInfo` |
| `OpenGcloudInstallPage()` | — | `error` |
| `RunADCLogin()` | — | `AuthProgress` |
| `RunADCRevoke()` | — | `AuthProgress` |
| `RefreshAuth()` | — | `AuthStatus` |
| `ListProjects(filter string)` | Substring filter | `([]Project, error)` |
| `ListVMs(projectID, filter string)` | Project id, filter | `([]VM, error)` |

## Tunnels (IAP local listeners)

| Method | Input | Output |
|--------|-------|--------|
| `GetFreePort()` | — | `(int, error)` |
| `GetUsedPorts()` | — | `[]int` local ports in registry |
| `StartTunnel(projectID, vmName, zone string, localPort int)` | VM + port | `(*TunnelInfo, error)` |
| `StartTunnelForConnection(connectionID string)` | Favorite id | `(*TunnelInfo, error)` |
| `StartTunnelWithRemotePort(projectID, vmName, zone string, localPort, remotePort int)` | — | `(*TunnelInfo, error)` |
| `StartTunnelWithBookmark(projectID, vmName, zone string, localPort int)` | — | `(*TunnelInfo, error)` — also creates/updates bookmark |
| `StopTunnel(tunnelID string)` | — | `error` |
| `StopAllTunnels()` | — | `int` count stopped |
| `StopTunnelAndDeleteBookmark(tunnelID string)` | — | `error` |
| `GetTunnels()` | — | `[]TunnelInfo` |
| `GetActiveTunnels()` | — | `[]TunnelInfo` |
| `GetTunnel(tunnelID string)` | — | `(*TunnelInfo, error)` |
| `RemoveTunnel(tunnelID string)` | — | `error` |
| `ClearStoppedTunnels()` | — | `int` removed |

## Favorites / connections

| Method | Input | Output |
|--------|-------|--------|
| `GetLastConnection()` | — | `*appconfig.LastConnection` |
| `SaveLastConnection(projectID, projectName, instanceName, zone string, remotePort, preferredLocalPort int)` | — | `error` |
| `GetFavorites()` | — | `[]appconfig.Favorite` |
| `AddFavorite(...)` | displayName, project, VM, zone, ports, platform, username | `(*appconfig.Favorite, error)` |
| `RemoveFavorite(favoriteID string)` | — | `error` |
| `IsFavorite(projectID, instanceName, zone string)` | — | `bool` |
| `GetFavoriteByVM(projectID, instanceName, zone string)` | — | `*appconfig.Favorite` |
| `UpdateFavorite(favoriteID, displayName string, remotePort int)` | — | `error` |
| `SetConnectionUsername(connectionID, username string)` | — | `error` |
| `SetConnectionSSHIdentity(connectionID, identityPath string)` | — | `error` |
| `GetConnectionInfo(connectionID string)` | — | `*appconfig.Favorite` |
| `UpdateConnectionBookmarkStatus(connectionID string, hasBookmark, hasCreds bool)` | — | `error` |

## Windows App bookmarks

| Method | Input | Output |
|--------|-------|--------|
| `CheckWindowsApp()` | — | `WindowsAppStatus` |
| `GenerateBookmarkID(projectID, vmName, zone string)` | — | `string` |
| `CreateWindowsAppBookmark(projectID, vmName, zone string, localPort int)` | — | `BookmarkResult` |
| `DeleteWindowsAppBookmark(bookmarkID string)` | — | `BookmarkResult` |
| `UpdateBookmarkPort(bookmarkID string, projectID, vmName, zone string, localPort int)` | — | `BookmarkResult` |
| `OpenWindowsApp()` | — | `error` |

## Windows password (GCP guest agent)

| Method | Input | Output |
|--------|-------|--------|
| `GenerateWindowsPassword(req WindowsPasswordRequest)` | JSON fields | `WindowsPasswordResult` |

## Remote sessions (post-tunnel)

| Method | Input | Output |
|--------|-------|--------|
| `LaunchFreeRDP(connectionID string)` | — | `error` |
| `GetSSHCommand(connectionID string)` | — | `(string, error)` |
| `LaunchSSHInTerminal(connectionID string)` | — | `error` |
| `CheckFreeRDP()` | — | `FreeRDPStatus` |

## Linux SSH keys (metadata)

| Method | Input | Output |
|--------|-------|--------|
| `InstallSSHPublicKeyOnInstance(connectionID, linuxUsername, publicKey string)` | — | `SSHKeyOperationResult` (= `gcessh.OperationResult`) |
| `GenerateInstallSSHKeyPair(connectionID, linuxUsername string)` | — | `SSHKeyOperationResult` |

## Keychain (macOS)

| Method | Input | Output |
|--------|-------|--------|
| `GetPasswordFromKeychain(projectID, zone, instance, username string)` | — | `(string, error)` |
| `DeletePasswordFromKeychain(projectID, zone, instance, username string)` | — | `error` |

## Package-level helpers (not on `App`)

| Function | Input | Output |
|----------|-------|--------|
| `ScaleWH(screenW, screenH int, scale float64)` | Screen px, scale in `(0,1]` | `(Size, error)` — FreeRDP window sizing |

## DTOs (`wails_types.go` + aliases in `app.go`)

| Name | Role |
|------|------|
| `AuthStatus`, `AuthProgress` | ADC / identity |
| `WindowsAppStatus`, `FreeRDPStatus`, `BookmarkResult` | UI status |
| `WindowsPasswordRequest`, `WindowsPasswordResult` | Password flow |
| `Size` | `{W,H int}` — **no JSON tags** (used from Go session code) |
| `Tunnel`, `TunnelInfo` | Aliases → `internal/iaptunnel` |
| `Project`, `VM`, `GcloudInfo` | Aliases → `internal/gcp` |
| `SSHKeyOperationResult` | Alias → `internal/gcessh.OperationResult` |

## Interfaces

**No** `type X interface` in this package.

**External interfaces used:** `oauth2.TokenSource` (stored on `App` after `Startup`).

## Internal-only helpers (not Wails-exposed)

Examples: `initConfigPath`, `getFavoriteByID`, `saveToKeychain`, `isPortInUse`, `getRunningTunnelPort`, `createOrUpdateBookmarkWithCreds`, `stopTunnelInternal`, `saveConfigLocked`.

## Dependency packages

`internal/appconfig`, `internal/gcessh`, `internal/gcp`, `internal/iaptunnel`, `internal/mackeychain`, `internal/session`, `internal/winapp`, `golang.org/x/oauth2`, Wails runtime (via generated bindings).
