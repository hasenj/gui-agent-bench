package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func fixturePath(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", "..", "fixtures", "sample_50k.csv")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("fixture not found at %s: %v", p, err)
	}
	return p
}

func TestCSVDataFilterSortExport(t *testing.T) {
	ds, err := LoadCSV(fixturePath(t))
	if err != nil {
		t.Fatalf("LoadCSV: %v", err)
	}
	if len(ds.Rows) != 50000 {
		t.Fatalf("got %d rows, want 50000", len(ds.Rows))
	}
	if !ds.Columns[5].IsNumeric {
		t.Fatalf("expected amount_usd (col 5) to be detected as numeric")
	}
	if ds.FilterCol != 6 || ds.FilterColName != "status" {
		t.Fatalf("got filter col %d (%q), want 6 (status)", ds.FilterCol, ds.FilterColName)
	}

	// Filter by status + search query.
	paidTokyo := FilterAndSort(ds, "tokyo", "Paid", ui.SortOrder{Column: "amount_usd", Descending: true})
	if len(paidTokyo) == 0 {
		t.Fatalf("expected matching rows for tokyo + Paid")
	}
	// Verify numeric descending order on amount_usd.
	nums := ds.NumericCols[5]
	for i := 1; i < len(paidTokyo); i++ {
		if nums[paidTokyo[i-1]] < nums[paidTokyo[i]] {
			t.Fatalf("not sorted descending at %d: %v < %v", i, nums[paidTokyo[i-1]], nums[paidTokyo[i]])
		}
	}

	// Export filtered rows and re-parse.
	outPath := filepath.Join(t.TempDir(), "exported.csv")
	if err := ExportCSV(outPath, ds, paidTokyo[:25]); err != nil {
		t.Fatalf("ExportCSV: %v", err)
	}
	reloaded, err := LoadCSV(outPath)
	if err != nil {
		t.Fatalf("reload exported CSV: %v", err)
	}
	if len(reloaded.Rows) != 25 {
		t.Fatalf("exported rows = %d, want 25", len(reloaded.Rows))
	}
	if reloaded.Rows[0][0] != ds.Rows[paidTokyo[0]][0] {
		t.Fatalf("first exported id = %q, want %q", reloaded.Rows[0][0], ds.Rows[paidTokyo[0]][0])
	}
}

