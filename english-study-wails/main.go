package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

// Initial seed only. After first start, the editable copy lives in the external data directory.
//
//go:embed data/source/words.xlsx
var initialWords []byte

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:            "English Study",
		Width:            1320,
		Height:           860,
		MinWidth:         980,
		MinHeight:        680,
		AssetServer:      &assetserver.Options{Assets: assets, Handler: app.AudioHandler()},
		BackgroundColour: &options.RGBA{R: 246, G: 248, B: 252, A: 255},
		OnStartup:        app.Startup,
		OnShutdown:       app.Shutdown,
		Bind:             []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
