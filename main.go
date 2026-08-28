package main

import (
	"embed"

	appinfra "logbook/internal/app"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	appLogger, wailsLogger, logFile, logErr := appinfra.NewLogger()
	if logFile != nil {
		defer logFile.Close()
	}
	if logErr != nil {
		appLogger.Warn("file logging unavailable; using stderr")
	}

	// Create an instance of the app structure
	app := newApp(appLogger)

	// Create application with options
	err := wails.Run(&options.App{
		Title:      "logbook",
		Width:      1024,
		Height:     768,
		Logger:     wailsLogger,
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		AssetServer: &assetserver.Options{
			Assets:     assets,
			Middleware: appinfra.AssetCSPMiddleware,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
