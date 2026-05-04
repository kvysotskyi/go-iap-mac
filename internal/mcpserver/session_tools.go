package mcpserver

import (
	"context"

	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerSessionTools(s *server.MCPServer, app *ui.App) {
	s.AddTool(
		destructiveTool("freerdp_launch",
			"Spawn sdl-freerdp against the running tunnel for the given Windows connection. Pulls password from Keychain when available. Opens a real RDP session.",
			mcp.WithString("connectionId", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("connectionId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			if err := app.LaunchFreeRDP(id); err != nil {
				return errResult("launch FreeRDP: %v", err), nil
			}
			return jsonResult(map[string]any{"launched": id}), nil
		})

	s.AddTool(
		destructiveTool("ssh_launch_terminal",
			"Open Terminal.app via AppleScript and run the SSH command for a Linux connection. Spawns a UI window.",
			mcp.WithString("connectionId", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("connectionId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			if err := app.LaunchSSHInTerminal(id); err != nil {
				return errResult("launch ssh: %v", err), nil
			}
			return jsonResult(map[string]any{"launched": id}), nil
		})

	s.AddTool(
		mutatingTool("bookmark_create",
			"Write/update a 'Windows App' bookmark for a VM pointing at the given local port.",
			mcp.WithString("projectId", mcp.Required()),
			mcp.WithString("instanceName", mcp.Required()),
			mcp.WithString("zone", mcp.Required()),
			mcp.WithNumber("localPort", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
			port, err := req.RequireFloat("localPort")
			if err != nil {
				return errResult(err.Error()), nil
			}
			return jsonResult(app.CreateWindowsAppBookmark(project, instance, zone, int(port))), nil
		})

	s.AddTool(
		destructiveTool("bookmark_delete",
			"Delete a 'Windows App' bookmark by id.",
			mcp.WithString("bookmarkId", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("bookmarkId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			return jsonResult(app.DeleteWindowsAppBookmark(id)), nil
		})

	s.AddTool(
		destructiveTool("windows_app_open",
			"Launch the macOS 'Windows App' UI."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if err := app.OpenWindowsApp(); err != nil {
				return errResult(err.Error()), nil
			}
			return jsonResult(map[string]any{"opened": true}), nil
		})
}
