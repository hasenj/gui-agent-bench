package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestAllPresetsValidAndMatch(t *testing.T) {
	presets := BuiltinPresets()
	if len(presets) < 5 {
		t.Fatalf("expected at least 5 built-in presets, got %d", len(presets))
	}
	if presets[0].Name != "HTTP Access Logs" {
		t.Fatalf("expected first preset to be HTTP Access Logs, got %q", presets[0].Name)
	}

	for _, p := range presets {
		res := Evaluate(p.Pattern, p.Flags, p.Sample, p.Replacement)
		if !res.Valid {
			t.Errorf("preset %q failed to compile: %s", p.Name, res.Err)
			continue
		}
		if len(res.Matches) == 0 {
			t.Errorf("preset %q produced 0 matches", p.Name)
		}
		if res.GroupCount == 0 {
			t.Errorf("preset %q expected capture groups, got 0", p.Name)
		}
		if res.Replaced == p.Sample {
			t.Errorf("preset %q replacement produced unchanged output", p.Name)
		}
	}
}

func TestFlagsBehavior(t *testing.T) {
	// Case-insensitive flag (i)
	resNoI := Evaluate("hello", Flags{}, "HELLO world", "hi")
	if len(resNoI.Matches) != 0 {
		t.Fatalf("expected 0 matches without i flag, got %d", len(resNoI.Matches))
	}
	resI := Evaluate("hello", Flags{IgnoreCase: true}, "HELLO world", "hi")
	if len(resI.Matches) != 1 || resI.Replaced != "hi world" {
		t.Fatalf("expected 1 match and replacement with i flag, got %d / %q", len(resI.Matches), resI.Replaced)
	}

	// Multiline flag (m)
	sample := "alpha\nbeta\ngamma"
	resNoM := Evaluate(`^\w+$`, Flags{}, sample, "[$0]")
	if len(resNoM.Matches) != 0 {
		t.Fatalf("expected 0 matches without m flag, got %d", len(resNoM.Matches))
	}
	resM := Evaluate(`^\w+$`, Flags{Multiline: true}, sample, "[$0]")
	if len(resM.Matches) != 3 {
		t.Fatalf("expected 3 matches with m flag, got %d", len(resM.Matches))
	}

	// DotAll flag (s)
	resNoS := Evaluate(`start.+end`, Flags{}, "start\nmiddle\nend", "DONE")
	if len(resNoS.Matches) != 0 {
		t.Fatalf("expected 0 matches without s flag, got %d", len(resNoS.Matches))
	}
	resS := Evaluate(`start.+end`, Flags{DotAll: true}, "start\nmiddle\nend", "DONE")
	if len(resS.Matches) != 1 || resS.Replaced != "DONE" {
		t.Fatalf("expected 1 match with s flag, got %d / %q", len(resS.Matches), resS.Replaced)
	}
}

func TestInvalidRegexDoesNotCrash(t *testing.T) {
	res := Evaluate("([unclosed", Flags{}, "hello world", "$1")
	if res.Valid {
		t.Fatal("expected invalid regex to report Valid=false")
	}
	if res.Err == "" {
		t.Fatal("expected non-empty syntax error message")
	}
	if len(res.Matches) != 0 {
		t.Fatalf("expected 0 matches on invalid regex, got %d", len(res.Matches))
	}
}

func TestComputeByteHighlightsPrecedence(t *testing.T) {
	sample := "user=alice status=200"
	res := Evaluate(`(\w+)=(\w+)`, Flags{}, sample, "$1:$2")
	if len(res.Matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(res.Matches))
	}

	hl := ComputeByteHighlights(len(sample), res.Matches, 1)
	// "user" is group 1 of match 0 (unselected)
	if hl[0].Kind != HighlightGroup || hl[0].GroupIndex != 1 || hl[0].Selected {
		t.Fatalf("unexpected highlight at byte 0: %+v", hl[0])
	}
	// "=" at byte 4 is full match (not inside a capture group)
	if hl[4].Kind != HighlightFullMatch || hl[4].Selected {
		t.Fatalf("unexpected highlight at byte 4: %+v", hl[4])
	}
	// "alice" at byte 5 is group 2 of match 0
	if hl[5].Kind != HighlightGroup || hl[5].GroupIndex != 2 || hl[5].Selected {
		t.Fatalf("unexpected highlight at byte 5: %+v", hl[5])
	}
	// " " at byte 10 is unmatched
	if hl[10].Kind != HighlightNone {
		t.Fatalf("expected unmatched space at byte 10, got %+v", hl[10])
	}
	// "status" at byte 11 is group 1 of selected match 1
	if hl[11].Kind != HighlightGroup || hl[11].GroupIndex != 1 || !hl[11].Selected {
		t.Fatalf("unexpected highlight at byte 11: %+v", hl[11])
	}
}

