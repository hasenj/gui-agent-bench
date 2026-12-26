package main

import (
	"image/color"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func loadSample50k(t *testing.T) *CSVDataset {
	t.Helper()
	p := ResolveDefaultCSVPath()
	if p == "" {
		t.Fatal("sample_50k.csv fixture not found")
	}
	ds, err := LoadCSVFile(p)
	if err != nil {
		t.Fatalf("LoadCSVFile(%s): %v", p, err)
	}
	return ds
}

func TestLoadFilterSortExport50k(t *testing.T) {
	ds := loadSample50k(t)
	if len(ds.Rows) != 50000 {
		t.Fatalf("expected 50000 rows, got %d", len(ds.Rows))
	}
	if len(ds.Headers) != 8 {
		t.Fatalf("expected 8 columns, got %d", len(ds.Headers))
	}

	// amount_usd (col 5) must be detected as numeric; status (col 6) as filter column.
	if !ds.NumericCols[5] {
		t.Fatalf("expected amount_usd column to be detected as numeric")
	}
	if ds.FilterCol != 6 || !strings.EqualFold(ds.FilterColName, "status") {
		t.Fatalf("expected status filter column at index 6, got index=%d name=%q", ds.FilterCol, ds.FilterColName)
	}
	if len(ds.FilterValues) < 3 {
		t.Fatalf("expected multiple status values, got %v", ds.FilterValues)
	}

	// Numeric-aware descending sort on amount_usd.
	sortedDesc := ds.FilterAndSort("", "All", SortState{Column: 5, Descending: true})
	if len(sortedDesc) != 50000 {
		t.Fatalf("expected 50000 sorted rows, got %d", len(sortedDesc))
	}
	prev := math.Inf(1)
	for i := 0; i < 200; i++ {
		v, err := strconv.ParseFloat(ds.Rows[sortedDesc[i]][5], 64)
		if err != nil {
			t.Fatalf("parse amount_usd: %v", err)
		}
		if v > prev {
			t.Fatalf("numeric sort broken at %d: %f > %f", i, v, prev)
		}
		prev = v
	}

	// Combined search + status filter.
	filtered := ds.FilterAndSort("stripe", "Paid", SortState{Column: 5, Descending: false})
	if len(filtered) == 0 || len(filtered) >= 50000 {
		t.Fatalf("unexpected combined filter count: %d", len(filtered))
	}
	for _, idx := range filtered[:min(50, len(filtered))] {
		row := ds.Rows[idx]
		if row[6] != "Paid" {
			t.Fatalf("expected Paid status, got %q", row[6])
		}
		if !strings.Contains(strings.ToLower(strings.Join(row, " ")), "stripe") {
			t.Fatalf("row %v does not contain 'stripe'", row)
		}
	}

	// Export filtered rows and round-trip verify.
	outPath := filepath.Join(t.TempDir(), "exported.csv")
	if err := ExportFilteredCSV(outPath, ds, filtered); err != nil {
		t.Fatalf("ExportFilteredCSV: %v", err)
	}
	reloaded, err := LoadCSVFile(outPath)
	if err != nil {
		t.Fatalf("reload exported CSV: %v", err)
	}
	if len(reloaded.Rows) != len(filtered) {
		t.Fatalf("expected %d exported rows, got %d", len(filtered), len(reloaded.Rows))
	}
	if reloaded.Rows[0][0] != ds.Rows[filtered[0]][0] {
		t.Fatalf("first exported row ID mismatch: got %q want %q", reloaded.Rows[0][0], ds.Rows[filtered[0]][0])
	}
}

func TestHeadlessFluidUIRenderAndInteractions(t *testing.T) {
	ds := loadSample50k(t)
	app := newCSVLensApp(ds)

	ui, r, err := app.buildHeadlessUI(1280, 800, 1.0)
	if err != nil {
		t.Fatalf("buildHeadlessUI: %v", err)
	}
	defer r.Close()

	// Initial state: 50,000 rows, first row selected.
	if app.rowCountProp.Get() != "Showing 50,000 of 50,000 rows" {
		t.Fatalf("unexpected rowCountProp: %q", app.rowCountProp.Get())
	}
	if app.selectedFiltered != 0 {
		t.Fatalf("expected initial selectedFiltered=0, got %d", app.selectedFiltered)
	}

	// Render light frame and verify non-blank pixel output.
	r.Clear()
	ui.Draw(r)
	r.Flush()
	lightImg := r.Image()
	if lightImg == nil || lightImg.Bounds().Dx() != 1280 || lightImg.Bounds().Dy() != 800 {
		t.Fatalf("unexpected light render image bounds: %v", lightImg)
	}
	if countDistinctColors(lightImg.Pix) < 20 {
		t.Fatalf("light render appears blank or degenerate")
	}

	// Click first row to give VirtualList focus, then navigate with keyboard Down twice.
	row0 := app.list.RowBounds(0)
	if row0.W <= 0 || row0.H <= 0 {
		t.Fatalf("expected visible row 0 bounds, got %+v", row0)
	}
	ui.PointerDown(row0.X+20, row0.Y+row0.H/2)
	ui.PointerUp(row0.X+20, row0.Y+row0.H/2)
	ui.KeyDown(fluidui.KeyDown, false)
	ui.KeyDown(fluidui.KeyDown, false)
	if app.selectedFiltered != 2 {
		t.Fatalf("expected selectedFiltered=2 after 2x KeyDown, got %d", app.selectedFiltered)
	}

	// Search & status filter interaction.
	app.setSearchQuery("Osaka")
	app.setFilterValue("Pending")
	if len(app.filtered) == 0 || len(app.filtered) >= 50000 {
		t.Fatalf("unexpected filtered length: %d", len(app.filtered))
	}
	if !strings.HasPrefix(app.rowCountProp.Get(), "Showing ") || !strings.HasSuffix(app.rowCountProp.Get(), " of 50,000 rows") {
		t.Fatalf("unexpected row count readout: %q", app.rowCountProp.Get())
	}

	// Toggle numeric sort and verify dark mode headless render.
	app.toggleSort(5)
	if app.sortState.Column != 5 || app.sortState.Descending {
		t.Fatalf("expected ascending sort on col 5, got %+v", app.sortState)
	}

	app.darkMode = true
	uiDark, rDark, err := app.buildHeadlessUI(1280, 800, 1.0)
	if err != nil {
		t.Fatalf("buildHeadlessUI dark: %v", err)
	}
	defer rDark.Close()
	rDark.Clear()
	uiDark.Draw(rDark)
	rDark.Flush()
	darkImg := rDark.Image()
	if countDistinctColors(darkImg.Pix) < 20 {
		t.Fatalf("dark render appears blank or degenerate")
	}
	// Verify dark background is significantly darker than light background.
	if luminance(darkImg.RGBAAt(10, 10)) >= luminance(lightImg.RGBAAt(10, 10)) {
		t.Fatalf("expected dark mode background to be darker than light mode")
	}
}

func countDistinctColors(pix []byte) int {
	seen := make(map[uint32]struct{}, 128)
	for i := 0; i+3 < len(pix); i += 16 {
		k := uint32(pix[i])<<24 | uint32(pix[i+1])<<16 | uint32(pix[i+2])<<8 | uint32(pix[i+3])
		seen[k] = struct{}{}
		if len(seen) >= 64 {
			return len(seen)
		}
	}
	return len(seen)
}

func luminance(c color.RGBA) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}
