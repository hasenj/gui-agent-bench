package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/x/explorer"
)

type loadResult struct {
	ds  *Dataset
	err error
}

type exportResult struct {
	msg string
	err error
}

func main() {
	var initialPath string
	if len(os.Args) > 1 {
		initialPath = os.Args[1]
	} else {
		initialPath = FindDefaultCSV()
	}

	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("csvlens — Fast Local CSV Inspector"),
			app.Size(unit.Dp(1360), unit.Dp(840)),
			app.MinSize(unit.Dp(760), unit.Dp(520)),
		)
		if err := runWindow(w, initialPath); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func runWindow(w *app.Window, initialPath string) error {
	expl := explorer.NewExplorer(w)
	state := NewAppState()

	if initialPath != "" {
		ds, err := LoadCSVFile(initialPath)
		if err != nil {
			state.errMsg = fmt.Sprintf("failed to open %s: %v", initialPath, err)
		} else {
			state.SetDataset(ds)
		}
	}

	loadCh := make(chan loadResult, 1)
	exportCh := make(chan exportResult, 1)

	state.OnOpenCSV = func() {
		go func() {
			rc, err := expl.ChooseFile(".csv")
			if err != nil {
				if errors.Is(err, explorer.ErrUserDecline) {
					return
				}
				loadCh <- loadResult{err: err}
				w.Invalidate()
				return
			}
			defer rc.Close()

			name := "selected.csv"
			path := ""
			if named, ok := rc.(interface{ Name() string }); ok && named.Name() != "" {
				path = named.Name()
				name = filepath.Base(path)
			}
			ds, err := LoadCSV(rc, name, path)
			loadCh <- loadResult{ds: ds, err: err}
			w.Invalidate()
		}()
	}

	state.OnExportCSV = func() {
		// Snapshot current dataset and filtered indices for safe background write.
		ds := state.ds
		indices := append([]int(nil), state.filtered...)
		defaultName := "filtered.csv"
		if ds != nil && ds.Name != "" {
			base := ds.Name
			ext := filepath.Ext(base)
			defaultName = base[:len(base)-len(ext)] + "_filtered.csv"
		}

		go func() {
			wc, err := expl.CreateFile(defaultName)
			if err != nil {
				if errors.Is(err, explorer.ErrUserDecline) {
					return
				}
				exportCh <- exportResult{err: err}
				w.Invalidate()
				return
			}
			writeErr := ExportCSV(wc, ds, indices)
			closeErr := wc.Close()
			if writeErr != nil {
				exportCh <- exportResult{err: writeErr}
			} else if closeErr != nil {
				exportCh <- exportResult{err: closeErr}
			} else {
				exportCh <- exportResult{msg: fmt.Sprintf("Exported %s rows", FormatInt(len(indices)))}
			}
			w.Invalidate()
		}()
	}

	events := make(chan event.Event)
	acks := make(chan struct{})

	go func() {
		for {
			ev := w.Event()
			events <- ev
			<-acks
			if _, ok := ev.(app.DestroyEvent); ok {
				return
			}
		}
	}()

	var ops op.Ops
	for {
		select {
		case res := <-loadCh:
			if res.err != nil {
				state.errMsg = res.err.Error()
			} else if res.ds != nil {
				state.SetDataset(res.ds)
			}
			w.Invalidate()

		case res := <-exportCh:
			if res.err != nil {
				state.errMsg = res.err.Error()
			} else {
				state.errMsg = ""
				state.statusMsg = res.msg
			}
			w.Invalidate()

		case e := <-events:
			expl.ListenEvents(e)

			switch e := e.(type) {
			case app.DestroyEvent:
				acks <- struct{}{}
				return e.Err

			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				state.Layout(gtx)
				e.Frame(gtx.Ops)
				acks <- struct{}{}

			default:
				acks <- struct{}{}
			}
		}
	}
}
