package ui

import (
	"context"
	"sync"

	"github.com/kvysotskyi/go-iap/internal/appconfig"
	"github.com/kvysotskyi/go-iap/internal/gcessh"
	"github.com/kvysotskyi/go-iap/internal/gcp"
	"github.com/kvysotskyi/go-iap/internal/iaptunnel"
	"golang.org/x/oauth2"
)

const (
	AppName         = "IAP Tunnel Manager"
	ConfigFileName  = "config.json"
	KeychainService = "IAP Tunnel Manager"
)

// App is the Wails-bound application shell; behavior is split across files in this package.
type App struct {
	ctx         context.Context
	tokenSource oauth2.TokenSource
	tunnels     map[string]*iaptunnel.Tunnel
	tunnelsMu   sync.RWMutex
	config      *appconfig.Config
	configMu    sync.RWMutex
	configPath  string
}

// Wails / JSON: type aliases keep stable bindings while implementations live in internal packages.
type (
	Tunnel                = iaptunnel.Tunnel
	TunnelInfo            = iaptunnel.TunnelInfo
	Project               = gcp.Project
	VM                    = gcp.VM
	GcloudInfo            = gcp.GcloudInfo
	SSHKeyOperationResult = gcessh.OperationResult
)
