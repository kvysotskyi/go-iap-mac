package mcpserver

import (
	"context"

	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerConnectionTools(s *server.MCPServer, app *ui.App) {
	s.AddTool(
		readOnlyTool("connections_list",
			"List saved connections (favorites) — VMs the user has bookmarked for IAP tunneling. Returns id, displayName, project, instance, zone, ports, platform (linux|windows), username, ssh identity, bookmark flags."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return jsonResult(app.GetFavorites()), nil
		})

	s.AddTool(
		readOnlyTool("connections_get",
			"Fetch one saved connection by id.",
			mcp.WithString("connectionId", mcp.Required(), mcp.Description("Connection id from connections_list (also called favorite/bookmark id).")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("connectionId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			fav := app.GetConnectionInfo(id)
			if fav == nil {
				return errResult("connection not found: %s", id), nil
			}
			return jsonResult(fav), nil
		})

	s.AddTool(
		mutatingTool("connections_add",
			"Save a new IAP connection. Allocates a free local port automatically. Persists to ~/Library/Application Support/IAP Tunnel Manager/config.json.",
			mcp.WithString("displayName", mcp.Required(), mcp.Description("Friendly label shown in the UI.")),
			mcp.WithString("projectId", mcp.Required()),
			mcp.WithString("projectName", mcp.Description("Human-readable project name (defaults to projectId if empty).")),
			mcp.WithString("instanceName", mcp.Required()),
			mcp.WithString("zone", mcp.Required()),
			mcp.WithString("platform", mcp.Required(), mcp.Description("'linux' or 'windows'."), mcp.Enum("linux", "windows")),
			mcp.WithNumber("remotePort", mcp.Description("Remote VM port. Defaults: 22 for linux, 3389 for windows.")),
			mcp.WithNumber("preferredLocalPort", mcp.Description("Preferred local port. 0 means auto-allocate.")),
			mcp.WithString("username", mcp.Description("Linux SSH username or Windows account; optional.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			display, err := req.RequireString("displayName")
			if err != nil {
				return errResult(err.Error()), nil
			}
			project, err := req.RequireString("projectId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			instance, err := req.RequireString("instanceName")
			if err != nil {
				return errResult(err.Error()), nil
			}
			zone, err := req.RequireString("zone")
			if err != nil {
				return errResult(err.Error()), nil
			}
			platform, err := req.RequireString("platform")
			if err != nil {
				return errResult(err.Error()), nil
			}
			projectName := req.GetString("projectName", project)
			username := req.GetString("username", "")
			remotePort := int(req.GetFloat("remotePort", 0))
			if remotePort == 0 {
				if platform == "linux" {
					remotePort = 22
				} else {
					remotePort = 3389
				}
			}
			preferredLocal := int(req.GetFloat("preferredLocalPort", 0))

			fav, err := app.AddFavorite(display, project, projectName, instance, zone, remotePort, preferredLocal, platform, username)
			if err != nil {
				return errResult("add connection: %v", err), nil
			}
			return jsonResult(fav), nil
		})

	s.AddTool(
		destructiveTool("connections_remove",
			"Delete a saved connection. Cannot be undone.",
			mcp.WithString("connectionId", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("connectionId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			if err := app.RemoveFavorite(id); err != nil {
				return errResult("remove: %v", err), nil
			}
			return jsonResult(map[string]any{"removed": id}), nil
		})

	s.AddTool(
		mutatingTool("connections_set_username",
			"Set the SSH/Windows username on a saved connection.",
			mcp.WithString("connectionId", mcp.Required()),
			mcp.WithString("username", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("connectionId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			user, err := req.RequireString("username")
			if err != nil {
				return errResult(err.Error()), nil
			}
			if err := app.SetConnectionUsername(id, user); err != nil {
				return errResult("set username: %v", err), nil
			}
			return jsonResult(map[string]any{"updated": id, "username": user}), nil
		})
}
