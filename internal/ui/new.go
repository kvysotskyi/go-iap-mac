package ui

import "github.com/kvysotskyi/go-iap/internal/appconfig"

// NewApp creates a new App application struct
func NewApp() *App {
	app := &App{
		tunnels: make(map[string]*Tunnel),
		config:  appconfig.Empty(),
	}
	app.initConfigPath()
	return app
}
