package mcpserver

import (
	"context"

	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerSSHTools(s *server.MCPServer, app *ui.App) {
	s.AddTool(
		readOnlyTool("ssh_command",
			"Build the ssh command line for a Linux connection (assumes its tunnel is already running). Returns the literal command string.",
			mcp.WithString("connectionId", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("connectionId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			cmd, err := app.GetSSHCommand(id)
			if err != nil {
				return errResult(err.Error()), nil
			}
			return jsonResult(map[string]any{"command": cmd}), nil
		})

	s.AddTool(
		destructiveTool("ssh_install_key",
			"Append a user-supplied SSH public key to the GCE instance's ssh-keys metadata so 'username' can log in. Linux connections only. Mutates instance metadata.",
			mcp.WithString("connectionId", mcp.Required()),
			mcp.WithString("linuxUsername", mcp.Required()),
			mcp.WithString("publicKey", mcp.Required(), mcp.Description("OpenSSH-style public key line (e.g., 'ssh-ed25519 AAAA... user@host').")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("connectionId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			user, err := req.RequireString("linuxUsername")
			if err != nil {
				return errResult(err.Error()), nil
			}
			pub, err := req.RequireString("publicKey")
			if err != nil {
				return errResult(err.Error()), nil
			}
			return jsonResult(app.InstallSSHPublicKeyOnInstance(id, user, pub)), nil
		})

	s.AddTool(
		destructiveTool("ssh_generate_keypair",
			"Generate a fresh Ed25519 keypair under the app config dir, install the public key on the instance, and remember the private key path on the connection. Mutates instance metadata and writes files.",
			mcp.WithString("connectionId", mcp.Required()),
			mcp.WithString("linuxUsername", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := req.RequireString("connectionId")
			if err != nil {
				return errResult(err.Error()), nil
			}
			user, err := req.RequireString("linuxUsername")
			if err != nil {
				return errResult(err.Error()), nil
			}
			return jsonResult(app.GenerateInstallSSHKeyPair(id, user)), nil
		})
}
