package main

import (
	"embed"

	"mimi-claw/backend"
	"mimi-claw/backend/theme"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	themesDir := theme.GetThemesDir()
	app := backend.NewApp(themesDir)

	err := wails.Run(&options.App{
		Title:     "mimi-claw",
		Width:     300,
		Height:    400,
		MinWidth:  150,
		MinHeight: 200,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: theme.NewAssetHandler(themesDir),
		},
		BackgroundColour: &options.RGBA{R: 0, G: 0, B: 0, A: 0},
		OnStartup:        app.Startup,
		Frameless:        true,
		AlwaysOnTop:      true,
		Mac: &mac.Options{
			WindowIsTranslucent:  false,
			WebviewIsTransparent: true,
		},
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
