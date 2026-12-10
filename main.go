package main

import (
	"context"
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"chatmail/internal/api"
	"chatmail/internal/core"
	"chatmail/internal/store"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dir, err := store.AppDataDir()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(dir)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	c := core.New(st)

	err = wails.Run(&options.App{
		Title:     "chatMail",
		Width:     1360,
		Height:    860,
		MinWidth:  980,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: c.AssetHandler(),
		},
		BackgroundColour: &options.RGBA{R: 247, G: 251, B: 248, A: 1},
		DragAndDrop:      &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true},
		OnStartup: func(ctx context.Context) {
			c.Start(ctx, func(event string, data any) { runtime.EventsEmit(ctx, event, data) })
		},
		Bind: api.Services(c),
		Mac: &mac.Options{
			TitleBar: mac.TitleBarHiddenInset(),
			About:    &mac.AboutInfo{Title: "chatMail", Message: "A calm, conversation-first email client."},
		},
	})
	if err != nil {
		log.Println("Error:", err.Error())
	}
}
