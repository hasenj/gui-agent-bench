package main

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// RegexLabApp manages the reactive state, UI tree, and theme switching for regexlab.
type RegexLabApp struct {
	wailsApp *application.App
	view     *window.View
	family   skins.Family

	// Reactive input state
	presetID        *fluidui.Property[string]
	pattern         *fluidui.Property[string]
	flagI           *fluidui.Property[bool]
	flagM           *fluidui.Property[bool]
	flagS           *fluidui.Property[bool]
	sampleText      *fluidui.Property[string]
	replaceTemplate *fluidui.Property[string]
	activeTab       *fluidui.Property[string]
	darkMode        *fluidui.Property[bool]

	// Reactive output state
	hasError          *fluidui.Property[bool]
	errorText         *fluidui.Property[string]
	matches           *fluidui.Property[[]Match]
	selectedMatch     *fluidui.Property[Match]
	selectedGroups    *fluidui.Property[[]GroupMatch]
	selectedHeader    *fluidui.Property[string]
	selectedMatchText *fluidui.Property[string]
	replacedOutput    *fluidui.Property[string]

	// Summary & toolbar display state
	statusMatches   *fluidui.Property[string]
	statusGroups    *fluidui.Property[string]
	statusTime      *fluidui.Property[string]
	statusFlags     *fluidui.Property[string]
	statusSelected  *fluidui.Property[string]
	sampleStats     *fluidui.Property[string]
	themeButtonText *fluidui.Property[string]
	copyButtonText  *fluidui.Property[string]

	// Retained widget references
	preview         *HighlightPreview
	previewWidget   *fluidui.Widget
	legendWidget    *fluidui.Widget
	sampleWidget    *fluidui.Widget
	patternWidget   *fluidui.Widget
	replaceTextView *fluidui.TextView
	toaster         *fluidui.Toaster

	lastResult    EvalResult
	applyingBatch bool
}

// NewRegexLabApp creates a new RegexLabApp initialized with the HTTP Access Logs preset.
func NewRegexLabApp(wailsApp *application.App) *RegexLabApp {
	fam, ok := skins.Lookup(skins.Borealis)
	if !ok {
		fam = skins.Family{
			Name:  skins.Borealis,
			Light: fluidui.NeutralLight(),
			Dark:  fluidui.NeutralDark(),
		}
	}

	initial := Presets[0]
	a := &RegexLabApp{
		wailsApp: wailsApp,
		family:   fam,

		presetID:        fluidui.NewProperty(initial.ID),
		pattern:         fluidui.NewProperty(initial.Pattern),
		flagI:           fluidui.NewProperty(initial.Flags.CaseInsensitive),
		flagM:           fluidui.NewProperty(initial.Flags.Multiline),
		flagS:           fluidui.NewProperty(initial.Flags.DotMatchesNewline),
		sampleText:      fluidui.NewProperty(initial.Sample),
		replaceTemplate: fluidui.NewProperty(initial.ReplaceTemplate),
		activeTab:       fluidui.NewProperty("matches"),
		darkMode:        fluidui.NewProperty(false),

		hasError:          fluidui.NewProperty(false),
		errorText:         fluidui.NewProperty(""),
		matches:           fluidui.NewProperty([]Match(nil)),
		selectedMatch:     fluidui.NewProperty(Match{}),
		selectedGroups:    fluidui.NewProperty([]GroupMatch(nil)),
		selectedHeader:    fluidui.NewProperty("No match selected"),
		selectedMatchText: fluidui.NewProperty(""),
		replacedOutput:    fluidui.NewProperty(""),

		statusMatches:   fluidui.NewProperty("0 matches"),
		statusGroups:    fluidui.NewProperty("0 groups"),
		statusTime:      fluidui.NewProperty("0 µs"),
		statusFlags:     fluidui.NewProperty("Flags: m"),
		statusSelected:  fluidui.NewProperty("No selection"),
		sampleStats:     fluidui.NewProperty(""),
		themeButtonText: fluidui.NewProperty("Dark Mode"),
		copyButtonText:  fluidui.NewProperty("Copy Result"),
	}

	a.preview = NewHighlightPreview(func(matchIndex int) {
		a.SelectMatchByIndex(matchIndex)
	})

	a.wireWatchers()
	a.Recompute()
	return a
}

