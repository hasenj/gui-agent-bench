package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPresetsEvaluateCleanly(t *testing.T) {
	if len(Presets) < 5 {
		t.Fatalf("expected at least 5 presets, got %d", len(Presets))
	}
	if Presets[0].Name != "HTTP Access Logs" {
		t.Fatalf("expected default preset HTTP Access Logs, got %q", Presets[0].Name)
	}
	for _, p := range Presets {
		res := Evaluate(p.Pattern, p.Flags, p.SampleText, p.Replacement)
		if !res.Valid {
			t.Errorf("preset %q failed to compile: %s", p.Name, res.Err)
		}
		if len(res.Matches) == 0 {
			t.Errorf("preset %q produced 0 matches", p.Name)
		}
		if res.GroupCount == 0 {
			t.Errorf("preset %q expected capture groups, got 0", p.Name)
		}
		if res.Replaced == p.SampleText {
			t.Errorf("preset %q replacement did not transform sample text", p.Name)
		}
	}
}

func TestEvaluateFlagsAndInvalidPattern(t *testing.T) {
	// Case-insensitive flag i
	r1 := Evaluate(`hello`, Flags{}, "Hello world", "hi")
	if len(r1.Matches) != 0 {
		t.Fatalf("expected 0 matches without (?i), got %d", len(r1.Matches))
	}
	r2 := Evaluate(`hello`, Flags{CaseInsensitive: true}, "Hello world", "hi")
	if len(r2.Matches) != 1 || r2.Replaced != "hi world" {
		t.Fatalf("expected 1 match and replaced 'hi world', got %d / %q", len(r2.Matches), r2.Replaced)
	}

	// Multiline flag m
	r3 := Evaluate(`^foo`, Flags{}, "bar\nfoo", "baz")
	if len(r3.Matches) != 0 {
		t.Fatalf("expected 0 matches without (?m), got %d", len(r3.Matches))
	}
	r4 := Evaluate(`^foo`, Flags{Multiline: true}, "bar\nfoo", "baz")
	if len(r4.Matches) != 1 || r4.Replaced != "bar\nbaz" {
		t.Fatalf("expected 1 match with (?m), got %d / %q", len(r4.Matches), r4.Replaced)
	}

	// DotAll flag s
	r5 := Evaluate(`a.b`, Flags{}, "a\nb", "X")
	if len(r5.Matches) != 0 {
		t.Fatalf("expected 0 matches without (?s), got %d", len(r5.Matches))
	}
	r6 := Evaluate(`a.b`, Flags{DotAll: true}, "a\nb", "X")
	if len(r6.Matches) != 1 || r6.Replaced != "X" {
		t.Fatalf("expected 1 match with (?s), got %d / %q", len(r6.Matches), r6.Replaced)
	}

	// Invalid regex
	bad := Evaluate(`(?P<unclosed`, Flags{}, "abc", "$1")
	if bad.Valid || bad.Err == "" {
		t.Fatalf("expected invalid regex error, got valid=%v err=%q", bad.Valid, bad.Err)
	}
}

func TestBuildHighlightSegments(t *testing.T) {
	res := Evaluate(`(\w+)=(\d+)`, Flags{}, "a=10\nb=20", "$1:$2")
	if len(res.Matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(res.Matches))
	}
	segs := BuildHighlightSegments("a=10\nb=20", res.Matches, 1)
	var rebuilt strings.Builder
	var sawGroup1, sawGroup2, sawSelected bool
	for _, seg := range segs {
		rebuilt.WriteString(seg.Text)
		if seg.GroupIdx == 1 {
			sawGroup1 = true
		}
		if seg.GroupIdx == 2 {
			sawGroup2 = true
		}
		if seg.Selected {
			sawSelected = true
		}
		if seg.MatchIdx >= 0 && strings.Contains(seg.Text, "\n") {
			t.Errorf("highlight segment should not span newline: %q", seg.Text)
		}
	}
	if rebuilt.String() != "a=10\nb=20" {
		t.Fatalf("rebuilt text mismatch: %q", rebuilt.String())
	}
	if !sawGroup1 || !sawGroup2 || !sawSelected {
		t.Fatalf("missing segment attributes: g1=%v g2=%v sel=%v", sawGroup1, sawGroup2, sawSelected)
	}
}

