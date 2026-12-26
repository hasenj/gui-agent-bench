package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	app := application.New(application.Options{
		Name:        "splittrip",
		Description: "Offline Group Expense Splitter",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	store := NewStore("")
	state := NewAppState(store, func(text string) bool {
		return app.Clipboard.SetText(text)
	})

	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title:     "splittrip — Kyoto Weekend",
		Width:     1280,
		Height:    860,
		MinWidth:  980,
		MinHeight: 700,
		Content: window.Content(
			func() fluidui.Element {
				return BuildRoot(state)
			},
			window.WithView(func(v *window.View) {
				state.AttachView(v)
			}),
		),
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
