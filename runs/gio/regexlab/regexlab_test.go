package main

import (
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

func TestBuiltinPresetsAllMatchAndReplace(t *testing.T) {
	presets := BuiltinPresets()
	if len(presets) < 5 {
		t.Fatalf("expected at least 5 presets, got %d", len(presets))
	}
	if presets[0].Name != "HTTP Access Logs" {
		t.Fatalf("expected default preset to be HTTP Access Logs, got %q", presets[0].Name)
	}

	for _, pr := range presets {
		t.Run(pr.Name, func(t *testing.T) {
			res := Evaluate(pr.Pattern, pr.Flags, pr.SampleText, pr.Replacement)
			if res.Err != nil {
				t.Fatalf("preset %q failed to compile: %v", pr.Name, res.Err)
			}
			if len(res.Matches) == 0 {
				t.Fatalf("preset %q produced 0 matches", pr.Name)
			}
			if res.GroupCount == 0 {
				t.Fatalf("preset %q expected capture groups", pr.Name)
			}
			if res.Replaced == pr.SampleText {
				t.Fatalf("preset %q replacement did not transform sample text", pr.Name)
			}
		})
	}
}

func TestHTTPAccessLogDefaultPresetCountsAndReplace(t *testing.T) {
	app := NewApp()
	if app.result.Err != nil {
		t.Fatalf("unexpected error on default preset: %v", app.result.Err)
	}
	if got := len(app.result.Matches); got != 8 {
		t.Fatalf("expected 8 HTTP access log matches, got %d", got)
	}
	if got := app.result.GroupCount; got != 6 {
		t.Fatalf("expected 6 capture groups, got %d", got)
	}
	if got := app.result.TotalCaptures; got != 48 {
		t.Fatalf("expected 48 total captures, got %d", got)
	}
	firstLine := strings.Split(app.result.Replaced, "\n")[0]
	wantFirst := `[200] GET /api/v2/orders?limit=25 (18420 B) <- 10.0.4.18`
	if firstLine != wantFirst {
		t.Fatalf("unexpected first replaced line:\n got: %q\nwant: %q", firstLine, wantFirst)
	}
}

func TestFlagsBehavior(t *testing.T) {
	// Case-insensitive flag (i)
	resNoI := Evaluate(`error`, Flags{}, "ERROR: disk full\nerror: retry", "WARN")
	if len(resNoI.Matches) != 1 {
		t.Fatalf("without i flag expected 1 match, got %d", len(resNoI.Matches))
	}
	resI := Evaluate(`error`, Flags{CaseInsensitive: true}, "ERROR: disk full\nerror: retry", "WARN")
	if len(resI.Matches) != 2 {
		t.Fatalf("with i flag expected 2 matches, got %d", len(resI.Matches))
	}

	// Multiline flag (m)
	resNoM := Evaluate(`^line\d+`, Flags{}, "line1\nline2\nline3", "")
	if len(resNoM.Matches) != 1 {
		t.Fatalf("without m flag expected 1 match, got %d", len(resNoM.Matches))
	}
	resM := Evaluate(`^line\d+`, Flags{Multiline: true}, "line1\nline2\nline3", "")
	if len(resM.Matches) != 3 {
		t.Fatalf("with m flag expected 3 matches, got %d", len(resM.Matches))
	}

	// DotAll flag (s)
	resNoS := Evaluate(`start.*end`, Flags{}, "start\nmiddle\nend", "")
	if len(resNoS.Matches) != 0 {
		t.Fatalf("without s flag expected 0 matches, got %d", len(resNoS.Matches))
	}
	resS := Evaluate(`start.*end`, Flags{DotAll: true}, "start\nmiddle\nend", "")
	if len(resS.Matches) != 1 {
		t.Fatalf("with s flag expected 1 match, got %d", len(resS.Matches))
	}
}

func TestInvalidRegexDoesNotCrash(t *testing.T) {
	res := Evaluate(`([unclosed`, Flags{}, "hello world", "$1")
	if res.Err == nil {
		t.Fatalf("expected compile error for invalid regex")
	}
	if len(res.Matches) != 0 {
		t.Fatalf("expected 0 matches on invalid regex, got %d", len(res.Matches))
	}
	if res.Replaced != "hello world" {
		t.Fatalf("expected original sample preserved on error, got %q", res.Replaced)
	}
}

func TestUnicodeByteToRuneMappingAndNumberedReplacement(t *testing.T) {
	sample := "価格: ¥1200, 割引: ¥350"
	res := Evaluate(`¥(\d+)`, Flags{}, sample, "JPY $1")
	if res.Err != nil {
		t.Fatalf("unexpected error: %v", res.Err)
	}
	if len(res.Matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(res.Matches))
	}
	// Runes before first '¥': '価'(0), '格'(1), ':'(2), ' '(3) -> index 4.
	if res.Matches[0].RuneStart != 4 || res.Matches[0].RuneEnd != 9 {
		t.Fatalf("unexpected rune span for match 0: [%d:%d]", res.Matches[0].RuneStart, res.Matches[0].RuneEnd)
	}
	if res.Matches[0].Groups[0].RuneStart != 5 || res.Matches[0].Groups[0].RuneEnd != 9 {
		t.Fatalf("unexpected rune span for group 1: [%d:%d]", res.Matches[0].Groups[0].RuneStart, res.Matches[0].Groups[0].RuneEnd)
	}
	wantReplaced := "価格: JPY 1200, 割引: JPY 350"
	if res.Replaced != wantReplaced {
		t.Fatalf("unexpected replaced text: got %q, want %q", res.Replaced, wantReplaced)
	}
}

