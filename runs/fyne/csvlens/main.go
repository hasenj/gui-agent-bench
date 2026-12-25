package main

import (
	"fmt"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/dialog"
)

func main() {
	a := app.NewWithID("dev.guiagentbench.csvlens")
	win := a.NewWindow("csvlens — Fast CSV Inspector")
	win.Resize(fyne.NewSize(1280, 800))

	ui := NewCSVLensApp(a, win)

	if csvPath := ResolveDefaultCSVPath(os.Args); csvPath != "" {
		if err := ui.LoadFile(csvPath); err != nil {
			fmt.Fprintf(os.Stderr, "csvlens: failed to load %s: %v\n", csvPath, err)
			dialog.ShowError(err, win)
		}
	}

	win.ShowAndRun()
}
