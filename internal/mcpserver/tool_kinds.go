package mcpserver

import "github.com/mark3labs/mcp-go/mcp"

// readOnlyTool builds a tool that does not mutate state and is safe to retry.
// Use for list/get/check/inspect tools.
func readOnlyTool(name, description string, extra ...mcp.ToolOption) mcp.Tool {
	opts := []mcp.ToolOption{
		mcp.WithDescription(description),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(true),
	}
	opts = append(opts, extra...)
	return mcp.NewTool(name, opts...)
}

// mutatingTool builds a tool that creates or updates state but is safe to retry
// (idempotent on repeated calls with the same input).
func mutatingTool(name, description string, extra ...mcp.ToolOption) mcp.Tool {
	opts := []mcp.ToolOption{
		mcp.WithDescription(description),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(true),
	}
	opts = append(opts, extra...)
	return mcp.NewTool(name, opts...)
}

// destructiveTool builds a tool that performs an irreversible or visible
// side-effecting action (rotates a password, deletes a connection, opens a
// session, mutates VM metadata).
func destructiveTool(name, description string, extra ...mcp.ToolOption) mcp.Tool {
	opts := []mcp.ToolOption{
		mcp.WithDescription(description),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(true),
	}
	opts = append(opts, extra...)
	return mcp.NewTool(name, opts...)
}