func TestFormatDuration(t *testing.T) {
	if got := FormatDuration(42 * time.Microsecond); got != "42 µs" {
		t.Fatalf("got %q, want 42 µs", got)
	}
	if got := FormatDuration(1500 * time.Microsecond); got != "1.50 ms" {
		t.Fatalf("got %q, want 1.50 ms", got)
	}
}

func TestHeadlessRenderLightAndDark(t *testing.T) {
	const (
		width  = 1280
		height = 820
	)
	w, err := headless.NewWindow(width, height)
	if err != nil {
		t.Skipf("headless window unavailable: %v", err)
	}
	defer w.Release()

	app := NewApp()
	render := func(dark bool) *image.RGBA {
		app.SetDark(dark)
		var ops op.Ops
		gtx := layout.Context{
			Ops:         &ops,
			Now:         time.Now(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(width, height)),
		}
		// Render two frames so stateful text layout settles cleanly.
		app.Layout(gtx)
		ops.Reset()
		app.Layout(gtx)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("headless Frame(dark=%v) failed: %v", dark, err)
		}
		img := image.NewRGBA(image.Rect(0, 0, width, height))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("headless Screenshot(dark=%v) failed: %v", dark, err)
		}
		return img
	}

	lightImg := render(false)
	darkImg := render(true)

	// Verify light and dark images actually differ significantly (background brightness).
	lightBg := lightImg.RGBAAt(10, 10)
	darkBg := darkImg.RGBAAt(10, 10)
	if lightBg.R <= darkBg.R {
		t.Fatalf("expected light theme pixel (%v) to be brighter than dark theme pixel (%v)", lightBg, darkBg)
	}

	// Optionally save screenshots when REGEXLAB_SAVE_SCREENSHOTS is set.
	if outDir := os.Getenv("REGEXLAB_SAVE_SCREENSHOTS"); outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", outDir, err)
		}
		savePNG(t, filepath.Join(outDir, "light.png"), lightImg)
		savePNG(t, filepath.Join(outDir, "dark.png"), darkImg)
	}

	// Also verify Replace tab and invalid-regex error banner render cleanly without panic.
	app.activeTab = tabReplace
	_ = render(false)
	app.patternEd.SetText(`([unclosed`)
	app.recompute()
	if app.result.Err == nil {
		t.Fatalf("expected regex error state")
	}
	_ = render(true)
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