// AttachView binds the FluidUI window.View so the Light/Dark toggle controls the active theme.
func (a *RegexLabApp) AttachView(v *window.View) {
	a.view = v
	// Keep theme under explicit user control via the toolbar toggle.
	v.OnSystemPreferences = func(fluidui.SystemPreferences) {}
	if a.darkMode.Get() {
		v.Theme = a.family.Dark
	} else {
		v.Theme = a.family.Light
	}
}

func (a *RegexLabApp) wireWatchers() {
	recompute := func() {
		if a.applyingBatch {
			return
		}
		a.Recompute()
	}

	a.pattern.Watch(func(string) { recompute() })
	a.flagI.Watch(func(bool) { recompute() })
	a.flagM.Watch(func(bool) { recompute() })
	a.flagS.Watch(func(bool) { recompute() })
	a.sampleText.Watch(func(string) { recompute() })
	a.replaceTemplate.Watch(func(string) {
		if !a.applyingBatch {
			a.copyButtonText.Set("Copy Result")
			a.Recompute()
		}
	})

	a.presetID.Watch(func(id string) {
		if a.applyingBatch {
			return
		}
		a.ApplyPreset(id)
	})

	a.selectedMatch.Watch(func(m Match) {
		a.syncSelectionUI(m)
	})
}

// ApplyPreset loads a built-in preset's pattern, flags, sample text, and replacement template.
func (a *RegexLabApp) ApplyPreset(id string) {
	p := PresetByID(id)
	a.applyingBatch = true
	a.presetID.Set(p.ID)
	a.pattern.Set(p.Pattern)
	a.flagI.Set(p.Flags.CaseInsensitive)
	a.flagM.Set(p.Flags.Multiline)
	a.flagS.Set(p.Flags.DotMatchesNewline)
	a.sampleText.Set(p.Sample)
	a.replaceTemplate.Set(p.ReplaceTemplate)
	a.copyButtonText.Set("Copy Result")
	a.applyingBatch = false
	a.Recompute()
}

// ToggleDarkMode flips between Light and Dark themes.
func (a *RegexLabApp) ToggleDarkMode() {
	a.SetDarkMode(!a.darkMode.Get())
}

// SetDarkMode switches the active theme explicitly.
func (a *RegexLabApp) SetDarkMode(dark bool) {
	a.darkMode.Set(dark)
	if dark {
		a.themeButtonText.Set("Light Mode")
	} else {
		a.themeButtonText.Set("Dark Mode")
	}
	if a.view != nil {
		if dark {
			a.view.ShowTheme(a.family.Dark)
		} else {
			a.view.ShowTheme(a.family.Light)
		}
		a.view.Invalidate()
	}
}

// SelectMatchByIndex selects a 1-based match index and syncs the preview and inspector.
func (a *RegexLabApp) SelectMatchByIndex(matchIndex int) {
	for _, m := range a.lastResult.Matches {
		if m.Index == matchIndex {
			a.selectedMatch.Set(m)
			return
		}
	}
}

// Recompute evaluates the current pattern, flags, sample text, and replacement template.
func (a *RegexLabApp) Recompute() {
	flags := Flags{
		CaseInsensitive:   a.flagI.Get(),
		Multiline:         a.flagM.Get(),
		DotMatchesNewline: a.flagS.Get(),
	}
	sample := a.sampleText.Get()
	res := Evaluate(a.pattern.Get(), flags, sample, a.replaceTemplate.Get())
	a.lastResult = res

	// Sample text line/char metrics
	lineCount := strings.Count(sample, "\n") + 1
	if sample == "" {
		lineCount = 0
	}
	a.sampleStats.Set(fmt.Sprintf("%d lines · %d chars", lineCount, len(sample)))

	// Validation & error banner
	a.hasError.Set(!res.Valid)
	if !res.Valid {
		a.errorText.Set("Invalid regex: " + res.Error)
	} else {
		a.errorText.Set("")
	}
	if a.patternWidget != nil {
		a.patternWidget.Invalid = !res.Valid
	}

	// Update matches list & preserve or default selection
	a.matches.Set(res.Matches)
	prevIdx := a.selectedMatch.Get().Index
	var nextSel Match
	if len(res.Matches) > 0 {
		nextSel = res.Matches[0]
		for _, m := range res.Matches {
			if m.Index == prevIdx {
				nextSel = m
				break
			}
		}
	}
	a.selectedMatch.Set(nextSel)
	a.syncSelectionUI(nextSel)

	// Sync HighlightPreview and textarea highlights
	a.preview.SetState(sample, res.Matches, res.GroupNames, nextSel.Index)
	a.syncSampleHighlights(res.Matches, nextSel.Index)

	// Sync replacement output
	a.replacedOutput.Set(res.Replaced)
	if a.replaceTextView != nil {
		_ = a.replaceTextView.SetText(res.Replaced)
	}

	// Summary status bar
	matchWord := "matches"
	if len(res.Matches) == 1 {
		matchWord = "match"
	}
	groupWord := "groups"
	if res.GroupCount == 1 {
		groupWord = "group"
	}
	a.statusMatches.Set(fmt.Sprintf("%d %s", len(res.Matches), matchWord))
	a.statusGroups.Set(fmt.Sprintf("%d %s", res.GroupCount, groupWord))
	a.statusTime.Set(FormatDuration(res.Duration))
	a.statusFlags.Set("Flags: " + flags.Label())

	if a.view != nil {
		a.view.Invalidate()
	}
}

