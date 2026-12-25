package main

import (
	"fmt"
	"os"

	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("splittrip — Kyoto Weekend"),
			app.Size(unit.Dp(1180), unit.Dp(780)),
			app.MinSize(unit.Dp(900), unit.Dp(600)),
		)
		if err := runWindow(w); err != nil {
			fmt.Fprintf(os.Stderr, "splittrip: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}

func runWindow(w *app.Window) error {
	a := NewApp(DefaultDataPath())
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			a.Layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}
