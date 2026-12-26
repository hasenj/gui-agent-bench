package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	app := application.New(application.Options{
		Name:        "regexlab",
		Description: "Live Regex & Replacement Scratchpad",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	lab := NewRegexLabApp(app)

	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title:     "regexlab — Live Regex & Replacement Scratchpad",
		Width:     1280,
		Height:    820,
		MinWidth:  960,
		MinHeight: 640,
		Content: window.Content(
			lab.Build,
			window.Skin(skins.Borealis),
			window.WithView(lab.AttachView),
		),
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
