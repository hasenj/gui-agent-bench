package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func sampleFixturePath(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", "..", "fixtures", "sample_50k.csv")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("expected fixture at %s: %v", p, err)
	}
	return p
}

func TestDatasetLoadSearchSortAndExport(t *testing.T) {
	a := test.NewTempApp(t)
	win := a.NewWindow("csvlens test")
	win.Resize(fyne.NewSize(1280, 800))

	ui := NewCSVLensApp(a, win)
	if err := ui.LoadFile(sampleFixturePath(t)); err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}

	if got := len(ui.dataset.Rows); got != 50000 {
		t.Fatalf("expected 50000 rows, got %d", got)
	}
	if got := len(ui.filtered); got != 50000 {
		t.Fatalf("expected 50000 filtered rows initially, got %d", got)
	}
	if ui.rowCountLabel.Text != "Showing 50,000 of 50,000 rows" {
		t.Fatalf("unexpected row count label: %q", ui.rowCountLabel.Text)
	}

	// Verify numeric detection on amount_usd (column 5) and category detection on status (column 6).
	if !ui.dataset.NumericCols[5] {
		t.Fatalf("expected amount_usd column to be detected as numeric")
	}
	if ui.dataset.CategoryCol != 6 {
		t.Fatalf("expected status column (index 6) as category col, got %d", ui.dataset.CategoryCol)
	}
	if len(ui.dataset.CategoryValues) < 3 {
		t.Fatalf("expected multiple status values, got %v", ui.dataset.CategoryValues)
	}

	// Test numeric-aware ascending sort on amount_usd.
	ui.ToggleSort(5)
	firstVal, _ := strconv.ParseFloat(ui.dataset.Rows[ui.filtered[0]][5], 64)
	lastVal, _ := strconv.ParseFloat(ui.dataset.Rows[ui.filtered[len(ui.filtered)-1]][5], 64)
	if firstVal > lastVal {
		t.Fatalf("expected numeric ascending sort: first=%f > last=%f", firstVal, lastVal)
	}

	// Toggle descending sort on amount_usd.
	ui.ToggleSort(5)
	descFirst, _ := strconv.ParseFloat(ui.dataset.Rows[ui.filtered[0]][5], 64)
	descLast, _ := strconv.ParseFloat(ui.dataset.Rows[ui.filtered[len(ui.filtered)-1]][5], 64)
	if descFirst < descLast {
		t.Fatalf("expected numeric descending sort: first=%f < last=%f", descFirst, descLast)
	}
	if descFirst != lastVal || descLast != firstVal {
		t.Fatalf("expected min/max symmetry between asc and desc sorts")
	}

	// Test status filter + case-insensitive substring search.
	ui.SetCategoryFilter("Overdue")
	overdueCount := len(ui.filtered)
	if overdueCount == 0 || overdueCount >= 50000 {
		t.Fatalf("unexpected overdue count: %d", overdueCount)
	}
	for _, idx := range ui.filtered[:min(20, len(ui.filtered))] {
		if ui.dataset.Rows[idx][6] != "Overdue" {
			t.Fatalf("expected Overdue status, got %q", ui.dataset.Rows[idx][6])
		}
	}

	ui.SetSearch("tokyo")
	tokyoOverdue := len(ui.filtered)
	if tokyoOverdue == 0 || tokyoOverdue >= overdueCount {
		t.Fatalf("expected combined search+status filter to narrow rows: %d (overdue=%d)", tokyoOverdue, overdueCount)
	}
	if !strings.Contains(ui.rowCountLabel.Text, formatInt(tokyoOverdue)) {
		t.Fatalf("row count label %q missing filtered count %d", ui.rowCountLabel.Text, tokyoOverdue)
	}

	// Test keyboard navigation (Down then Up) updates row selection & detail inspector.
	ui.SelectRow(0)
	firstID := ui.inspectorTitle.Text
	ui.table.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if ui.selectedRow != 1 {
		t.Fatalf("expected selectedRow=1 after KeyDown, got %d", ui.selectedRow)
	}
	secondID := ui.inspectorTitle.Text
	if secondID == firstID {
		t.Fatalf("expected inspector title to change after KeyDown, stayed %q", secondID)
	}
	ui.table.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if ui.selectedRow != 0 || ui.inspectorTitle.Text != firstID {
		t.Fatalf("expected KeyUp to return to row 0 (%q), got row=%d title=%q", firstID, ui.selectedRow, ui.inspectorTitle.Text)
	}

	// Test CSV export of filtered & sorted rows.
	exportPath := filepath.Join(t.TempDir(), "filtered_export.csv")
	if err := ui.ExportFilteredToFile(exportPath); err != nil {
		t.Fatalf("ExportFilteredToFile failed: %v", err)
	}
	reloaded, err := LoadCSVFile(exportPath)
	if err != nil {
		t.Fatalf("reloading exported CSV failed: %v", err)
	}
	if len(reloaded.Rows) != tokyoOverdue {
		t.Fatalf("expected %d exported rows, got %d", tokyoOverdue, len(reloaded.Rows))
	}
	if reloaded.Rows[0][0] != ui.dataset.Rows[ui.filtered[0]][0] {
		t.Fatalf("expected exported order to match sorted view: got %q want %q",
			reloaded.Rows[0][0], ui.dataset.Rows[ui.filtered[0]][0])
	}
}

func TestHeadlessScreenshots(t *testing.T) {
	a := test.NewTempApp(t)
	win := a.NewWindow("csvlens — sample_50k.csv")
	win.Resize(fyne.NewSize(1280, 800))

	ui := NewCSVLensApp(a, win)
	if err := ui.LoadFile(sampleFixturePath(t)); err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}
	// Select a representative row so selection highlight + inspector pane are clearly visible.
	ui.SelectRow(3)

	outDir := filepath.Join("..", "..", "..", "screenshots", "fyne", "csvlens")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir screenshots dir: %v", err)
	}

	// Light mode render
	ui.SetThemeVariant(theme.VariantLight)
	lightImg := software.RenderCanvas(win.Canvas(), ui.theme)
	lightPath := filepath.Join(outDir, "light.png")
	savePNG(t, lightPath, lightImg)

	// Dark mode render
	ui.SetThemeVariant(theme.VariantDark)
	darkImg := software.RenderCanvas(win.Canvas(), ui.theme)
	darkPath := filepath.Join(outDir, "dark.png")
	savePNG(t, darkPath, darkImg)

	// Sanity check dimensions and that Light and Dark renders differ significantly in luminance.
	if lightImg.Bounds().Dx() < 1200 || lightImg.Bounds().Dy() < 750 {
		t.Fatalf("unexpected light screenshot bounds: %v", lightImg.Bounds())
	}
	lightLum := avgLuminance(lightImg)
	darkLum := avgLuminance(darkImg)
	if lightLum <= darkLum+40 {
		t.Fatalf("expected light mode (lum=%.1f) to be noticeably brighter than dark mode (lum=%.1f)", lightLum, darkLum)
	}
}

func savePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode %s: %v", path, err)
	}
}

func avgLuminance(img image.Image) float64 {
	b := img.Bounds()
	var sum float64
	var count int
	for y := b.Min.Y; y < b.Max.Y; y += 8 {
		for x := b.Min.X; x < b.Max.X; x += 8 {
			r, g, bl, _ := img.At(x, y).RGBA()
			lum := 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(bl>>8)
			sum += lum
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}
