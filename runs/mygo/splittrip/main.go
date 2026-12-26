package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	app := NewAppState(DefaultDataPath(), false)

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "SplitTrip — Kyoto Weekend",
			Width:     1180,
			Height:    780,
			MinWidth:  940,
			MinHeight: 620,
			Content:   ui.View(app.BuildView),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
