package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

func TestPresetsEvaluateCleanly(t *testing.T) {
	if len(Presets) < 5 {
		t.Fatalf("expected at least 5 presets, got %d", len(Presets))
	}
	if Presets[0].Name != "HTTP Access Logs" {
		t.Fatalf("expected first preset to be HTTP Access Logs, got %q", Presets[0].Name)
	}

	for _, p := range Presets {
		res := Evaluate(p.Pattern, p.Flags, p.Sample, p.ReplaceTemplate)
		if !res.Valid {
			t.Errorf("preset %q failed to compile: %s", p.Name, res.Error)
		}
		if len(res.Matches) == 0 {
			t.Errorf("preset %q produced 0 matches", p.Name)
		}
		if res.GroupCount == 0 {
			t.Errorf("preset %q produced 0 capture groups", p.Name)
		}
		if res.Replaced == "" || res.Replaced == p.Sample {
			t.Errorf("preset %q replacement did not transform sample text", p.Name)
		}
	}
}

func TestFlagsBehavior(t *testing.T) {
	// Case-insensitive flag (?i)
	resSensitive := Evaluate("error", Flags{}, "ERROR occurred", "ok")
	if len(resSensitive.Matches) != 0 {
		t.Fatalf("expected 0 matches without i flag, got %d", len(resSensitive.Matches))
	}
	resInsensitive := Evaluate("error", Flags{CaseInsensitive: true}, "ERROR occurred", "ok")
	if len(resInsensitive.Matches) != 1 {
		t.Fatalf("expected 1 match with i flag, got %d", len(resInsensitive.Matches))
	}

	// Multiline flag (?m)
	resNoM := Evaluate(`^line\d`, Flags{}, "line1\nline2", "x")
	if len(resNoM.Matches) != 1 {
		t.Fatalf("expected 1 match without m flag, got %d", len(resNoM.Matches))
	}
	resM := Evaluate(`^line\d`, Flags{Multiline: true}, "line1\nline2", "x")
	if len(resM.Matches) != 2 {
		t.Fatalf("expected 2 matches with m flag, got %d", len(resM.Matches))
	}

	// Dot matches newline (?s)
	resNoS := Evaluate(`start.+end`, Flags{}, "start\nend", "x")
	if len(resNoS.Matches) != 0 {
		t.Fatalf("expected 0 matches without s flag, got %d", len(resNoS.Matches))
	}
	resS := Evaluate(`start.+end`, Flags{DotMatchesNewline: true}, "start\nend", "x")
	if len(resS.Matches) != 1 {
		t.Fatalf("expected 1 match with s flag, got %d", len(resS.Matches))
	}
}

func TestInvalidRegexDoesNotCrash(t *testing.T) {
	res := Evaluate(`(?P<unclosed`, Flags{Multiline: true}, "hello world", "$1")
	if res.Valid {
		t.Fatalf("expected invalid regex result")
	}
	if res.Error == "" {
		t.Fatalf("expected non-empty error message")
	}
	if res.Replaced != "hello world" {
		t.Fatalf("expected original sample preserved on invalid regex, got %q", res.Replaced)
	}
}

func TestReplacementAndUTF8Offsets(t *testing.T) {
	sample := "café=42 naïve=99"
	res := Evaluate(`([\p{L}]+)=(\d+)`, Flags{}, sample, `$1:$2`)
	if !res.Valid || len(res.Matches) != 2 {
		t.Fatalf("expected 2 matches, got valid=%v count=%d", res.Valid, len(res.Matches))
	}
	if res.Replaced != "café:42 naïve:99" {
		t.Fatalf("unexpected replaced output: %q", res.Replaced)
	}
	if res.Matches[0].RuneStart != 0 || res.Matches[0].RuneEnd != 7 {
		t.Fatalf("unexpected rune span for first match: [%d:%d]", res.Matches[0].RuneStart, res.Matches[0].RuneEnd)
	}
	if res.Matches[1].Groups[0].Text != "naïve" || res.Matches[1].Groups[1].Text != "99" {
		t.Fatalf("unexpected capture groups: %+v", res.Matches[1].Groups)
	}
}

func TestUIBuildLiveUpdatesAndHeadlessRender(t *testing.T) {
	lab := NewRegexLabApp(nil)

	// Default preset on launch should be HTTP Access Logs with 6 log matches and 7 capture groups.
	if got := lab.statusMatches.Get(); got != "6 matches" {
		t.Fatalf("expected '6 matches' on launch, got %q", got)
	}
	if got := lab.statusGroups.Get(); got != "7 groups" {
		t.Fatalf("expected '7 groups' on launch, got %q", got)
	}
	if !strings.Contains(lab.replacedOutput.Get(), "[200] GET /api/v2/orders?limit=25 (4821 B) <- 192.168.1.42 (alice)") {
		t.Fatalf("unexpected initial replaced output: %q", lab.replacedOutput.Get())
	}

	// Build FluidUI tree and verify headless layout + software render in light and dark themes.
	fam, ok := skins.Lookup(skins.Borealis)
	if !ok {
		t.Fatalf("borealis skin not found")
	}

	renderTheme := func(dark bool, outPath string) {
		lab.SetDarkMode(dark)
		theme := fam.Light
		if dark {
			theme = fam.Dark
		}
		ui := fluidui.NewUI()
		ui.SetSkin(fam.Skin)
		r, err := fluidui.NewRenderer(1280*2, 820*2, 2, theme)
		if err != nil {
			t.Fatalf("NewRenderer failed: %v", err)
		}
		defer r.Close()
		r.Clear()
		ui.SetRendererMeasurer(r)
		if err := ui.AddTree(lab.Build()); err != nil {
			t.Fatalf("AddTree failed: %v", err)
		}
		if err := ui.Layout(fluidui.Rect{W: 1280, H: 820}); err != nil {
			t.Fatalf("Layout failed: %v", err)
		}
		ui.Draw(r)
		img := r.Image()
		if img == nil || img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
			t.Fatalf("rendered image is empty")
		}
		if outPath != "" {
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				t.Fatalf("MkdirAll failed: %v", err)
			}
			f, err := os.Create(outPath)
			if err != nil {
				t.Fatalf("Create %s failed: %v", outPath, err)
			}
			defer f.Close()
			if err := png.Encode(f, img); err != nil {
				t.Fatalf("png.Encode failed: %v", err)
			}
		}
	}

	captureDir := os.Getenv("REGEXLAB_CAPTURE_DIR")
	lightOut, darkOut := "", ""
	if captureDir != "" {
		lightOut = filepath.Join(captureDir, "light.png")
		darkOut = filepath.Join(captureDir, "dark.png")
	}
	renderTheme(false, lightOut)
	renderTheme(true, darkOut)

	// Verify live reactive updates on preset switch, invalid regex, and replacement change.
	lab.ApplyPreset("emails")
	if got := lab.statusMatches.Get(); got != "4 matches" {
		t.Fatalf("expected '4 matches' for emails preset, got %q", got)
	}
	lab.pattern.Set("[unterminated")
	if !lab.hasError.Get() {
		t.Fatalf("expected error banner visible for invalid pattern")
	}
	lab.ApplyPreset("key-value")
	if lab.hasError.Get() {
		t.Fatalf("expected error cleared after valid preset")
	}
	if !strings.Contains(lab.replacedOutput.Get(), `"service": "billing"`) {
		t.Fatalf("unexpected key-value replace output: %q", lab.replacedOutput.Get())
	}
}
