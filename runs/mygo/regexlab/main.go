package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "regexlab — Live Regex & Replacement Scratchpad",
			Width:     1220,
			Height:    780,
			MinWidth:  860,
			MinHeight: 560,
			StateKey:  "regexlab-main",
			Content:   ui.View(regexLabView(newAppState())),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
