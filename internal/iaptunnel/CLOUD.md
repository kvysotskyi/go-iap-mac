# `package iaptunnel`

**IAP TCP tunnel**: local listener on `127.0.0.1:<LocalPort>`, each accepted connection dials **IAP** to VM `nic0` and `io.Copy` both ways.

## Types

| Name | Role |
|------|------|
| `Tunnel` | Runtime state: IDs, ports, status, logs, `Listener`, `Cancel`, JSON fields for snapshots |
| `TunnelInfo` | JSON-safe snapshot (`StartedAt` as RFC3339 string) |

## Methods (`*Tunnel`)

| Method | Input | Output |
|--------|-------|--------|
| `AddLog(msg string)` | Log line | Appends timestamped line (bounded buffer) |
| `ToInfo()` | — | `*TunnelInfo` copy |

## Functions

| Function | Input | Output |
|----------|-------|--------|
| `RunListener(ctx, tunnel *Tunnel, tokenSource *oauth2.TokenSource)` | Cancel ctx, tunnel, **pointer** to token source | Blocks until `ctx` done; sets listener, spawns `HandleConnection` per accept |
| `HandleConnection(ctx, tunnel, localConn, tokenSource *oauth2.TokenSource)` | Active connection | Runs IAP dial + bidirectional copy until close |
| `PickEphemeralLocalPort(isSuitable func(port int) bool)` | Predicate (e.g. not used by registry) | `(port int, err error)` — binds `:0` up to 10 tries |

## Interfaces

**None** in-package. Uses **`oauth2.TokenSource`** via pointer passed to `iap.WithTokenSource` (see `github.com/cedws/iapc/iap`).

## Dependencies

`github.com/cedws/iapc/iap`, `golang.org/x/oauth2`, plus std `net`, `context`, `io`, `sync`.
