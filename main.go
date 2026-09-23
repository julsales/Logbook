package main

import (
	"embed"
	"os"

	appinfra "logbook/internal/app"
	"logbook/internal/platform"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func main() {
	if platform.PackagingSmokeRequested() {
		if err := platform.RunPackagingSmoke(os.Stdout); err != nil {
			println("Error:", err.Error())
			os.Exit(1)
		}
		return
	}

	platform.PrepareLinuxSession()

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
		Linux: &linux.Options{
			Icon:             appIcon,
			ProgramName:      "logbook",
			WebviewGpuPolicy: linux.WebviewGpuPolicyNever,
			Messages: &linux.Messages{
				WebKit2GTKMinRequired: "Logbook needs WebKit2GTK 4.1 (libwebkit2gtk-4.1). Install it from your distribution, then reopen the app.",
			},
		},
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