func (a *RegexLabApp) syncSelectionUI(m Match) {
	a.preview.SetSelectedIndex(m.Index)
	a.syncSampleHighlights(a.lastResult.Matches, m.Index)
	if m.Index <= 0 {
		a.selectedHeader.Set("No match selected")
		a.selectedMatchText.Set("Click any match above or in the highlighted preview to inspect capture groups.")
		a.selectedGroups.Set(nil)
		a.statusSelected.Set("No selection")
	} else {
		a.selectedHeader.Set(fmt.Sprintf("Match #%d   [%d:%d]   (%d chars)", m.Index, m.Start, m.End, m.RuneEnd-m.RuneStart))
		a.selectedMatchText.Set(singleLinePreview(m.Text, 120))
		a.selectedGroups.Set(m.Groups)
		a.statusSelected.Set(fmt.Sprintf("Selected: #%d [%d:%d]", m.Index, m.Start, m.End))
	}
	if a.view != nil {
		a.view.Invalidate()
	}
}

func (a *RegexLabApp) syncSampleHighlights(matches []Match, selectedIdx int) {
	if a.sampleWidget == nil {
		return
	}
	hl := make([]fluidui.TextHighlight, 0, len(matches))
	for _, m := range matches {
		if m.RuneEnd > m.RuneStart {
			hl = append(hl, fluidui.TextHighlight{
				Start:  m.RuneStart,
				End:    m.RuneEnd,
				Strong: m.Index == selectedIdx,
			})
		}
	}
	a.sampleWidget.TextHighlights = hl
}

// CopyReplaced copies the live replaced output to the system clipboard.
func (a *RegexLabApp) CopyReplaced() {
	out := a.replacedOutput.Get()
	copied := false
	if a.wailsApp != nil && a.wailsApp.Clipboard != nil {
		copied = a.wailsApp.Clipboard.SetText(out)
	}
	if !copied && a.view != nil && a.view.UI != nil && a.view.UI.Clipboard != nil {
		copied = a.view.UI.Clipboard.WriteText(out) == nil
	}
	a.copyButtonText.Set("Copied!")
	if a.toaster != nil {
		title := "Copied replaced output"
		desc := fmt.Sprintf("%d characters copied to clipboard.", len(out))
		if !copied {
			desc = "Output ready (" + fmt.Sprintf("%d chars", len(out)) + ")."
		}
		a.toaster.Add(fluidui.ToastOptions{
			Title:       title,
			Description: desc,
		})
	}
}