func TestRegexLabUIWorkflow(t *testing.T) {
	st := newAppState()
	tt := ui.NewTesterWith(regexLabView(st), 1220, 780, ui.TesterOptions{
		Now: time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC),
	})

	// Initial state: HTTP Access Logs loaded with 6 matching lines and 6 capture groups.
	if !tt.HasText("Matches: 6") {
		t.Fatalf("expected initial 'Matches: 6', texts=%v", tt.Texts())
	}
	if !tt.HasText("Groups: 6") {
		t.Fatalf("expected initial 'Groups: 6'")
	}
	if !tt.HasText("Match #1") && !tt.HasText("#1") {
		t.Fatalf("expected match #1 in matches inspector")
	}

	// Verify clicking a match selects it.
	if err := tt.Click("Match #1"); err != nil {
		t.Fatalf("click Match #1: %v", err)
	}
	if st.selectedMatch.Peek() != 0 {
		t.Fatalf("expected selectedMatch 0 after clicking Match #1, got %d", st.selectedMatch.Peek())
	}
	if !tt.HasText("Selected #1") {
		t.Fatalf("expected status bar to show Selected #1")
	}

	// Verify invalid regex displays inline error banner without crashing.
	st.pattern.Set(`[unclosed`)
	tt.Frame()
	if !tt.HasText("Invalid regex") || !tt.HasText("ERROR") {
		t.Fatalf("expected inline error banner on invalid regex")
	}

	// Restore valid regex with flag toggle test.
	st.pattern.Set(`alice`)
	st.flagI.Set(false)
	tt.Frame()
	if !tt.HasText("Matches: 1") {
		t.Fatalf("expected 1 match for 'alice'")
	}
	st.pattern.Set(`ALICE`)
	tt.Frame()
	if !tt.HasText("Matches: 0") {
		t.Fatalf("expected 0 matches for 'ALICE' without flag i")
	}
	if err := tt.Click("Flag i"); err != nil {
		t.Fatalf("click Flag i: %v", err)
	}
	if !tt.HasText("Matches: 1") {
		t.Fatalf("expected 1 match for 'ALICE' after toggling Flag i")
	}

	// Switch to Replace tab and test live replacement + Copy Result.
	st.applyPreset("HTTP Access Logs")
	tt.Frame()
	if err := tt.Click("Replace"); err != nil {
		t.Fatalf("click Replace tab: %v", err)
	}
	if !tt.HasText("[200] GET /api/v2/users?limit=25 (4821 B) <- 192.168.1.42") {
		// Check substring in texts
		found := false
		for _, s := range tt.Texts() {
			if strings.Contains(s, "[200] GET /api/v2/users?limit=25 (4821 B) <- 192.168.1.42") {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected live replaced output in Replace tab")
		}
	}
	if err := tt.Click("Copy Result"); err != nil {
		t.Fatalf("click Copy Result: %v", err)
	}
	clip := tt.Clipboard()
	if !strings.Contains(clip, "[200] GET /api/v2/users?limit=25 (4821 B) <- 192.168.1.42") {
		t.Fatalf("unexpected clipboard content: %q", clip)
	}

	// Toggle Dark / Light theme button.
	if err := tt.Click("Toggle Theme"); err != nil {
		t.Fatalf("click Toggle Theme: %v", err)
	}
	if !tt.HasText("Light Mode") {
		t.Fatalf("expected button label 'Light Mode' after switching to dark theme")
	}
	if err := tt.Click("Toggle Theme"); err != nil {
		t.Fatalf("click Toggle Theme again: %v", err)
	}
	if !tt.HasText("Dark Mode") {
		t.Fatalf("expected button label 'Dark Mode' after switching back to light theme")
	}

	// Verify zero untracked signal reads and zero disposed memos.
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if dm := tt.DisposedMemos(); len(dm) > 0 {
		t.Errorf("disposed memos: %v", dm)
	}
}

func TestCaptureScreenshots(t *testing.T) {
	if os.Getenv("REGEXLAB_CAPTURE_SCREENSHOTS") == "" {
		t.Skip("set REGEXLAB_CAPTURE_SCREENSHOTS=1 to capture screenshots")
	}
	outDir := filepath.Join("..", "..", "..", "screenshots", "mygo", "regexlab")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir screenshots: %v", err)
	}

	capture := func(filename string, dark bool) {
		st := newAppState()
		st.selectedMatch.Set(0)
		tt := ui.NewTesterWith(regexLabView(st), 1240, 800, ui.TesterOptions{
			Dark: dark,
			Now:  time.Date(2026, 12, 26, 8, 15, 0, 0, time.UTC),
		})
		tt.SetScale(2)
		tt.Frame()

		img := tt.Image()
		path := filepath.Join(outDir, filename)
		f, err := os.Create(path)
		if err != nil {
			t.Fatalf("create %s: %v", path, err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("encode %s: %v", path, err)
		}
	}

	capture("light.png", false)
	capture("dark.png", true)
}