func TestUIHeadlessInteractions(t *testing.T) {
	app := NewApp()
	if err := app.LoadFile(fixturePath(t)); err != nil {
		t.Fatalf("LoadFile: %v", err)
	}

	tt := ui.NewTester(app.view, 1280, 800)
	t.Cleanup(tt.Close)

	// Verify 50,000 rows loaded cleanly and inspector shows row 0.
	if !tt.HasText("Showing 50,000 of 50,000 rows") {
		t.Fatalf("expected row count readout, got texts: %v", tt.Texts())
	}
	if !tt.HasText("Row #1 · INV-000001") {
		t.Fatalf("expected inspector to show Row #1 · INV-000001")
	}

	// Verify live search filters rows and updates count readout.
	if err := tt.Click("Search CSV"); err != nil {
		t.Fatalf("click search: %v", err)
	}
	tt.Type("Tokyo")
	filteredCount := len(app.filteredRows.Peek())
	if filteredCount == 0 || filteredCount >= 50000 {
		t.Fatalf("unexpected filtered count for Tokyo: %d", filteredCount)
	}
	expectedCount := "Showing " + FormatInt(filteredCount) + " of 50,000 rows"
	if !tt.HasText(expectedCount) {
		t.Fatalf("expected %q in UI", expectedCount)
	}

	// Clear search and test status filter.
	app.searchQuery.Set("")
	app.statusFilter.Set("Paid")
	tt.Frame()
	paidCount := len(app.filteredRows.Peek())
	if paidCount == 0 || paidCount >= 50000 {
		t.Fatalf("unexpected Paid count: %d", paidCount)
	}
	if !tt.HasText("Showing " + FormatInt(paidCount) + " of 50,000 rows") {
		t.Fatalf("expected updated Paid count in UI")
	}

	// Reset filter and test click-to-sort on amount_usd column header.
	app.statusFilter.Set("All")
	tt.Frame()
	if err := tt.Click("amount_usd"); err != nil {
		t.Fatalf("click amount_usd header: %v", err)
	}
	ord := app.sortOrder.Peek()
	if ord.Column != "amount_usd" || ord.Descending {
		t.Fatalf("after 1st header click: %+v, want amount_usd asc", ord)
	}
	if err := tt.Click("amount_usd"); err != nil {
		t.Fatalf("2nd click amount_usd header: %v", err)
	}
	ord = app.sortOrder.Peek()
	if ord.Column != "amount_usd" || !ord.Descending {
		t.Fatalf("after 2nd header click: %+v, want amount_usd desc", ord)
	}

	// Reset sort and test row selection + keyboard navigation.
	app.sortOrder.Set(ui.SortOrder{})
	tt.Frame()
	if err := tt.Click("INV-000002"); err != nil {
		t.Fatalf("click row 2: %v", err)
	}
	if app.selectedRow.Peek() != 1 {
		t.Fatalf("selectedRow = %d, want 1", app.selectedRow.Peek())
	}
	if !tt.HasText("Row #2 · INV-000002") {
		t.Fatalf("inspector did not update to INV-000002")
	}
	tt.Key(0, ui.KeyDown)
	if app.selectedRow.Peek() != 2 {
		t.Fatalf("after KeyDown selectedRow = %d, want 2", app.selectedRow.Peek())
	}
	if !tt.HasText("Row #3 · INV-000003") {
		t.Fatalf("inspector did not update to INV-000003")
	}

	// Test Light / Dark mode toggle button.
	if app.darkMode.Peek() {
		t.Fatalf("expected initial light mode")
	}
	if err := tt.Click("Toggle Theme"); err != nil {
		t.Fatalf("click Toggle Theme: %v", err)
	}
	if !app.darkMode.Peek() {
		t.Fatalf("expected dark mode after toggle")
	}
	if !tt.HasText("Light Mode") {
		t.Fatalf("expected button label to switch to Light Mode")
	}

	// Check MyGo reactive hygiene diagnostics.
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("owned writes: %v", w)
	}
	if d := tt.DisposedMemos(); len(d) > 0 {
		t.Errorf("disposed memos: %v", d)
	}
}

func TestCaptureScreenshots(t *testing.T) {
	if os.Getenv("CSVLENS_CAPTURE_SCREENSHOTS") == "" {
		t.Skip("set CSVLENS_CAPTURE_SCREENSHOTS=1 to write light.png and dark.png")
	}

	app := NewApp()
	if err := app.LoadFile(fixturePath(t)); err != nil {
		t.Fatalf("LoadFile: %v", err)
	}

	tt := ui.NewTester(app.view, 1280, 800)
	t.Cleanup(tt.Close)
	tt.SetScale(2)
	// Select row 2 (INV-000003) for a rich inspector preview.
	app.selectedRow.Set(2)
	tt.Frame()

	outDir := filepath.Join("..", "..", "..", "screenshots", "mygo", "csvlens")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir screenshots dir: %v", err)
	}

	writePNG := func(name string) {
		img := tt.Image()
		if img == nil {
			t.Fatalf("tt.Image() returned nil for %s", name)
		}
		f, err := os.Create(filepath.Join(outDir, name))
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("encode %s: %v", name, err)
		}
	}

	writePNG("light.png")

	app.darkMode.Set(true)
	tt.SetDark(true)
	tt.Frame()
	writePNG("dark.png")

	// Verify theme text switched cleanly.
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "Light Mode") {
		t.Errorf("expected dark mode screenshot to show Light Mode toggle")
	}
}