func TestFormatDuration(t *testing.T) {
	if got := FormatDuration(500 * time.Nanosecond); got != "<1 µs" {
		t.Errorf("got %q, want <1 µs", got)
	}
	if got := FormatDuration(42 * time.Microsecond); got != "42 µs" {
		t.Errorf("got %q, want 42 µs", got)
	}
	if got := FormatDuration(1500 * time.Microsecond); got != "1.50 ms" {
		t.Errorf("got %q, want 1.50 ms", got)
	}
}

func TestUIHeadlessLiveWorkflowAndScreenshots(t *testing.T) {
	a := test.NewTempApp(t)
	w := a.NewWindow("regexlab")
	w.Resize(fyne.NewSize(1340, 840))
	ui := NewAppUI(a, w)

	// 1. Verify initial HTTP Access Logs preset state
	if !ui.result.Valid {
		t.Fatalf("initial preset should be valid, got err: %s", ui.result.Err)
	}
	if len(ui.result.Matches) != 7 {
		t.Fatalf("expected 7 matches for HTTP Access Logs preset, got %d", len(ui.result.Matches))
	}
	if ui.result.GroupCount != 7 {
		t.Fatalf("expected 7 capture groups for HTTP Access Logs preset, got %d", ui.result.GroupCount)
	}
	if !strings.Contains(ui.result.Replaced, "[GET] /api/v2/orders?limit=25 -> HTTP 200 (18432 bytes) by alice @ 203.0.113.42") {
		t.Fatalf("unexpected initial replaced output:\n%s", ui.result.Replaced)
	}
	if !ui.errBanner.Hidden {
		t.Fatal("error banner should be hidden on valid pattern")
	}

	// 2. Capture headless Light & Dark screenshots when requested
	if outDir := os.Getenv("REGEXLAB_SCREENSHOT_DIR"); outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatalf("mkdir screenshot dir: %v", err)
		}

		// Light mode screenshot (default HTTP Access Logs with match #1 selected)
		ui.SetThemeVariant(theme.VariantLight)
		w.Resize(fyne.NewSize(1340, 840))
		lightImg := software.RenderCanvas(w.Canvas(), newRegexLabTheme(theme.VariantLight))
		savePNG(t, filepath.Join(outDir, "light.png"), lightImg)

		// Dark mode screenshot
		ui.SetThemeVariant(theme.VariantDark)
		w.Resize(fyne.NewSize(1340, 840))
		darkImg := software.RenderCanvas(w.Canvas(), newRegexLabTheme(theme.VariantDark))
		savePNG(t, filepath.Join(outDir, "dark.png"), darkImg)
	}

	// 3. Test live invalid regex banner and recovery
	ui.patternEntry.SetText("(?P<broken")
	if ui.result.Valid {
		t.Fatal("expected invalid regex state")
	}
	if ui.errBanner.Hidden {
		t.Fatal("expected error banner to be visible on invalid regex")
	}
	ui.patternEntry.SetText(`(GET|POST) (\S+)`)
	if !ui.result.Valid || !ui.errBanner.Hidden {
		t.Fatal("expected recovery when regex becomes valid again")
	}
	if len(ui.result.Matches) != 5 {
		t.Fatalf("expected 5 GET/POST matches, got %d", len(ui.result.Matches))
	}

	// 4. Test Replace template & Copy Result button
	ui.replaceEntry.SetText("$1::$2")
	if !strings.Contains(ui.result.Replaced, "GET::/api/v2/orders?limit=25") {
		t.Fatalf("expected live replaced preview update, got:\n%s", ui.result.Replaced)
	}
	ui.CopyReplacedResult()
	if ui.copyStatusLbl.Text != "Copied!" {
		t.Fatalf("expected Copied! status, got %q", ui.copyStatusLbl.Text)
	}
	if gotClip := a.Clipboard().Content(); gotClip != ui.result.Replaced {
		t.Fatalf("expected clipboard to contain replaced output, got %q", gotClip)
	}

	// 5. Test switching presets
	ui.presetSelect.SetSelected("Email Addresses")
	if ui.presetSelect.Selected != "Email Addresses" {
		t.Fatalf("expected Email Addresses selected, got %q", ui.presetSelect.Selected)
	}
	if len(ui.result.Matches) != 5 {
		t.Fatalf("expected 5 email matches, got %d", len(ui.result.Matches))
	}
}

func savePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	if img == nil {
		t.Fatalf("nil image for %s", path)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode png %s: %v", path, err)
	}
}
