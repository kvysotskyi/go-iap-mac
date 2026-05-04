package mcpserver

import (
	"context"

	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerInventoryTools(s *server.MCPServer, app *ui.App) {
	s.AddTool(
		readOnlyTool("projects_list",
			"List active GCP projects visible to the current ADC identity. Optional substring filter on id or name.",
			mcp.WithString("filter", mcp.Description("Substring to filter projects by id or name (case-insensitive). Optional.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projects, err := app.ListProjects(req.GetString("filter", ""))
			if err != nil {
				return errResult("list projects: %v", err), nil
			}
			return jsonResult(projects), nil
		})

	s.AddTool(
		readOnlyTool("vms_list",
			"List Compute Engine VMs in a project. Returns name, zone, status, privateIp, machineType, isWindows for each VM.",
			mcp.WithString("projectId", mcp.Required(), mcp.Description("GCP project id (not name)")),
			mcp.WithString("filter", mcp.Description("Substring to filter VMs by name. Optional.")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := req.RequireString("projectId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			vms, err := app.ListVMs(projectID, req.GetString("filter", ""))
			if err != nil {
				return errResult("list vms: %v", err), nil
			}
			return jsonResult(vms), nil
		})
}
