package main

import (
	"embed"

	kathaapp "github.com/acltabontabon/katha/internal/app"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed VERSION
var appVersionEmbedded []byte

func main() {
	// Create an instance of the app structure
	app := kathaapp.NewApp(string(appVersionEmbedded))

	// Create application with options
	err := wails.Run(&options.App{
		Title:     "Katha",
		Width:     1280,
		Height:    920,
		MinWidth:  1100,
		MinHeight: 800,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.Startup,
		OnDomReady:       app.DomReady,
		OnShutdown:       app.Shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
