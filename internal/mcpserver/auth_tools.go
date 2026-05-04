package mcpserver

import (
	"context"

	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerAuthTools(s *server.MCPServer, app *ui.App) {
	s.AddTool(
		readOnlyTool("auth_check",
			"Check Application Default Credentials status. Returns authenticated bool, gcloud account email, and any error."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return jsonResult(app.CheckAuth()), nil
		})

	s.AddTool(
		destructiveTool("auth_login",
			"Run 'gcloud auth application-default login' interactively. Opens a browser. Long running."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return jsonResult(app.RunADCLogin()), nil
		})

	s.AddTool(
		destructiveTool("auth_revoke",
			"Revoke Application Default Credentials. Destructive: subsequent GCP calls will fail until auth_login is run again."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return jsonResult(app.RunADCRevoke()), nil
		})

	s.AddTool(
		readOnlyTool("auth_find_gcloud",
			"Locate the gcloud CLI on the local machine and report its version."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return jsonResult(app.FindGcloud()), nil
		})
}
