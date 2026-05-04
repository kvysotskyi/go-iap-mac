// Command iap-mcp serves the IAP Tunnel Manager backend over the Model
// Context Protocol (MCP) on stdio. Add to your Claude Desktop config:
//
//	{
//	  "mcpServers": {
//	    "iap-tunnel-manager": {
//	      "command": "/usr/local/bin/iap-mcp"
//	    }
//	  }
//	}
//
// It reuses *ui.App so config, tunnels, ADC, keychain, and bookmark behaviour
// stay identical to what the desktop app exposes.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/kvysotskyi/go-iap/internal/mcpserver"
	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/mark3labs/mcp-go/server"
)

// version is the binary version. Override at build time with:
//
//	go build -ldflags "-X main.version=$(git describe --tags --always)" ./cmd/iap-mcp
var version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-v", "--version", "version":
			fmt.Printf("iap-mcp %s\n", version)
			return
		case "-h", "--help", "help":
			printHelp()
			return
		}
	}

	// Log to stderr only — stdout is reserved for MCP framing.
	log.SetOutput(os.Stderr)

	app := ui.NewApp()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	app.Startup(ctx)
	defer app.Shutdown(ctx)

	srv := mcpserver.New(app, version)
	if err := server.ServeStdio(srv); err != nil {
		log.Fatalf("iap-mcp: %v", err)
	}
}

func printHelp() {
	fmt.Println(`iap-mcp — Model Context Protocol server for IAP Tunnel Manager.

Speaks MCP over stdio. Wire it into Claude Desktop / Claude Code / Cursor:

  {
    "mcpServers": {
      "iap-tunnel-manager": {
        "command": "/path/to/iap-mcp"
      }
    }
  }

Reuses ~/Library/Application Support/IAP Tunnel Manager/config.json so saved
connections are shared with the desktop app. Authentication uses Application
Default Credentials (run 'gcloud auth application-default login').`)
}
