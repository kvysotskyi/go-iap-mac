# `package mcpserver`

Wraps `*ui.App` as a **Model Context Protocol** server (`github.com/mark3labs/mcp-go`). Consumed by `cmd/iap-mcp` (stdio binary) so Claude Desktop / Claude Code / Cursor can drive the IAP Tunnel Manager backend.

## Public API

| Function | Input | Output |
|----------|-------|--------|
| `New(app *ui.App, version string)` | Headless `App` (caller did `app.Startup`) | `*server.MCPServer` |

`ServerName` constant: `"iap-tunnel-manager"`.

## File layout (one register per file, one tool per `s.AddTool` call)

| File | Topic |
|------|-------|
| `server.go` | `New` + register dispatch |
| `tool_kinds.go` | `readOnlyTool`, `mutatingTool`, `destructiveTool` helpers (annotation presets) |
| `result.go` | `jsonResult(v)`, `errResult(format, args...)` |
| `auth_tools.go` | `auth_check`, `auth_login`, `auth_revoke`, `auth_find_gcloud` |
| `inventory_tools.go` | `projects_list`, `vms_list` |
| `connection_tools.go` | `connections_list/get/add/remove/set_username` |
| `tunnel_tools.go` | `tunnels_list/active/get/start/start_for_connection/stop/stop_all/free_port` |
| `ssh_tools.go` | `ssh_command`, `ssh_install_key`, `ssh_generate_keypair` |
| `windows_tools.go` | `windows_reset_password`, `windows_app_check`, `freerdp_check`, `keychain_get/delete` |
| `session_tools.go` | `freerdp_launch`, `ssh_launch_terminal`, `bookmark_create/delete`, `windows_app_open` |
| `resources.go` | `iap://connections`, `iap://tunnels`, `iap://tunnels/{tunnelId}/logs` |

## Tool annotation conventions

- **`readOnlyTool`** — `readOnlyHint=true`, `destructiveHint=false`, `idempotentHint=true`, `openWorldHint=true`. Use for `*_check`, `*_get`, `*_list`, command-builders, keychain reads.
- **`mutatingTool`** — `readOnlyHint=false`, `destructiveHint=false`, `idempotentHint=true`. Use for create/update with stable identity (`connections_add`, `tunnels_start_*`, `bookmark_create`, `connections_set_username`).
- **`destructiveTool`** — `destructiveHint=true`, `idempotentHint=false`. Use for rotates/deletes/launches that have visible side effects (`windows_reset_password`, `connections_remove`, `tunnels_stop*`, `keychain_delete`, `freerdp_launch`, `ssh_install_key`, `auth_revoke`).

Claude clients (and skills) check these to decide when to ask the user for confirmation.

## Result conventions

- **Tool results** are JSON-serialised via `jsonResult(v)` so Claude can re-parse structured output.
- **Errors** that the model should be able to recover from go through `errResult(...)` (returns a tool-level error, not a transport error). Genuine protocol errors return `(nil, err)` from the handler.

## Interfaces

**None** declared in this package. External interfaces in use:

- `mcp.ToolHandlerFunc` — `func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)`
- `mcp.ResourceHandlerFunc` — `func(context.Context, mcp.ReadResourceRequest) ([]mcp.ResourceContents, error)`

## Dependencies

`github.com/mark3labs/mcp-go/{mcp,server}`, `internal/ui`. No GCP / Wails imports here — those are reached through `*ui.App`.

## Adding a tool (recipe)

1. Pick a file matching its topic (or add a new one + register from `server.go`).
2. Build the tool with `readOnlyTool` / `mutatingTool` / `destructiveTool` plus parameter `mcp.WithString(...)` / `WithNumber(...)` / `WithBoolean(...)` etc.
3. Handler: validate with `req.RequireString(...)`, optional with `req.GetString(...)` / `GetFloat(...)` / `GetBool(...)`, return `jsonResult(...)` or `errResult(...)`.
4. Update [`README.md`](../../README.md) "Use with Claude" if the surface area meaningfully changes.
5. If the tool corresponds to a user-facing workflow, add or update a [`skills/*/SKILL.md`](../../skills) so Claude knows when to call it.
