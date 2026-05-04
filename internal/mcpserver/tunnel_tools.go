package mcpserver

import (
	"context"

	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerTunnelTools(s *server.MCPServer, app *ui.App) {
	s.AddTool(
		readOnlyTool("tunnels_list",
			"List all known IAP tunnels (active + recently stopped) with id, vm, zone, ports, status, startedAt, and last log lines."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return jsonResult(app.GetTunnels()), nil
		})

	s.AddTool(
		readOnlyTool("tunnels_active",
			"List only running/starting tunnels."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return jsonResult(app.GetActiveTunnels()), nil
		})

	s.AddTool(
		readOnlyTool("tunnels_get",
			"Fetch a single tunnel by id, including its log buffer (useful for debugging connection failures).",
			mcp.WithString("tunnelId", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("tunnelId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			t, err := app.GetTunnel(id)
			if err != nil {
				return errResult(err.Error()), nil
			}
			return jsonResult(t), nil
		})

	s.AddTool(
		mutatingTool("tunnels_start_for_connection",
			"Start an IAP tunnel for a saved connection. Uses the connection's stored local/remote ports. Opens a local listener and a network connection to GCP.",
			mcp.WithString("connectionId", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("connectionId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			t, err := app.StartTunnelForConnection(id)
			if err != nil {
				return errResult("start tunnel: %v", err), nil
			}
			return jsonResult(t), nil
		})

	s.AddTool(
		mutatingTool("tunnels_start",
			"Start an ad-hoc IAP tunnel to any VM (no saved connection required).",
			mcp.WithString("projectId", mcp.Required()),
			mcp.WithString("instanceName", mcp.Required()),
			mcp.WithString("zone", mcp.Required()),
			mcp.WithNumber("localPort", mcp.Description("Local TCP port to bind. 0 = auto-allocate.")),
			mcp.WithNumber("remotePort", mcp.Description("Remote VM port. Defaults to 3389 (RDP) when omitted.")),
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
			local := int(req.GetFloat("localPort", 0))
			remote := int(req.GetFloat("remotePort", 3389))
			t, err := app.StartTunnelWithRemotePort(project, instance, zone, local, remote)
			if err != nil {
				return errResult("start tunnel: %v", err), nil
			}
			return jsonResult(t), nil
		})

	s.AddTool(
		destructiveTool("tunnels_stop",
			"Stop a running tunnel.",
			mcp.WithString("tunnelId", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("tunnelId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			if err := app.StopTunnel(id); err != nil {
				return errResult("stop tunnel: %v", err), nil
			}
			return jsonResult(map[string]any{"stopped": id}), nil
		})

	s.AddTool(
		destructiveTool("tunnels_stop_all",
			"Stop every running tunnel."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return jsonResult(map[string]any{"stoppedCount": app.StopAllTunnels()}), nil
		})

	s.AddTool(
		readOnlyTool("tunnels_free_port",
			"Suggest a free local TCP port for a new tunnel."),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			port, err := app.GetFreePort()
			if err != nil {
				return errResult("free port: %v", err), nil
			}
			return jsonResult(map[string]any{"port": port}), nil
		})
}
