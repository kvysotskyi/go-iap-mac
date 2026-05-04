package mcpserver

import (
	"context"

	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerWindowsTools(s *server.MCPServer, app *ui.App) {
	s.AddTool(
		destructiveTool("windows_reset_password",
			"Generate (rotate) a Windows local account password via the GCE guest agent. Optionally save it to macOS Keychain and write it into the Windows App bookmark. The previous password is immediately invalidated on the VM.",
			mcp.WithString("connectionId", mcp.Required()),
			mcp.WithString("username", mcp.Description("Windows account name. Defaults to 'Administrator'.")),
			mcp.WithBoolean("saveToKeychain", mcp.Description("Persist the new password to macOS Keychain.")),
			mcp.WithBoolean("updateBookmark", mcp.Description("Write the new credentials into the Windows App bookmark for one-click RDP.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("connectionId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			return jsonResult(app.GenerateWindowsPassword(ui.WindowsPasswordRequest{
				ConnectionID:   id,
				Username:       req.GetString("username", ""),
				SaveToKeychain: req.GetBool("saveToKeychain", false),
				UpdateBookmark: req.GetBool("updateBookmark", false),
			})), nil
		})

	s.AddTool(
		readOnlyTool("windows_app_check",
			"Check if the macOS 'Windows App' (Microsoft RDP client) is installed."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return jsonResult(app.CheckWindowsApp()), nil
		})

	s.AddTool(
		readOnlyTool("freerdp_check",
			"Check if sdl-freerdp (FreeRDP CLI) is available on PATH."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return jsonResult(app.CheckFreeRDP()), nil
		})

	s.AddTool(
		readOnlyTool("keychain_get",
			"Read a saved Windows password for a connection from macOS Keychain.",
			mcp.WithString("projectId", mcp.Required()),
			mcp.WithString("zone", mcp.Required()),
			mcp.WithString("instanceName", mcp.Required()),
			mcp.WithString("username", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			project, err := req.RequireString("projectId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			zone, err := req.RequireString("zone")
			if err != nil {
				return errResult(err.Error()), nil
			}
			instance, err := req.RequireString("instanceName")
			if err != nil {
				return errResult(err.Error()), nil
			}
			user, err := req.RequireString("username")
			if err != nil {
				return errResult(err.Error()), nil
			}
			pw, err := app.GetPasswordFromKeychain(project, zone, instance, user)
			if err != nil {
				return errResult("keychain: %v", err), nil
			}
			return jsonResult(map[string]any{"password": pw}), nil
		})

	s.AddTool(
		destructiveTool("keychain_delete",
			"Delete a saved Windows password from macOS Keychain.",
			mcp.WithString("projectId", mcp.Required()),
			mcp.WithString("zone", mcp.Required()),
			mcp.WithString("instanceName", mcp.Required()),
			mcp.WithString("username", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			project, err := req.RequireString("projectId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			zone, err := req.RequireString("zone")
			if err != nil {
				return errResult(err.Error()), nil
			}
			instance, err := req.RequireString("instanceName")
			if err != nil {
				return errResult(err.Error()), nil
			}
			user, err := req.RequireString("username")
			if err != nil {
				return errResult(err.Error()), nil
			}
			if err := app.DeletePasswordFromKeychain(project, zone, instance, user); err != nil {
				return errResult("keychain: %v", err), nil
			}
			return jsonResult(map[string]any{"deleted": true}), nil
		})
}
