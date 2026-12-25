package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	a := app.NewWithID("dev.regexlab.fyne")
	w := a.NewWindow("regexlab — Live Regex & Replacement Scratchpad")
	w.Resize(fyne.NewSize(1340, 840))
	NewAppUI(a, w)
	w.ShowAndRun()
}
