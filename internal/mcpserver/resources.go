package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerResources(s *server.MCPServer, app *ui.App) {
	favorites := mcp.NewResource(
		"iap://connections",
		"Saved IAP connections",
		mcp.WithResourceDescription("All saved IAP connections (favorites) as JSON. Useful as a quick directory of bookmarked VMs."),
		mcp.WithMIMEType("application/json"),
	)
	s.AddResource(favorites, func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		return jsonResource(req.Params.URI, app.GetFavorites()), nil
	})

	tunnels := mcp.NewResource(
		"iap://tunnels",
		"IAP tunnels",
		mcp.WithResourceDescription("All known IAP tunnels (active and stopped) as JSON, including ports, status, and last log lines."),
		mcp.WithMIMEType("application/json"),
	)
	s.AddResource(tunnels, func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		return jsonResource(req.Params.URI, app.GetTunnels()), nil
	})

	tunnelLogTpl := mcp.NewResourceTemplate(
		"iap://tunnels/{tunnelId}/logs",
		"Tunnel log buffer",
		mcp.WithTemplateDescription("Newline-joined log buffer for a single tunnel id. Use to debug failed connections."),
		mcp.WithTemplateMIMEType("text/plain"),
	)
	s.AddResourceTemplate(tunnelLogTpl, func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		id := strings.TrimSuffix(strings.TrimPrefix(req.Params.URI, "iap://tunnels/"), "/logs")
		t, err := app.GetTunnel(id)
		if err != nil {
			return nil, err
		}
		return []mcp.ResourceContents{
			mcp.TextResourceContents{
				URI:      req.Params.URI,
				MIMEType: "text/plain",
				Text:     strings.Join(t.Logs, "\n"),
			},
		}, nil
	})
}

func jsonResource(uri string, v any) []mcp.ResourceContents {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		b = []byte(fmt.Sprintf("error: %v", err))
	}
	return []mcp.ResourceContents{
		mcp.TextResourceContents{
			URI:      uri,
			MIMEType: "application/json",
			Text:     string(b),
		},
	}
}
