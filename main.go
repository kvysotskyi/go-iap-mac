package main

import (
	"embed"

	"github.com/kvysotskyi/go-iap/internal/ui"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	app := ui.NewApp()

	err := wails.Run(&options.App{
		Title:     "IAP Tunnel Manager",
		Width:     1200,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour:           &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		EnableDefaultContextMenu:   true,
		OnStartup:                  app.Startup,
		OnShutdown:       app.Shutdown,
		Bind: []interface{}{
			app,
		},
		Mac: &mac.Options{
			TitleBar: &mac.TitleBar{
				TitlebarAppearsTransparent: false,
				HideTitle:                  false,
				HideTitleBar:               false,
				FullSizeContent:            true,
				UseToolbar:                 false,
				HideToolbarSeparator:       true,
			},
			About: &mac.AboutInfo{
				Title:   "IAP Tunnel Manager",
				Message: "A macOS app for managing GCP IAP RDP tunnels",
			},
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