// Build constructs the complete FluidUI element tree for regexlab.
func (a *RegexLabApp) Build() fluidui.Element {
	presetOptions := make([]fluidui.SelectOption, len(Presets))
	for i, p := range Presets {
		presetOptions[i] = fluidui.SelectOption{Value: p.ID, Label: p.Name}
	}

	// 1. Top Application Header & Toolbar
	header := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("regexlab").
				WithFontFamily(fluidui.MonospaceFont).
				FontSize(16).
				Weight(700),
			fluidui.NewBadge("RE2", fluidui.Secondary).Small(),
		).Align(fluidui.AlignCenter).Gap(8),
		fluidui.FlexRow(
			fluidui.Text("Preset").FontSize(12).Muted(),
			fluidui.NewSelect(fluidui.SelectProps{
				Value:       a.presetID.Get(),
				Placeholder: "Choose preset",
				Options:     presetOptions,
			}).ID("preset-select").BindValue(a.presetID).Width(fluidui.Px(190)),
		).Align(fluidui.AlignCenter).Gap(8),
		fluidui.FlexRow().Grow(1),
		fluidui.Button("Dark Mode").
			ID("theme-toggle").
			Variant(fluidui.Outline).
			Small().
			BindText(a.themeButtonText).
			OnClick(a.ToggleDarkMode),
	).
		Align(fluidui.AlignCenter).
		Gap(16).
		Padding(10, 16, 10, 16).
		WithSurface(fluidui.SurfaceStyle{
			Fill:        fluidui.Paint{Theme: fluidui.ColorCard},
			Border:      fluidui.Paint{Theme: fluidui.ColorBorder},
			BorderWidth: 1,
		})

	// 2. Pattern & Flags Bar + Inline Validation Banner
	patternInput := fluidui.NewInput(fluidui.InputProps{
		Value:       a.pattern.Get(),
		Placeholder: "Enter regular expression pattern...",
	}).
		ID("pattern-input").
		WithFontFamily(fluidui.MonospaceFont).
		BindValue(a.pattern).
		Grow(1)
	a.patternWidget = patternInput.Widget

	flagsGroup := fluidui.FlexRow(
		fluidui.NewToggle("i", fluidui.ToggleProps{
			Pressed: a.flagI.Get(),
			Variant: fluidui.Outline,
		}).ID("flag-i").
			WithFontFamily(fluidui.MonospaceFont).
			BindChecked(a.flagI).
			Width(fluidui.Px(34)).
			WithTooltip("Case-insensitive (?i)"),
		fluidui.NewToggle("m", fluidui.ToggleProps{
			Pressed: a.flagM.Get(),
			Variant: fluidui.Outline,
		}).ID("flag-m").
			WithFontFamily(fluidui.MonospaceFont).
			BindChecked(a.flagM).
			Width(fluidui.Px(34)).
			WithTooltip("Multiline ^ and $ match line boundaries (?m)"),
		fluidui.NewToggle("s", fluidui.ToggleProps{
			Pressed: a.flagS.Get(),
			Variant: fluidui.Outline,
		}).ID("flag-s").
			WithFontFamily(fluidui.MonospaceFont).
			BindChecked(a.flagS).
			Width(fluidui.Px(34)).
			WithTooltip("Dot matches newline (?s)"),
	).Align(fluidui.AlignCenter).Gap(4)

	errorBanner := fluidui.FlexRow(
		fluidui.NewBadge("ERROR", fluidui.Destructive).Small(),
		fluidui.Text("").
			ID("regex-error-text").
			WithFontFamily(fluidui.MonospaceFont).
			FontSize(12).
			Tone(fluidui.ToneDestructive).
			BindText(a.errorText).
			Grow(1),
	).
		ID("regex-error-banner").
		Align(fluidui.AlignCenter).
		Gap(10).
		Padding(8, 12, 8, 12).
		BindVisible(a.hasError).
		WithSurface(fluidui.SurfaceStyle{
			Radius:      6,
			Fill:        fluidui.Paint{Theme: fluidui.ColorMuted},
			Border:      fluidui.Paint{Theme: fluidui.ColorDestructive},
			BorderWidth: 1,
		})

	patternBar := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("/").
				WithFontFamily(fluidui.MonospaceFont).
				FontSize(16).
				Weight(700).
				Muted(),
			patternInput,
			fluidui.Text("/").
				WithFontFamily(fluidui.MonospaceFont).
				FontSize(16).
				Weight(700).
				Muted(),
			flagsGroup,
		).Align(fluidui.AlignCenter).Gap(8),
		errorBanner,
	).
		Gap(8).
		Padding(10, 16, 10, 16).
		WithSurface(fluidui.SurfaceStyle{
			Fill:        fluidui.Paint{Theme: fluidui.ColorBackground},
			Border:      fluidui.Paint{Theme: fluidui.ColorBorder},
			BorderWidth: 1,
		})

	// 3. Left Pane: Sample Text Input + Highlighted Preview
	sampleArea := fluidui.NewTextarea(fluidui.TextareaProps{
		Value:       a.sampleText.Get(),
		Placeholder: "Paste or type sample text and log lines to test...",
		LineNumbers: true,
	}).
		ID("sample-textarea").
		WithFontFamily(fluidui.MonospaceFont).
		BindValue(a.sampleText).
		Grow(1)
	a.sampleWidget = sampleArea.Widget
	a.syncSampleHighlights(a.lastResult.Matches, a.selectedMatch.Get().Index)

	sampleSection := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("SAMPLE TEXT").FontSize(11).Weight(600).Muted(),
			fluidui.FlexRow().Grow(1),
			fluidui.Text("").FontSize(11).Muted().WithFontFamily(fluidui.MonospaceFont).BindText(a.sampleStats),
			fluidui.Button("Clear").
				ID("clear-sample").
				Variant(fluidui.Outline).
				Small().
				OnClick(func() { a.sampleText.Set("") }),
		).Align(fluidui.AlignCenter).Gap(8),
		sampleArea,
	).Gap(6).Grow(1).MinHeight(fluidui.Px(160))

	legendEl := fluidui.NewCustom(a.preview.PaintLegend).
		ID("group-legend").
		Height(fluidui.Px(22)).
		Grow(1)
	a.legendWidget = legendEl.Widget

	previewEl := fluidui.NewCustom(a.preview.Paint).
		ID("highlight-preview").
		WithBeforeLayout(func(_ *fluidui.UI, w *fluidui.Widget) {
			cw, ch := a.preview.ContentSize()
			if w.Flex == nil {
				w.Flex = &fluidui.FlexStyle{}
			}
			w.Flex.MinWidth = fluidui.Px(cw)
			w.Flex.MinHeight = fluidui.Px(ch)
			w.Flex.Width = fluidui.Px(cw)
			w.Flex.Height = fluidui.Px(ch)
		})
	previewEl.Widget.OnPointer = a.preview.HandlePointer
	previewEl.Widget.PaintKey = func() uint64 {
		return a.preview.PaintKey(a.darkMode.Get())
	}
	a.previewWidget = previewEl.Widget

	previewScroll := fluidui.ScrollArea(
		fluidui.FlexColumn(previewEl),
	).
		ID("preview-scroll").
		Grow(1).
		WithSurface(fluidui.SurfaceStyle{
			Radius:      8,
			Fill:        fluidui.Paint{Theme: fluidui.ColorCard},
			Border:      fluidui.Paint{Theme: fluidui.ColorBorder},
			BorderWidth: 1,
		})

	previewSection := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("HIGHLIGHTED PREVIEW").FontSize(11).Weight(600).Muted(),
			legendEl,
		).Align(fluidui.AlignCenter).Gap(10),
		previewScroll,
	).Gap(6).Grow(1).MinHeight(fluidui.Px(180))

	leftPane := fluidui.FlexColumn(
		sampleSection,
		previewSection,
	).ID("left-pane").Gap(12).Padding(12, 12, 12, 16).Fill()

	// 4. Right Pane: Tabbed Inspector (Matches | Replace)
	matchList := fluidui.List(a.matches, func(m Match) fluidui.Element {
		groupChips := formatGroupsSummary(m.Groups)
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.NewBadge(fmt.Sprintf("#%d", m.Index), fluidui.Secondary).Small(),
				fluidui.Text(fmt.Sprintf("[%d:%d]", m.Start, m.End)).
					WithFontFamily(fluidui.MonospaceFont).
					FontSize(11).
					Muted().
					Width(fluidui.Px(74)),
				fluidui.Text(singleLinePreview(m.Text, 64)).
					WithFontFamily(fluidui.MonospaceFont).
					FontSize(12).
					Weight(500).
					Truncate().
					Grow(1),
			).Align(fluidui.AlignCenter).Gap(8),
			fluidui.Text(groupChips).
				WithFontFamily(fluidui.MonospaceFont).
				FontSize(11).
				Muted().
				Truncate(),
		).Gap(4).Padding(6, 10, 6, 10)
	}).
		ID("matches-list").
		Key(func(m Match) string {
			return fmt.Sprintf("%d:%d:%d", m.Index, m.Start, m.End)
		}).
		Select(a.selectedMatch).
		Grow(1)

	groupDetailList := fluidui.List(a.selectedGroups, func(g GroupMatch) fluidui.Element {
		spanText := "unmatched"
		valText := "—"
		if g.Matched {
			spanText = fmt.Sprintf("[%d:%d]", g.Start, g.End)
			valText = singleLinePreview(g.Text, 72)
		}
		return fluidui.FlexRow(
			fluidui.Text(g.DisplayLabel()).
				WithFontFamily(fluidui.MonospaceFont).
				FontSize(11.5).
				Weight(600).
				Width(fluidui.Px(110)).
				Truncate(),
			fluidui.Text(spanText).
				WithFontFamily(fluidui.MonospaceFont).
				FontSize(11).
				Muted().
				Width(fluidui.Px(72)),
			fluidui.Text(valText).
				WithFontFamily(fluidui.MonospaceFont).
				FontSize(11.5).
				Truncate().
				Grow(1),
		).Align(fluidui.AlignCenter).Gap(8).Padding(4, 8, 4, 8)
	}).
		ID("selected-groups-list").
		Key(func(g GroupMatch) string {
			return fmt.Sprintf("%d:%d:%d:%v", g.Index, g.Start, g.End, g.Matched)
		}).
		Grow(1)

	selectedInspector := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("CAPTURE GROUPS").FontSize(11).Weight(600).Muted(),
			fluidui.FlexRow().Grow(1),
			fluidui.Text("").
				WithFontFamily(fluidui.MonospaceFont).
				FontSize(11).
				Muted().
				BindText(a.selectedHeader),
		).Align(fluidui.AlignCenter).Gap(8),
		fluidui.Text("").
			WithFontFamily(fluidui.MonospaceFont).
			FontSize(11.5).
			Truncate().
			BindText(a.selectedMatchText),
		groupDetailList,
	).
		Gap(6).
		Padding(10, 12, 10, 12).
		Height(fluidui.Px(210)).
		WithSurface(fluidui.SurfaceStyle{
			Radius:      8,
			Fill:        fluidui.Paint{Theme: fluidui.ColorCard},
			Border:      fluidui.Paint{Theme: fluidui.ColorBorder},
			BorderWidth: 1,
		})

	matchesTabContent := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("#").FontSize(11).Weight(600).Muted().Width(fluidui.Px(32)),
			fluidui.Text("SPAN").FontSize(11).Weight(600).Muted().Width(fluidui.Px(74)),
			fluidui.Text("MATCH & CAPTURE GROUPS").FontSize(11).Weight(600).Muted().Grow(1),
		).Align(fluidui.AlignCenter).Gap(8).Padding(2, 10, 2, 10),
		fluidui.FlexColumn(matchList).
			Grow(1).
			WithSurface(fluidui.SurfaceStyle{
				Radius:      8,
				Fill:        fluidui.Paint{Theme: fluidui.ColorCard},
				Border:      fluidui.Paint{Theme: fluidui.ColorBorder},
				BorderWidth: 1,
			}),
		selectedInspector,
	).Gap(10).Padding(10, 0, 0, 0).Fill()

	replaceInput := fluidui.NewInput(fluidui.InputProps{
		Value:       a.replaceTemplate.Get(),
		Placeholder: "Replacement template (e.g. $1, $2, ${name})...",
	}).
		ID("replace-input").
		WithFontFamily(fluidui.MonospaceFont).
		BindValue(a.replaceTemplate).
		Fluid()

	replacePreview := fluidui.NewTextView(fluidui.TextViewOptions{
		ID:          "replace-output",
		Text:        a.replacedOutput.Get(),
		LineNumbers: true,
	}).
		Into(&a.replaceTextView).
		BindText(a.replacedOutput).
		Grow(1)

	replaceTabContent := fluidui.FlexColumn(
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Text("REPLACEMENT TEMPLATE").FontSize(11).Weight(600).Muted(),
				fluidui.FlexRow().Grow(1),
				fluidui.Text("Supports $0, $1, $2, ${name}, $$").
					WithFontFamily(fluidui.MonospaceFont).
					FontSize(11).
					Muted(),
			).Align(fluidui.AlignCenter),
			replaceInput,
		).Gap(6),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Text("REPLACED OUTPUT").FontSize(11).Weight(600).Muted(),
				fluidui.FlexRow().Grow(1),
				fluidui.Button("Copy Result").
					ID("copy-replace-btn").
					Variant(fluidui.Default).
					Small().
					BindText(a.copyButtonText).
					OnClick(a.CopyReplaced),
			).Align(fluidui.AlignCenter),
			fluidui.FlexColumn(replacePreview).
				Grow(1).
				WithSurface(fluidui.SurfaceStyle{
					Radius:      8,
					Fill:        fluidui.Paint{Theme: fluidui.ColorCard},
					Border:      fluidui.Paint{Theme: fluidui.ColorBorder},
					BorderWidth: 1,
				}),
		).Gap(6).Grow(1),
	).Gap(12).Padding(10, 0, 0, 0).Fill()

	inspectorTabs := fluidui.Tabs().
		ID("inspector-tabs").
		Value("matches").
		BindValue(a.activeTab).
		Tab("matches", "Matches", matchesTabContent).
		Tab("replace", "Replace", replaceTabContent).
		Fill()

	rightPane := fluidui.FlexColumn(inspectorTabs).
		ID("right-pane").
		Padding(12, 16, 12, 12).
		Fill()

	splitWorkspace := fluidui.NewResizable(
		fluidui.ResizableProps{
			Options: fluidui.ResizableOptions{
				WithHandle: true,
				Panels: map[string]fluidui.ResizablePanelOptions{
					"left-pane":  {Size: 56, MinSize: 32, MaxSize: 75},
					"right-pane": {Size: 44, MinSize: 25, MaxSize: 68},
				},
			},
		},
		leftPane,
		rightPane,
	).ID("split-workspace").Grow(1)

	// 5. Summary Status Bar
	statusBar := fluidui.FlexRow(
		fluidui.Text("").
			ID("status-matches").
			WithFontFamily(fluidui.MonospaceFont).
			FontSize(11.5).
			Weight(600).
			BindText(a.statusMatches),
		fluidui.Text("·").Muted(),
		fluidui.Text("").
			ID("status-groups").
			WithFontFamily(fluidui.MonospaceFont).
			FontSize(11.5).
			BindText(a.statusGroups),
		fluidui.Text("·").Muted(),
		fluidui.Text("").
			ID("status-time").
			WithFontFamily(fluidui.MonospaceFont).
			FontSize(11.5).
			Muted().
			BindText(a.statusTime),
		fluidui.Text("·").Muted(),
		fluidui.Text("").
			ID("status-flags").
			WithFontFamily(fluidui.MonospaceFont).
			FontSize(11.5).
			Muted().
			BindText(a.statusFlags),
		fluidui.FlexRow().Grow(1),
		fluidui.Text("").
			ID("status-selected").
			WithFontFamily(fluidui.MonospaceFont).
			FontSize(11.5).
			Muted().
			BindText(a.statusSelected),
	).
		Align(fluidui.AlignCenter).
		Gap(10).
		Padding(7, 16, 7, 16).
		WithSurface(fluidui.SurfaceStyle{
			Fill:        fluidui.Paint{Theme: fluidui.ColorCard},
			Border:      fluidui.Paint{Theme: fluidui.ColorBorder},
			BorderWidth: 1,
		})

	return fluidui.FlexColumn(
		header,
		patternBar,
		splitWorkspace,
		statusBar,
		fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&a.toaster),
	).Background(fluidui.Paint{Theme: fluidui.ColorBackground}).Fill()
}

func formatGroupsSummary(groups []GroupMatch) string {
	if len(groups) == 0 {
		return "no capture groups"
	}
	parts := make([]string, 0, len(groups))
	for _, g := range groups {
		label := fmt.Sprintf("$%d", g.Index)
		if g.Name != "" {
			label = fmt.Sprintf("$%d:%s", g.Index, g.Name)
		}
		if g.Matched {
			parts = append(parts, fmt.Sprintf("%s=%s", label, singleLinePreview(g.Text, 20)))
		} else {
			parts = append(parts, fmt.Sprintf("%s=∅", label))
		}
	}
	return strings.Join(parts, "  ")
}

func singleLinePreview(s string, maxRunes int) string {
	s = strings.ReplaceAll(s, "\r\n", "↵")
	s = strings.ReplaceAll(s, "\n", "↵")
	s = strings.ReplaceAll(s, "\t", "→")
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes-1]) + "…"
}
