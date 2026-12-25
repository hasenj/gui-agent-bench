package main

import (
	"flag"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	dataPath := flag.String("data", "", "path to local JSON save file (defaults to user config dir)")
	darkStart := flag.Bool("dark", false, "start in dark mode")
	flag.Parse()

	a := app.NewWithID("dev.splittrip.fyne")
	w := a.NewWindow("splittrip — Kyoto Weekend")
	w.Resize(fyne.NewSize(1180, 760))
	w.CenterOnScreen()

	store := NewStore(*dataPath)
	if _, err := NewSplitTripUI(a, w, store, *darkStart); err != nil {
		log.Printf("warning: failed loading saved trip (%v); using sample trip", err)
	}

	w.ShowAndRun()
}
