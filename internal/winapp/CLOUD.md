# `package winapp`

macOS **Windows App** (Store RDP client): install detection, **numeric bookmark IDs**, and `Windows App.app` CLI bookmark create/delete (with optional credentials).

## Constants

| Name | Value |
|------|--------|
| `AppBundlePath` | `/Applications/Windows App.app` |
| `CLIPath` | `.../Contents/MacOS/Windows App` |
| `BookmarkGroup` | `IAP Tunnels` |

## Types

| Name | Fields |
|------|--------|
| `InstallStatus` | `Installed bool`, `Path string`, `Error string` |

## Functions

| Function | Input | Output |
|----------|-------|--------|
| `CheckInstallation()` | — | `InstallStatus` |
| `Open()` | — | `error` — `open -a "Windows App"` |
| `StableBookmarkID(projectID, vmName, zone string)` | VM identity | 7-digit numeric string (deterministic hash) |
| `WriteBookmark(bookmarkID, hostname, friendlyName string)` | — | `(combinedOutput string, err error)` |
| `WriteBookmarkWithCredentials(bookmarkID, hostname, friendlyName, username, password string)` | — | `(combinedOutput string, err error)` |
| `DeleteBookmark(bookmarkID string)` | — | `(combinedOutput string, err error)` |

## Interfaces

**None.**

## Dependencies

`os`, `os/exec`, `crypto/sha256`, `encoding/hex`, `fmt`.
