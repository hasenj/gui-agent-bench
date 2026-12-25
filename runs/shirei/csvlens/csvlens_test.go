package main

import (
	"os"
	"path/filepath"
	"testing"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

func fixturePath(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", "..", "fixtures", "sample_50k.csv")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("fixture not found at %s: %v", p, err)
	}
	return p
}

func TestLoadSample50k(t *testing.T) {
	ds, err := LoadCSV(fixturePath(t))
	if err != nil {
		t.Fatalf("LoadCSV failed: %v", err)
	}
	if len(ds.Rows) != 50000 {
		t.Fatalf("expected 50000 rows, got %d", len(ds.Rows))
	}
	if len(ds.Headers) != 8 {
		t.Fatalf("expected 8 columns, got %d", len(ds.Headers))
	}
	// amount_usd is column 5 and must be detected as numeric.
	if ds.Headers[5] != "amount_usd" || !ds.Columns[5].Numeric {
		t.Fatalf("expected amount_usd to be detected as numeric, got header=%q numeric=%v", ds.Headers[5], ds.Columns[5].Numeric)
	}
	// status is column 6 and must be detected as filter column.
	if ds.FilterCol != 6 || ds.Headers[ds.FilterCol] != "status" {
		t.Fatalf("expected status filter col at index 6, got %d", ds.FilterCol)
	}
	if len(ds.FilterValues) != 5 {
		t.Fatalf("expected 5 unique statuses, got %v", ds.FilterValues)
	}
}

func TestFilterAndNumericSortAndExport(t *testing.T) {
	ds, err := LoadCSV(fixturePath(t))
	if err != nil {
		t.Fatalf("LoadCSV failed: %v", err)
	}

	// Filter by status == "Overdue" and search "tokyo" (case-insensitive).
	filtered := FilterRows(ds, "tokyo", "Overdue")
	if len(filtered) == 0 || len(filtered) >= len(ds.Rows) {
		t.Fatalf("unexpected filtered row count: %d", len(filtered))
	}
	for _, r := range filtered {
		if r.Fields[6] != "Overdue" {
			t.Fatalf("row %d has status %q, want Overdue", r.Index, r.Fields[6])
		}
	}

	// Sort numerically descending by amount_usd (col 5).
	sortedDesc := SortRows(filtered, ds, 5, true)
	for i := 1; i < len(sortedDesc); i++ {
		if sortedDesc[i-1].Nums[5] < sortedDesc[i].Nums[5] {
			t.Fatalf("numeric sort desc violated at %d: %v < %v", i, sortedDesc[i-1].Nums[5], sortedDesc[i].Nums[5])
		}
	}

	// Sort numerically ascending by amount_usd (col 5).
	sortedAsc := SortRows(filtered, ds, 5, false)
	for i := 1; i < len(sortedAsc); i++ {
		if sortedAsc[i-1].Nums[5] > sortedAsc[i].Nums[5] {
			t.Fatalf("numeric sort asc violated at %d: %v > %v", i, sortedAsc[i-1].Nums[5], sortedAsc[i].Nums[5])
		}
	}
	if sortedAsc[0].Nums[5] >= sortedDesc[0].Nums[5] {
		t.Fatalf("expected min < max, got %v >= %v", sortedAsc[0].Nums[5], sortedDesc[0].Nums[5])
	}

	// Export and re-load to verify exact filtered & sorted round-trip.
	outPath := filepath.Join(t.TempDir(), "exported.csv")
	if err := ExportCSV(outPath, ds.Headers, sortedDesc); err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}
	reloaded, err := LoadCSV(outPath)
	if err != nil {
		t.Fatalf("reloading exported CSV failed: %v", err)
	}
	if len(reloaded.Rows) != len(sortedDesc) {
		t.Fatalf("exported row count mismatch: got %d, want %d", len(reloaded.Rows), len(sortedDesc))
	}
	if reloaded.Rows[0].Fields[0] != sortedDesc[0].Fields[0] {
		t.Fatalf("first exported row ID mismatch: got %s, want %s", reloaded.Rows[0].Fields[0], sortedDesc[0].Fields[0])
	}
}

func TestHeadlessUIInteractionAndRender(t *testing.T) {
	SetLightColorScheme(LightColorScheme())
	SetDarkColorScheme(DarkColorScheme())

	state := NewAppState()
	if err := state.LoadFile(fixturePath(t)); err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}

	driveFrame := func(mouse Vec2, action MouseAction) {
		GetHost().WindowSize = Vec2{1280, 800}
		GetInputState().MousePoint = mouse
		GetFrameInput().Mouse = action
		GetFrameInput().Scroll = Vec2{}
		GetFrameInput().Motion = Vec2{}
		GetFrameInput().Key = 0
		GetFrameInput().Text = ""
		GetFrameInput().DroppedFiles = nil
		RunFrameFn(func() {
			ModAttrs(func(a *AttrSet) { a.Animations = 0 })
			state.RootView()
		})
	}

	// Settle initial frame.
	driveFrame(Vec2{-1000, -1000}, 0)
	driveFrame(Vec2{-1000, -1000}, 0)

	// Verify key controls exist in the access tree.
	for _, name := range []string{"open-csv", "export-csv", "toggle-theme", "search-input", "status-filter", "row-count", "csv-table", "inspector-fields"} {
		if _, ok := QueryContainer(name); !ok {
			t.Errorf("expected control %q in access tree", name)
		}
	}

	// Click dark mode toggle (down + up).
	toggleNode, ok := QueryContainer("toggle-theme")
	if !ok {
		t.Fatal("toggle-theme not found")
	}
	center := Vec2Add(toggleNode.Rect.Origin, Vec2{toggleNode.Rect.Size[0] / 2, toggleNode.Rect.Size[1] / 2})
	driveFrame(center, MouseClick)
	driveFrame(center, MouseRelease)
	if !state.DarkMode {
		t.Fatalf("expected DarkMode to toggle to true after click")
	}

	// Verify headless software rendering produces valid images in both themes.
	state.DarkMode = false
	lightImg := RenderToImage(1280, 800, state.RootView)
	if lightImg.Bounds().Dx() != 2560 || lightImg.Bounds().Dy() != 1600 {
		t.Fatalf("unexpected light render bounds: %v", lightImg.Bounds())
	}

	state.DarkMode = true
	darkImg := RenderToImage(1280, 800, state.RootView)
	if darkImg.Bounds().Dx() != 2560 || darkImg.Bounds().Dy() != 1600 {
		t.Fatalf("unexpected dark render bounds: %v", darkImg.Bounds())
	}
}
