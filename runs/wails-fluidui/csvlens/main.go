package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	screenshotDir := flag.String("screenshots", "", "capture headless light.png & dark.png into directory and exit")
	flag.Parse()

	var initialPath string
	if flag.NArg() > 0 {
		initialPath = flag.Arg(0)
	} else {
		initialPath = ResolveDefaultCSVPath()
	}

	var initialDS *CSVDataset
	var initialErr error
	if initialPath != "" {
		initialDS, initialErr = LoadCSVFile(initialPath)
	}

	state := newCSVLensApp(initialDS)
	if initialErr != nil {
		state.statusMsgProp.Set("Could not open " + initialPath + ": " + initialErr.Error())
	}

	// Headless screenshot mode using FluidUI's built-in software renderer.
	if *screenshotDir != "" {
		if err := captureLightAndDark(state, *screenshotDir); err != nil {
			log.Fatalf("capture screenshots: %v", err)
		}
		return
	}

	app := application.New(application.Options{
		Name:        "csvlens",
		Description: "Fast Local CSV Inspector",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	var mainWin *application.WebviewWindow

	state.onOpenCSV = func() {
		go func() {
			dlg := app.Dialog.OpenFile().
				SetTitle("Open CSV File").
				AddFilter("CSV Files (*.csv)", "*.csv").
				AddFilter("All Files (*.*)", "*.*")
			if mainWin != nil {
				dlg.AttachToWindow(mainWin)
			}
			selected, err := dlg.PromptForSingleSelection()
			if err != nil || selected == "" {
				return
			}
			state.loadFileAsync(selected)
		}()
	}

	state.onExportCSV = func() {
		if state.dataset == nil {
			state.statusMsgProp.Set("Nothing to export: no CSV loaded")
			return
		}
		// Snapshot dataset and filtered indices on the UI thread before spawning I/O.
		ds := state.dataset
		indices := append([]int(nil), state.filtered...)
		baseName := strings.TrimSuffix(ds.FileName, filepath.Ext(ds.FileName)) + "_filtered.csv"

		go func() {
			dlg := app.Dialog.SaveFile().
				SetMessage("Export Filtered CSV").
				SetFilename(baseName).
				AddFilter("CSV Files (*.csv)", "*.csv")
			if mainWin != nil {
				dlg.AttachToWindow(mainWin)
			}
			target, err := dlg.PromptForSingleSelection()
			if err != nil || target == "" {
				return
			}
			if err := ExportFilteredCSV(target, ds, indices); err != nil {
				state.enqueue(func() {
					state.statusMsgProp.Set("Export failed: " + err.Error())
				})
				return
			}
			state.enqueue(func() {
				state.statusMsgProp.Set(fmt.Sprintf("Exported %s rows to %s", FormatIntWithCommas(len(indices)), target))
			})
		}()
	}

	mainWin = app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title:          "csvlens — Fast Local CSV Inspector",
		Width:          1320,
		Height:         840,
		MinWidth:       920,
		MinHeight:      580,
		EnableFileDrop: true,
		Content: window.Content(
			func() fluidui.Element {
				elem := state.buildElement()
				// Select first row once the VirtualList controller is attached.
				if state.list != nil && state.selectedFiltered >= 0 {
					state.list.Select(state.selectedFiltered)
				}
				return elem
			},
			window.WithView(func(v *window.View) {
				state.view = v
				v.Theme = buildTheme(state.darkMode)
				v.Update = func() bool {
					return state.drainPending()
				}
				v.NextUpdate = func() time.Duration {
					return -1
				}
			}),
		),
	})

	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "csvlens error: %v\n", err)
		os.Exit(1)
	}
}

func captureLightAndDark(state *csvLensApp, dir string) error {
	// Light mode screenshot with row 3 selected so a rich Paid/Overdue/etc. row is highlighted.
	if len(state.filtered) > 3 {
		state.selectFilteredRow(3)
	}
	state.darkMode = false
	state.themeLabelProp.Set("Dark Mode")
	if err := state.renderHeadlessPNG(filepath.Join(dir, "light.png"), 1320, 840, 2.0); err != nil {
		return fmt.Errorf("light.png: %w", err)
	}

	// Dark mode screenshot.
	state.darkMode = true
	state.themeLabelProp.Set("Light Mode")
	if err := state.renderHeadlessPNG(filepath.Join(dir, "dark.png"), 1320, 840, 2.0); err != nil {
		return fmt.Errorf("dark.png: %w", err)
	}
	return nil
}
