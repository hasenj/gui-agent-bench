package main

import (
	"regexp"
	"strings"
	"testing"

	. "go.hasen.dev/shirei"
)

func TestPresetsEvaluateCleanly(t *testing.T) {
	presets := Presets()
	if len(presets) < 5 {
		t.Fatalf("expected at least 5 presets, got %d", len(presets))
	}
	if presets[0].ID != "http" {
		t.Fatalf("expected default preset to be http, got %q", presets[0].ID)
	}

	for _, p := range presets {
		res := Evaluate(p.Pattern, p.Flags, p.Sample, p.Replacement)
		if res.Err != "" {
			t.Errorf("preset %q failed to compile: %s", p.ID, res.Err)
			continue
		}
		if len(res.Matches) == 0 {
			t.Errorf("preset %q produced 0 matches", p.ID)
		}
		if res.GroupCount == 0 {
			t.Errorf("preset %q produced 0 capture groups", p.ID)
		}

		// Verify Replaced matches Go stdlib regexp.ReplaceAllString identically.
		re := regexp.MustCompile(p.Flags.Prefix() + p.Pattern)
		want := re.ReplaceAllString(p.Sample, p.Replacement)
		if res.Replaced != want {
			t.Errorf("preset %q replacement mismatch:\ngot:  %q\nwant: %q", p.ID, res.Replaced, want)
		}
	}
}

func TestHTTPAccessLogsPresetDetails(t *testing.T) {
	p := PresetByID("http")
	res := Evaluate(p.Pattern, p.Flags, p.Sample, p.Replacement)
	if res.Err != "" {
		t.Fatalf("unexpected error: %s", res.Err)
	}
	if len(res.Matches) != 6 {
		t.Fatalf("expected 6 HTTP log matches, got %d", len(res.Matches))
	}
	if res.GroupCount != 5 {
		t.Fatalf("expected 5 capture groups, got %d", res.GroupCount)
	}
	wantNames := []string{"ip", "method", "path", "status", "bytes"}
	for i, wn := range wantNames {
		if res.GroupNames[i] != wn {
			t.Errorf("group %d name = %q, want %q", i+1, res.GroupNames[i], wn)
		}
	}
	m0 := res.Matches[0]
	if m0.Groups[0].Text != "192.168.1.42" || m0.Groups[1].Text != "GET" || m0.Groups[3].Text != "200" {
		t.Errorf("unexpected first match groups: %+v", m0.Groups)
	}
	if !strings.Contains(res.Replaced, "[200] GET /api/v2/users?page=1 <- 192.168.1.42 (4812 bytes)") {
		t.Errorf("unexpected replaced output: %s", res.Replaced)
	}
}

func TestFlagsBehavior(t *testing.T) {
	// Case-insensitive flag i
	rNoI := Evaluate(`error`, Flags{}, "ERROR occurred", "ok")
	if len(rNoI.Matches) != 0 {
		t.Fatalf("expected 0 matches without -i, got %d", len(rNoI.Matches))
	}
	rI := Evaluate(`error`, Flags{CaseInsensitive: true}, "ERROR occurred", "ok")
	if len(rI.Matches) != 1 {
		t.Fatalf("expected 1 match with -i, got %d", len(rI.Matches))
	}

	// Multiline flag m
	sample := "alpha\nbeta\ngamma"
	rNoM := Evaluate(`^beta$`, Flags{}, sample, "BETA")
	if len(rNoM.Matches) != 0 {
		t.Fatalf("expected 0 matches without -m, got %d", len(rNoM.Matches))
	}
	rM := Evaluate(`^beta$`, Flags{Multiline: true}, sample, "BETA")
	if len(rM.Matches) != 1 || rM.Replaced != "alpha\nBETA\ngamma" {
		t.Fatalf("unexpected -m result: matches=%d replaced=%q", len(rM.Matches), rM.Replaced)
	}

	// DotAll flag s
	rNoS := Evaluate(`alpha.*gamma`, Flags{}, sample, "ALL")
	if len(rNoS.Matches) != 0 {
		t.Fatalf("expected 0 matches without -s, got %d", len(rNoS.Matches))
	}
	rS := Evaluate(`alpha.*gamma`, Flags{DotAll: true}, sample, "ALL")
	if len(rS.Matches) != 1 || rS.Replaced != "ALL" {
		t.Fatalf("unexpected -s result: matches=%d replaced=%q", len(rS.Matches), rS.Replaced)
	}
}

