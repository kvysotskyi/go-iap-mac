# `package appconfig`

Persisted JSON config (`config.json`): root `Config`, `Favorite` rows, optional `LastConnection`.

## Types (data)

| Name | Role |
|------|------|
| `Config` | Root: `LastConnection`, `Favorites` (JSON: `lastConnection`, `favorites`) |
| `Favorite` | Saved connection (id, ports, platform `windows`\|`linux`, SSH paths, bookmark flags) |
| `LastConnection` | Last wizard selection fields |

## Functions

| Function | Input | Output | Notes |
|----------|-------|--------|--------|
| `DefaultPath(appName, fileName string)` | App display name, file basename | `(path string, err error)` | macOS `~/Library/Application Support/<appName>/<fileName>` |
| `Dir(configPath string)` | Full path to config file | Parent directory | Empty string if `configPath` empty |
| `Empty()` | — | `*Config` | In-memory defaults (`Favorites` non-nil slice) |
| `MigrateFavoritesPlatform(c *Config)` | Config pointer (mutates `Favorites`) | — | Fills `Platform` / default `RemotePort` for legacy rows |
| `Load(path string)` | Absolute config file path | `(*Config, error)` | Missing file → `Empty()`, nil error |
| `Write(path string, c *Config)` | Path, config | `error` | Creates parent dir; `0644` file |

## Interfaces

**None** (no `interface` types). Pure structs + file I/O.

## External deps

`encoding/json`, `os`, `path/filepath`.
