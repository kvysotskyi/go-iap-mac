// Package mcpserver exposes IAP Tunnel Manager functionality as a Model Context
// Protocol (MCP) server so Claude (or any MCP-aware client) can drive the same
// flows the Wails UI offers.
//
// The package reuses *ui.App as its backend, which keeps a single source of
// truth for config, tunnel state, ADC token, and helpers. ui.App has no Wails
// runtime dependency, so it works perfectly headless.
package mcpserver

import (
	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/mark3labs/mcp-go/server"
)

// ServerName is advertised in the MCP initialize handshake.
const ServerName = "iap-tunnel-manager"

// New builds an MCP server bound to the given *ui.App. The caller is
// responsible for invoking app.Startup before serving requests.
func New(app *ui.App, version string) *server.MCPServer {
	if version == "" {
		version = "dev"
	}

	s := server.NewMCPServer(
		ServerName,
		version,
		server.WithToolCapabilities(true),
		server.WithResourceCapabilities(true, true),
		server.WithRecovery(),
	)

	registerAuthTools(s, app)
	registerInventoryTools(s, app)
	registerConnectionTools(s, app)
	registerTunnelTools(s, app)
	registerSSHTools(s, app)
	registerWindowsTools(s, app)
	registerSessionTools(s, app)
	registerResources(s, app)

	return s
}
