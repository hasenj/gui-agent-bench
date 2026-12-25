package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestLoadFilterSortExport50k(t *testing.T) {
	fixture := FindDefaultCSV()
	if fixture == "" {
		t.Fatal("default sample_50k.csv fixture not found")
	}

	start := time.Now()
	ds, err := LoadCSVFile(fixture)
	if err != nil {
		t.Fatalf("LoadCSVFile failed: %v", err)
	}
	loadDur := time.Since(start)
	t.Logf("Loaded %d rows in %v", len(ds.Rows), loadDur)

	if len(ds.Rows) != 50000 {
		t.Fatalf("expected 50000 rows, got %d", len(ds.Rows))
	}
	if len(ds.Headers) != 8 {
		t.Fatalf("expected 8 headers, got %d: %v", len(ds.Headers), ds.Headers)
	}
	if ds.FilterCol < 0 || ds.FilterColName != "status" {
		t.Fatalf("expected status filter column, got idx=%d name=%q", ds.FilterCol, ds.FilterColName)
	}
	if len(ds.FilterValues) < 4 {
		t.Fatalf("expected multiple unique status values, got %v", ds.FilterValues)
	}

	// Verify amount_usd detected as numeric.
	amountCol := -1
	for i, h := range ds.Headers {
		if h == "amount_usd" {
			amountCol = i
			break
		}
	}
	if amountCol < 0 || !ds.IsNumeric[amountCol] {
		t.Fatalf("expected amount_usd to be detected as numeric")
	}

	// Filter by status + case-insensitive search + numeric descending sort.
	filtered := FilterAndSort(ds, "osaka", "Paid", amountCol, false)
	if len(filtered) == 0 {
		t.Fatal("expected non-empty filtered results for query=osaka status=Paid")
	}
	for i, idx := range filtered {
		row := ds.Rows[idx]
		if row[ds.FilterCol] != "Paid" {
			t.Fatalf("row %d has status %q, want Paid", idx, row[ds.FilterCol])
		}
		if !strings.Contains(strings.ToLower(strings.Join(row, " ")), "osaka") {
			t.Fatalf("row %d does not match query 'osaka': %v", idx, row)
		}
		if i > 0 {
			prev := ds.NumValues[amountCol][filtered[i-1]]
			curr := ds.NumValues[amountCol][idx]
			if prev < curr {
				t.Fatalf("numeric descending sort violated at %d: %v < %v", i, prev, curr)
			}
		}
	}

	// Export filtered rows and verify round-trip.
	var buf bytes.Buffer
	if err := ExportCSV(&buf, ds, filtered[:25]); err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}
	roundTrip, err := LoadCSV(&buf, "exported.csv", "")
	if err != nil {
		t.Fatalf("LoadCSV round-trip failed: %v", err)
	}
	if len(roundTrip.Rows) != 25 {
		t.Fatalf("expected 25 exported rows, got %d", len(roundTrip.Rows))
	}
	if roundTrip.Rows[0][0] != ds.Rows[filtered[0]][0] {
		t.Fatalf("exported first row ID mismatch: got %q want %q", roundTrip.Rows[0][0], ds.Rows[filtered[0]][0])
	}
}

func TestHeadlessRenderAndScreenshots(t *testing.T) {
	fixture := FindDefaultCSV()
	if fixture == "" {
		t.Fatal("default sample_50k.csv fixture not found")
	}
	ds, err := LoadCSVFile(fixture)
	if err != nil {
		t.Fatalf("LoadCSVFile failed: %v", err)
	}

	const (
		logicalW = 1400
		logicalH = 880
		scale    = 2
	)
	sz := image.Pt(logicalW*scale, logicalH*scale)

	hw, err := headless.NewWindow(sz.X, sz.Y)
	if err != nil {
		t.Fatalf("headless.NewWindow failed: %v", err)
	}
	defer hw.Release()

	state := NewAppState()
	state.SetDataset(ds)
	// Select row #3 so both zebra rows and selected row highlight are clearly visible.
	state.selectedPos = 2

	renderToPNG := func(outPath string) {
		var ops op.Ops
		gtx := layout.Context{
			Ops:         &ops,
			Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
			Constraints: layout.Exact(sz),
			Now:         time.Now(),
		}
		// Run two layout passes so list scrollbar metrics settle.
		state.Layout(gtx)
		ops.Reset()
		gtx.Ops = &ops
		state.Layout(gtx)

		if err := hw.Frame(&ops); err != nil {
			t.Fatalf("headless Frame failed: %v", err)
		}
		img := image.NewRGBA(image.Rectangle{Max: sz})
		if err := hw.Screenshot(img); err != nil {
			t.Fatalf("headless Screenshot failed: %v", err)
		}

		// Verify rendered image is not blank.
		nonUniform := false
		firstPix := img.RGBAAt(0, 0)
		for y := 0; y < sz.Y; y += 20 {
			for x := 0; x < sz.X; x += 20 {
				if img.RGBAAt(x, y) != firstPix {
					nonUniform = true
					break
				}
			}
			if nonUniform {
				break
			}
		}
		if !nonUniform {
			t.Fatalf("rendered screenshot %s appears completely uniform/blank", outPath)
		}

		if outPath != "" {
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				t.Fatalf("mkdir for screenshot failed: %v", err)
			}
			f, err := os.Create(outPath)
			if err != nil {
				t.Fatalf("create screenshot %s failed: %v", outPath, err)
			}
			if err := png.Encode(f, img); err != nil {
				f.Close()
				t.Fatalf("png encode failed: %v", err)
			}
			if err := f.Close(); err != nil {
				t.Fatalf("close screenshot failed: %v", err)
			}
		}
	}

	saveScreenshots := os.Getenv("CSVLENS_SAVE_SCREENSHOTS") == "1"
	lightPath, darkPath := "", ""
	if saveScreenshots {
		shotDir := filepath.Join("..", "..", "..", "screenshots", "gio", "csvlens")
		lightPath = filepath.Join(shotDir, "light.png")
		darkPath = filepath.Join(shotDir, "dark.png")
	}

	// Light mode render (full 50,000 rows, default view).
	state.SetDarkMode(false)
	renderToPNG(lightPath)

	// Dark mode render (sorted by amount_usd descending so sort indicator is also verified).
	state.SetDarkMode(true)
	state.ToggleSort(5) // amount_usd asc
	state.ToggleSort(5) // amount_usd desc
	state.selectedPos = 1
	renderToPNG(darkPath)
}