func TestInvalidRegexDoesNotCrash(t *testing.T) {
	res := Evaluate(`([unclosed`, Flags{}, "hello world", "$1")
	if res.Err == "" {
		t.Fatalf("expected syntax error for invalid regex")
	}
	if len(res.Matches) != 0 {
		t.Fatalf("expected 0 matches on error, got %d", len(res.Matches))
	}
	if res.Replaced != "hello world" {
		t.Fatalf("expected original text preserved on error, got %q", res.Replaced)
	}
}

func TestUTF8RuneOffsets(t *testing.T) {
	sample := "🚀 日本語: foo=bar café=latte"
	res := Evaluate(`(\p{L}+)=(\p{L}+)`, Flags{}, sample, "$2:$1")
	if res.Err != "" {
		t.Fatalf("unexpected error: %s", res.Err)
	}
	if len(res.Matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(res.Matches))
	}
	runes := []rune(sample)
	for _, m := range res.Matches {
		got := string(runes[m.RuneStart:m.RuneEnd])
		if got != m.Text {
			t.Errorf("rune slice %q != match text %q", got, m.Text)
		}
		for _, g := range m.Groups {
			ggot := string(runes[g.RuneStart:g.RuneEnd])
			if ggot != g.Text {
				t.Errorf("group rune slice %q != group text %q", ggot, g.Text)
			}
		}
	}
}

func TestHeadlessRenderLightAndDark(t *testing.T) {
	for _, dark := range []bool{false, true} {
		state := NewAppState()
		state.DarkMode = dark
		img := RenderToImage(1280, 800, state.View)
		if img == nil {
			t.Fatalf("RenderToImage(dark=%v) returned nil", dark)
		}
		b := img.Bounds()
		if b.Dx() <= 0 || b.Dy() <= 0 {
			t.Fatalf("RenderToImage(dark=%v) invalid bounds: %v", dark, b)
		}
	}
}

func TestHeadlessInteractiveFlows(t *testing.T) {
	state := NewAppState()

	driveFrame := func(mouse Vec2, action MouseAction) {
		GetHost().WindowSize = Vec2{1280, 800}
		GetInputState().MousePoint = mouse
		GetFrameInput().Mouse = action
		GetFrameInput().Scroll = Vec2{}
		GetFrameInput().Motion = Vec2{}
		GetFrameInput().Key = 0
		GetFrameInput().Text = ""
		RunFrameFn(func() {
			ModAttrs(func(a *AttrSet) { a.Animations = 0 })
			state.View()
		})
	}

	clickNamed := func(name string) {
		t.Helper()
		driveFrame(Vec2{-1000, -1000}, 0)
		node, ok := QueryContainer(name)
		if !ok {
			t.Fatalf("access node %q not found", name)
		}
		center := Vec2Add(node.Rect.Origin, Vec2{node.Rect.Size[0] / 2, node.Rect.Size[1] / 2})
		driveFrame(center, MouseClick)
		driveFrame(center, MouseRelease)
	}

	// Settle initial frame
	driveFrame(Vec2{-1000, -1000}, 0)
	if len(state.Result.Matches) != 6 {
		t.Fatalf("expected 6 initial matches, got %d", len(state.Result.Matches))
	}

	// Toggle flag 'i' on
	if state.Flags.CaseInsensitive {
		t.Fatalf("expected flag i initially false")
	}
	clickNamed("flag-i")
	if !state.Flags.CaseInsensitive {
		t.Fatalf("expected flag i toggled true after click")
	}

	// Toggle Dark mode on
	if state.DarkMode {
		t.Fatalf("expected DarkMode initially false")
	}
	clickNamed("theme-toggle")
	if !state.DarkMode {
		t.Fatalf("expected DarkMode true after click")
	}

	// Switch to Replace tab
	clickNamed("tab-replace")
	if state.ActiveTab != TabReplace {
		t.Fatalf("expected ActiveTab == TabReplace, got %d", state.ActiveTab)
	}

	// Render Replace tab cleanly & verify invalid regex banner renders without crash
	state.Pattern = "([bad"
	driveFrame(Vec2{-1000, -1000}, 0)
	if state.Result.Err == "" {
		t.Fatalf("expected error after setting invalid pattern")
	}
	if _, ok := QueryContainer("regex-error-banner"); !ok {
		t.Fatalf("expected inline regex-error-banner to render")
	}
}
