package main

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

const (
	TabMatches = 0
	TabReplace = 1
)

// matchSpanTag identifies a clickable match span inside the Highlighted Preview.
type matchSpanTag struct {
	matchIndex int
}

// highlightStyle holds one semantic highlight swatch (background, text, border/underline).
type highlightStyle struct {
	Bg     Vec4
	Text   Vec4
	Border Vec4
}

// highlightPalette defines high-contrast full-match and capture-group highlight colors
// tuned separately for Light and Dark modes.
type highlightPalette struct {
	Match         highlightStyle
	SelectedMatch highlightStyle
	SelectedLine  Vec4
	Groups        []highlightStyle
	Replaced      highlightStyle
}

func paletteForMode(dark bool) highlightPalette {
	if dark {
		return highlightPalette{
			Match: highlightStyle{
				Bg:     Vec4{42, 62, 24, 0.85},
				Text:   Vec4{44, 92, 86, 1},
				Border: Vec4{42, 78, 52, 0.9},
			},
			SelectedMatch: highlightStyle{
				Bg:     Vec4{44, 78, 30, 0.96},
				Text:   Vec4{46, 100, 94, 1},
				Border: Vec4{46, 95, 64, 1},
			},
			SelectedLine: Vec4{45, 96, 66, 1},
			Groups: []highlightStyle{
				{Bg: Vec4{214, 68, 28, 0.92}, Text: Vec4{212, 96, 86, 1}, Border: Vec4{212, 82, 58, 1}}, // $1 Blue
				{Bg: Vec4{152, 56, 24, 0.92}, Text: Vec4{150, 82, 82, 1}, Border: Vec4{150, 68, 48, 1}}, // $2 Emerald
				{Bg: Vec4{272, 58, 28, 0.92}, Text: Vec4{272, 92, 88, 1}, Border: Vec4{272, 78, 62, 1}}, // $3 Violet
				{Bg: Vec4{346, 62, 28, 0.92}, Text: Vec4{346, 94, 88, 1}, Border: Vec4{346, 78, 60, 1}}, // $4 Rose
				{Bg: Vec4{186, 62, 24, 0.92}, Text: Vec4{186, 88, 84, 1}, Border: Vec4{186, 76, 52, 1}}, // $5 Cyan
				{Bg: Vec4{24, 68, 27, 0.92}, Text: Vec4{26, 96, 86, 1}, Border: Vec4{24, 84, 56, 1}},   // $6 Orange
			},
			Replaced: highlightStyle{
				Bg:     Vec4{152, 54, 23, 0.85},
				Text:   Vec4{150, 85, 84, 1},
				Border: Vec4{150, 66, 46, 1},
			},
		}
	}
	return highlightPalette{
		Match: highlightStyle{
			Bg:     Vec4{46, 92, 86, 1},
			Text:   Vec4{34, 72, 22, 1},
			Border: Vec4{40, 80, 56, 1},
		},
		SelectedMatch: highlightStyle{
			Bg:     Vec4{46, 98, 78, 1},
			Text:   Vec4{30, 80, 16, 1},
			Border: Vec4{36, 90, 44, 1},
		},
		SelectedLine: Vec4{217, 88, 48, 1},
		Groups: []highlightStyle{
			{Bg: Vec4{214, 92, 88, 1}, Text: Vec4{218, 78, 26, 1}, Border: Vec4{216, 76, 64, 1}}, // $1 Blue
			{Bg: Vec4{148, 68, 86, 1}, Text: Vec4{152, 74, 21, 1}, Border: Vec4{150, 58, 56, 1}}, // $2 Emerald
			{Bg: Vec4{272, 84, 90, 1}, Text: Vec4{272, 68, 28, 1}, Border: Vec4{272, 64, 68, 1}}, // $3 Violet
			{Bg: Vec4{348, 88, 90, 1}, Text: Vec4{348, 74, 28, 1}, Border: Vec4{348, 68, 66, 1}}, // $4 Rose
			{Bg: Vec4{188, 78, 86, 1}, Text: Vec4{190, 80, 22, 1}, Border: Vec4{188, 64, 56, 1}}, // $5 Cyan
			{Bg: Vec4{26, 92, 87, 1}, Text: Vec4{22, 78, 24, 1}, Border: Vec4{24, 76, 60, 1}},   // $6 Orange
		},
		Replaced: highlightStyle{
			Bg:     Vec4{148, 68, 88, 1},
			Text:   Vec4{152, 74, 20, 1},
			Border: Vec4{150, 56, 56, 1},
		},
	}
}

func (p highlightPalette) groupStyle(groupIdx int) highlightStyle {
	if groupIdx <= 0 || len(p.Groups) == 0 {
		return p.Match
	}
	return p.Groups[(groupIdx-1)%len(p.Groups)]
}

// AppState holds all application state for regexlab.
type AppState struct {
	Presets     []Preset
	PresetID    string
	Pattern     string
	Flags       Flags
	SampleDoc   TextDocument
	Replacement string

	Result        EvalResult
	SelectedMatch int // 0-based index into Result.Matches, or -1 if none

	DarkMode       bool
	ActiveTab      int
	SplitRatio     float32
	LeftSplitRatio float32

	TableSel  TableSelection
	TableSort TableSortState

	CopiedAt time.Time

	// Evaluation cache keys to re-evaluate immediately on any input mutation.
	hasEval           bool
	lastPattern       string
	lastFlags         Flags
	lastSampleVersion uint64
	lastReplacement   string
}

// NewAppState initializes regexlab loaded with the HTTP Access Logs preset.
func NewAppState() *AppState {
	presets := Presets()
	a := &AppState{
		Presets:        presets,
		SelectedMatch:  -1,
		SplitRatio:     0.50,
		LeftSplitRatio: 0.44,
		TableSort:      TableSortState{Column: -1},
	}
	a.LoadPreset(presets[0].ID)
	return a
}

// LoadPreset populates pattern, flags, replacement, and sample text from a preset ID.
func (a *AppState) LoadPreset(id string) {
	p := PresetByID(id)
	a.PresetID = p.ID
	a.Pattern = p.Pattern
	a.Flags = p.Flags
	a.Replacement = p.Replacement
	a.SampleDoc.SetText(p.Sample)
	a.SampleDoc.SetSelection(LinePos{}, LinePos{})
	a.TableSort.Column = -1
	a.TableSort.Desc = false
	a.hasEval = false
	a.EnsureEvaluated()
	if len(a.Result.Matches) > 0 {
		a.SelectMatch(0)
	} else {
		a.SelectMatch(-1)
	}
}

// SelectMatch updates the selected match index and keeps TableSelection synchronized.
func (a *AppState) SelectMatch(idx int) {
	if idx < 0 || idx >= len(a.Result.Matches) {
		a.SelectedMatch = -1
		a.TableSel.Clear()
		return
	}
	a.SelectedMatch = idx
	a.TableSel.Select(idx)
}

// EnsureEvaluated recomputes regex matches and replacement output whenever any
// input changed since the last evaluation.
func (a *AppState) EnsureEvaluated() {
	ver := a.SampleDoc.Version()
	if a.hasEval &&
		a.lastPattern == a.Pattern &&
		a.lastFlags == a.Flags &&
		a.lastSampleVersion == ver &&
		a.lastReplacement == a.Replacement {
		return
	}
	a.Result = Evaluate(a.Pattern, a.Flags, a.SampleDoc.Text(), a.Replacement)
	a.hasEval = true
	a.lastPattern = a.Pattern
	a.lastFlags = a.Flags
	a.lastSampleVersion = ver
	a.lastReplacement = a.Replacement

	if len(a.Result.Matches) == 0 {
		a.SelectedMatch = -1
		a.TableSel.Clear()
	} else if a.SelectedMatch < 0 || a.SelectedMatch >= len(a.Result.Matches) {
		a.SelectMatch(0)
	} else {
		a.TableSel.Select(a.SelectedMatch)
	}
}

// ApplyTheme syncs Shirei's global ColorScheme to AppState.DarkMode.
func (a *AppState) ApplyTheme() {
	SetLightColorScheme(LightColorScheme())
	SetDarkColorScheme(DarkColorScheme())
	SetDarkMode(a.DarkMode)
}

// View builds the full regexlab interface for one frame.
func (a *AppState) View() {
	a.ApplyTheme()
	a.EnsureEvaluated()

	Container(Attrs(Viewport, UseSurface(SurfaceCanvas)), func() {
		a.renderTopToolbar()
		a.renderPatternBar()
		a.renderWorkspace()
		a.renderStatusBar()
	})
}

func (a *AppState) renderTopToolbar() {
	Container(Attrs(
		Expand, Row, CrossMid, Gap(10), Pad4(8, 12, 8, 12),
		UseSurface(SurfaceToolbar),
		BorderBottom(1),
	), func() {
		// Brand mark
		Container(Attrs(Row, CrossMid, Gap(6)), func() {
			Icon(IcoRegex, FontSize(16), ToneText(ToneAccent))
			Label("regexlab", FontSize(15), FontWeight(WeightBold))
		})

		VDivider()

		// Preset selector
		Container(Attrs(Row, CrossMid, Gap(8)), func() {
			Label("Preset", FontSize(12), MutedText)
			opts := make([]SelectOption[string], len(a.Presets))
			for i, p := range a.Presets {
				opts[i] = SelectOption[string]{
					Value: p.ID,
					Label: p.Name,
					Icon:  IcoSparkles,
				}
			}
			NextAccessName("preset-select")
			if SelectExt(&a.PresetID, opts, SelectAttrs{
				MinWidth: 195,
				Look:     DefaultCtrlButtonLook(),
			}) {
				a.LoadPreset(a.PresetID)
			}
		})

		Filler(1)

		// Live status pill in toolbar
		if a.Result.Err != "" {
			Badge(IcoAlertCircle, "Syntax error", ToneDanger)
		} else {
			n := len(a.Result.Matches)
			lbl := fmt.Sprintf("%d matches", n)
			if n == 1 {
				lbl = "1 match"
			}
			role := ToneSuccess
			if n == 0 {
				role = ToneNeutral
			}
			Badge(IcoCheck, lbl, role)
		}

		// Light / Dark mode toggle
		themeIcon := IcoMoon
		themeLabel := "Dark"
		if a.DarkMode {
			themeIcon = IcoSun
			themeLabel = "Light"
		}
		NextAccessName("theme-toggle")
		if ButtonExt(themeLabel, ButtonAttrs{
			Icon: themeIcon,
			Type: ButtonSubtle,
		}, DefaultCtrlButtonLook()) {
			a.DarkMode = !a.DarkMode
			a.ApplyTheme()
		}
		TooltipFor(GetLastId(), "Toggle Light / Dark theme")
	})
}

func (a *AppState) renderPatternBar() {
	hasErr := a.Result.Err != ""
	Container(Attrs(
		Expand, Gap(8), Pad4(10, 12, 10, 12),
		UseSurface(SurfacePanel),
		BorderBottom(1),
	), func() {
		Container(Attrs(Expand, Row, CrossMid, Gap(8)), func() {
			// Monospace pattern input with regex delimiters
			Container(Attrs(
				Grow(1), Row, CrossMid,
				AmendTextStyle(Fonts(Monospace...), FontSize(13)),
			), func() {
				inAttrs := DefaultTextInputAttrs()
				inAttrs.FontSize = 13
				inAttrs.NoAutoFocus = true
				inAttrs.Placeholder = "Enter regular expression pattern..."
				inAttrs.Invalid = hasErr
				inAttrs.Clearable = true
				inAttrs.Prefix = func() {
					Label("/", FontSize(14), FontWeight(WeightBold), Fonts(Monospace...), MutedText)
				}
				inAttrs.Suffix = func() {
					suffix := "/" + a.Flags.Letters()
					Label(suffix, FontSize(13), FontWeight(WeightSemibold), Fonts(Monospace...), ToneText(ToneAccent))
				}
				NextAccessName("pattern-input")
				TextInputExt(&a.Pattern, inAttrs)
			})

			// Interactive flag toggles: i, m, s
			Container(Attrs(Row, CrossMid, Gap(4)), func() {
				a.renderFlagToggle("flag-i", "i", "Case-insensitive (?i)", &a.Flags.CaseInsensitive)
				a.renderFlagToggle("flag-m", "m", "Multiline: ^ and $ match line boundaries (?m)", &a.Flags.Multiline)
				a.renderFlagToggle("flag-s", "s", "Dot matches newline (?s)", &a.Flags.DotAll)
			})
		})

		// Inline validation error banner
		if hasErr {
			Container(Attrs(
				Expand, Row, CrossMid, Gap(8), Pad4(7, 10, 7, 10),
				Corners(6), BorderWidth(1), UseTone(ToneDanger),
			), func() {
				NextAccessName("regex-error-banner")
				AssignAccess()
				Icon(IcoAlertTriangle, FontSize(14), ToneText(ToneDanger))
				Label(a.Result.Err, FontSize(12), Fonts(Monospace...), ToneText(ToneDanger))
			})
		}
	})
}

func (a *AppState) renderFlagToggle(accessName, letter, tip string, flag *bool) {
	active := *flag
	Container(Attrs(
		Row, Center, FixSize(30, 30), Corners(6), BorderWidth(1),
		NoAnimate,
	), func() {
		NextAccessName(accessName)
		NextAccessRole("switch")
		NextAccessChecked(active)
		AssignAccess()

		st := ProcessButtonEvents(false)
		if active {
			tone := ToneFor(ToneAccent)
			bg := tone.SoftBg
			bdr := tone.SoftBorder
			fg := tone.Text
			if st.Hovered {
				bg = tone.Solid
				fg = tone.OnSolid
				bdr = tone.Solid
			}
			ModAttrs(BackgroundVec(bg), BorderColorVec(bdr), AmendTextStyle(TextColorVec(fg)))
		} else {
			surf := SurfaceFor(SurfaceSubtle)
			bg := surf.Background
			bdr := surf.Border
			fg := CurrentColorScheme.MutedText
			if st.Hovered {
				bg = CurrentColorScheme.Buttons.Subtle.Hovered.Background
				fg = SurfaceFor(SurfacePanel).Text
			}
			ModAttrs(BackgroundVec(bg), BorderColorVec(bdr), AmendTextStyle(TextColorVec(fg)))
		}
		if st.FocusVisible {
			ModAttrs(BorderWidth(2), BorderColorVec(CurrentColorScheme.FocusRing))
		}
		Label(letter, FontSize(13), FontWeight(WeightBold), Fonts(Monospace...))
		if st.Clicked {
			*flag = !*flag
			a.EnsureEvaluated()
		}
	})
	TooltipFor(GetLastId(), tip)
}

func (a *AppState) renderWorkspace() {
	Container(Attrs(Grow(1), Expand, Extrinsic, Clip), func() {
		SplitPaneExt(&a.SplitRatio, SplitPaneAttrs{
			DefaultRatio: 0.50,
			MinFirst:     360,
			MinSecond:    340,
			DividerSize:  1,
		}, a.renderLeftPane, a.renderRightPane)
	})
}

func (a *AppState) renderLeftPane() {
	Container(Attrs(Viewport), func() {
		SplitPaneExt(&a.LeftSplitRatio, SplitPaneAttrs{
			Vertical:     true,
			DefaultRatio: 0.44,
			MinFirst:     140,
			MinSecond:    180,
			DividerSize:  1,
		}, a.renderSampleEditorPane, a.renderHighlightedPreviewPane)
	})
}

func (a *AppState) renderSampleEditorPane() {
	sample := a.SampleDoc.Text()
	lineCount := a.SampleDoc.LineCount()
	charCount := utf8.RuneCountInString(sample)

	Container(Attrs(Viewport, UseSurface(SurfacePanel)), func() {
		// Pane header
		Container(Attrs(
			Expand, Row, CrossMid, Gap(8), Pad4(6, 10, 6, 10),
			UseSurface(SurfaceSubtle), BorderBottom(1),
		), func() {
			Icon(IcoFileText, FontSize(13), ToneText(ToneAccent))
			Label("Sample Text", FontSize(12), FontWeight(WeightSemibold))
			Label(fmt.Sprintf("%d lines · %d chars", lineCount, charCount), FontSize(11), MutedText)
			Filler(1)
			NextAccessName("reset-preset")
			if ButtonExt("Reset", ButtonAttrs{
				Icon:     IcoRefreshCw,
				Type:     ButtonGhost,
				TextSize: 11,
			}, DefaultCtrlButtonLook()) {
				a.LoadPreset(a.PresetID)
			}
			TooltipFor(GetLastId(), "Restore sample text and pattern for current preset")
		})

		// Editable multiline document
		Container(Attrs(Grow(1), Expand, Extrinsic, Clip), func() {
			edState := TextEditorExt(&a.SampleDoc, TextEditorAttrs{
				TextStyle:   TextStyle(Fonts(Monospace...), FontSize(12.5)),
				LineNumbers: true,
				Wrap:        true,
				NoAutoFocus: true,
				DisableFind: true,
			})
			if edState.Changed {
				a.EnsureEvaluated()
			}
		})
	})
}

func (a *AppState) renderHighlightedPreviewPane() {
	pal := paletteForMode(a.DarkMode)

	Container(Attrs(Viewport, UseSurface(SurfacePanel)), func() {
		// Pane header + inline group color legend
		Container(Attrs(
			Expand, Row, CrossMid, Gap(8), Pad4(6, 10, 6, 10),
			UseSurface(SurfaceSubtle), BorderBottom(1),
		), func() {
			Icon(IcoEye, FontSize(13), ToneText(ToneAccent))
			Label("Highlighted Preview", FontSize(12), FontWeight(WeightSemibold))
			Filler(1)

			// Color legend pills
			Container(Attrs(Row, CrossMid, Gap(4), Clip), func() {
				renderSwatchPill("Match", pal.Match)
				maxLegend := min(a.Result.GroupCount, 5)
				for g := 1; g <= maxLegend; g++ {
					renderSwatchPill(GroupLabel(g, a.Result.GroupNames[g-1]), pal.groupStyle(g))
				}
				if a.Result.GroupCount > maxLegend {
					Label(fmt.Sprintf("+%d", a.Result.GroupCount-maxLegend), FontSize(10.5), MutedText)
				}
			})
		})

		// Scrollable highlighted preview surface
		Container(Attrs(Grow(1), Expand, Extrinsic, Clip, UseSurface(SurfacePanel)), func() {
			ScrollOnInput()
			ScrollBars()

			availW := max(float32(120), GetAvailableSize()[0]-24)
			Container(Attrs(Expand, Pad(12)), func() {
				sample := a.SampleDoc.Text()
				if sample == "" {
					Label("Type or paste sample text above to see live match highlights.", FontSize(12), MutedText)
					return
				}

				spans := a.buildHighlightSpans(pal)
				textStyle := TextStyle(
					Fonts(Monospace...),
					FontSize(12.5),
					LineHeight(1.65),
					TextColorVec(SurfaceFor(SurfacePanel).Text),
				)
				NextAccessName("highlighted-preview")
				st := RichTextExt(sample, RichTextAttrs{
					Style:      textStyle,
					Selectable: true,
					MaxWidth:   availW,
				}, spans...)
				if tag, ok := st.ClickedTag.(matchSpanTag); ok {
					a.SelectMatch(tag.matchIndex)
				}
			})
		})
	})
}

func renderSwatchPill(label string, st highlightStyle) {
	Container(Attrs(
		Row, CrossMid, Pad4(2, 6, 2, 6), Corners(4), BorderWidth(1),
		BackgroundVec(st.Bg), BorderColorVec(st.Border),
	), func() {
		Label(label, FontSize(10.5), FontWeight(WeightSemibold), Fonts(Monospace...), TextColorVec(st.Text))
	})
}

func (a *AppState) buildHighlightSpans(pal highlightPalette) []TextSpan {
	if a.Result.Err != "" || len(a.Result.Matches) == 0 {
		return nil
	}
	spans := make([]TextSpan, 0, len(a.Result.Matches)*(1+a.Result.GroupCount))
	for _, m := range a.Result.Matches {
		if m.RuneEnd <= m.RuneStart {
			continue
		}
		isSel := m.Index == a.SelectedMatch
		mStyle := pal.Match
		if isSel {
			mStyle = pal.SelectedMatch
		}
		tag := matchSpanTag{matchIndex: m.Index}
		mods := []TextStyleFn{
			TextBackgroundVec(mStyle.Bg),
			TextColorVec(mStyle.Text),
		}
		if isSel {
			mods = append(mods,
				TextUnderline(true),
				UnderlineColorVec(pal.SelectedLine),
				UnderlineThickness(2),
				UnderlineOffset(1),
			)
		}
		spans = append(spans, TaggedSpan(m.RuneStart, m.RuneEnd, tag, mods...))

		// Overlay distinct capture group highlights in group order.
		for _, g := range m.Groups {
			if !g.Matched || g.RuneEnd <= g.RuneStart {
				continue
			}
			gs := pal.groupStyle(g.Index)
			gMods := []TextStyleFn{
				TextBackgroundVec(gs.Bg),
				TextColorVec(gs.Text),
			}
			if isSel {
				gMods = append(gMods,
					TextUnderline(true),
					UnderlineColorVec(pal.SelectedLine),
					UnderlineThickness(2),
					UnderlineOffset(1),
				)
			}
			spans = append(spans, TaggedSpan(g.RuneStart, g.RuneEnd, tag, gMods...))
		}
	}
	return spans
}

func (a *AppState) renderRightPane() {
	Container(Attrs(Viewport, UseSurface(SurfacePanel)), func() {
		// Inspector tab strip: Matches | Replace
		TabStrip(func() {
			NextAccessName("tab-matches")
			if TabItemExt("matches", "Matches", a.ActiveTab == TabMatches, TabItemAttrs{Icon: IcoList}, func() {
				Container(Attrs(
					Pad4(1, 6, 1, 6), Corners(99),
					UseTone(ToneAccent),
				), func() {
					Label(fmt.Sprintf("%d", len(a.Result.Matches)), FontSize(10.5), FontWeight(WeightSemibold))
				})
			}) {
				a.ActiveTab = TabMatches
			}

			NextAccessName("tab-replace")
			if TabItemExt("replace", "Replace", a.ActiveTab == TabReplace, TabItemAttrs{Icon: IcoReplace}, nil) {
				a.ActiveTab = TabReplace
			}
		}, nil)

		if a.ActiveTab == TabMatches {
			a.renderMatchesTab()
		} else {
			a.renderReplaceTab()
		}
	})
}

func (a *AppState) renderMatchesTab() {
	pal := paletteForMode(a.DarkMode)

	Container(Attrs(Viewport, UseSurface(SurfacePanel)), func() {
		if a.Result.Err != "" {
			a.renderEmptyState(IcoAlertTriangle, "Invalid regular expression", a.Result.Err, ToneDanger)
			return
		}
		if len(a.Result.Matches) == 0 {
			a.renderEmptyState(IcoSearch, "No matches found", "Adjust the pattern, flags, or sample text to see captured matches.", ToneNeutral)
			return
		}

		// Build dynamic table columns: #, Span, Match, $1..$N
		cols := make([]TableColumn[Match], 0, 3+a.Result.GroupCount)
		cols = append(cols,
			TableColumn[Match]{
				Label:     "#",
				Width:     36,
				Alignment: AlignEnd,
				Cell: func(m Match) {
					Label(fmt.Sprintf("%d", m.Index+1), FontSize(12), Fonts(Monospace...), MutedText)
				},
				Less: func(x, y Match) bool { return x.Index < y.Index },
			},
			TableColumn[Match]{
				Label:     "Span",
				Width:     76,
				Resizable: true,
				Cell: func(m Match) {
					Label(fmt.Sprintf("[%d:%d]", m.Start, m.End), FontSize(11.5), Fonts(Monospace...), MutedText, MaxLines(1), TextEllipsis())
				},
				Less: func(x, y Match) bool { return x.Start < y.Start },
			},
			TableColumn[Match]{
				Label:     "Full Match",
				MinWidth:  110,
				Resizable: true,
				Cell: func(m Match) {
					Label(formatInlinePreview(m.Text), FontSize(12), Fonts(Monospace...), MaxLines(1), TextEllipsis())
				},
				Less: func(x, y Match) bool { return x.Text < y.Text },
			},
		)

		for g := 1; g <= a.Result.GroupCount; g++ {
			gIdx := g
			gName := a.Result.GroupNames[gIdx-1]
			gs := pal.groupStyle(gIdx)
			colWidth := suggestGroupColumnWidth(gName)
			cols = append(cols, TableColumn[Match]{
				Label:     GroupLabel(gIdx, gName),
				Width:     colWidth,
				MinWidth:  64,
				Resizable: true,
				Cell: func(m Match) {
					if gIdx-1 >= len(m.Groups) || !m.Groups[gIdx-1].Matched {
						Label("—", FontSize(11.5), Fonts(Monospace...), SubtleText)
						return
					}
					val := formatInlinePreview(m.Groups[gIdx-1].Text)
					Container(Attrs(
						Row, CrossMid, Pad4(2, 6, 2, 6), Corners(4),
						BackgroundVec(gs.Bg), Clip,
					), func() {
						Label(val, FontSize(11.5), Fonts(Monospace...), TextColorVec(gs.Text), MaxLines(1), TextEllipsis())
					})
				},
				Less: func(x, y Match) bool {
					var vx, vy string
					if gIdx-1 < len(x.Groups) {
						vx = x.Groups[gIdx-1].Text
					}
					if gIdx-1 < len(y.Groups) {
						vy = y.Groups[gIdx-1].Text
					}
					return vx < vy
				},
			})
		}

		// Matches virtualized table
		Container(Attrs(Grow(1), Expand, Extrinsic, Clip), func() {
			TableExt("matches-table", TableAttrs[Match]{
				RowHeight: 30,
				SortState: &a.TableSort,
				Selection: &a.TableSel,
				OnRow: func(_ int, m Match) {
					ContextMenu(func() {
						if MenuItem(IcoCopy, "Copy full match") {
							RequestTextCopy(m.Text)
							Toast(IcoCopy, "Copied", fmt.Sprintf("Match #%d copied to clipboard", m.Index+1))
						}
					})
				},
			}, cols, a.Result.Matches, func(m Match) any { return m.Index })

			// Sync table selection back to AppState.SelectedMatch
			if activeIdx, ok := a.TableSel.Active.(int); ok && activeIdx != a.SelectedMatch {
				a.SelectedMatch = activeIdx
			}
		})

		// Selected Match Detail inspector card
		if a.SelectedMatch >= 0 && a.SelectedMatch < len(a.Result.Matches) {
			a.renderSelectedMatchDetail(a.Result.Matches[a.SelectedMatch], pal)
		}
	})
}

func (a *AppState) renderSelectedMatchDetail(m Match, pal highlightPalette) {
	Container(Attrs(
		Expand, Gap(6), Pad4(8, 12, 10, 12),
		UseSurface(SurfaceSubtle), BorderTop(1),
	), func() {
		Container(Attrs(Expand, Row, CrossMid, Gap(8)), func() {
			Label(fmt.Sprintf("Match #%d", m.Index+1), FontSize(12), FontWeight(WeightSemibold))
			Label(fmt.Sprintf("bytes [%d:%d] · runes [%d:%d]", m.Start, m.End, m.RuneStart, m.RuneEnd), FontSize(11), Fonts(Monospace...), MutedText)
			Filler(1)
			NextAccessName("copy-selected-match")
			if ButtonExt("Copy Match", ButtonAttrs{
				Icon:     IcoCopy,
				Type:     ButtonGhost,
				TextSize: 11,
			}, DefaultCtrlButtonLook()) {
				RequestTextCopy(m.Text)
				Toast(IcoCopy, "Copied", fmt.Sprintf("Match #%d copied to clipboard", m.Index+1))
			}
		})

		// Capture group breakdown chips
		if len(m.Groups) > 0 {
			Container(Attrs(Expand, Row, Wrap, Gap2(6, 6)), func() {
				for _, g := range m.Groups {
					gs := pal.groupStyle(g.Index)
					Container(Attrs(
						Row, CrossMid, Gap(5), Pad4(3, 7, 3, 7),
						Corners(5), BorderWidth(1),
						BackgroundVec(gs.Bg), BorderColorVec(gs.Border),
					), func() {
						Label(GroupLabel(g.Index, g.Name)+":", FontSize(11), FontWeight(WeightBold), Fonts(Monospace...), TextColorVec(gs.Text))
						val := "∅"
						if g.Matched {
							val = formatInlinePreview(g.Text)
						}
						Label(val, FontSize(11.5), Fonts(Monospace...), TextColorVec(gs.Text))
					})
				}
			})
		} else {
			Container(Attrs(Expand, Pad4(4, 8, 4, 8), Corners(4), UseSurface(SurfacePanel), BorderWidth(1)), func() {
				Label(formatInlinePreview(m.Text), FontSize(11.5), Fonts(Monospace...), MaxLines(2), TextEllipsis())
			})
		}
	})
}

func (a *AppState) renderReplaceTab() {
	pal := paletteForMode(a.DarkMode)

	Container(Attrs(Viewport, UseSurface(SurfacePanel)), func() {
		// Replacement template input + Copy Result button
		Container(Attrs(
			Expand, Gap(8), Pad(12),
			UseSurface(SurfacePanel), BorderBottom(1),
		), func() {
			Container(Attrs(Expand, Row, CrossMid, Gap(8)), func() {
				Label("Replacement Template", FontSize(12), FontWeight(WeightSemibold))
				Filler(1)
				Label("Supports $0, $1, $2, ${name}", FontSize(11), Fonts(Monospace...), MutedText)
			})

			Container(Attrs(Expand, Row, CrossMid, Gap(8)), func() {
				Container(Attrs(
					Grow(1), Row, CrossMid,
					AmendTextStyle(Fonts(Monospace...), FontSize(13)),
				), func() {
					inAttrs := DefaultTextInputAttrs()
					inAttrs.FontSize = 13
					inAttrs.NoAutoFocus = true
					inAttrs.Placeholder = "Enter replacement template (e.g. [$4] $2 $3)..."
					inAttrs.Clearable = true
					NextAccessName("replace-input")
					TextInputExt(&a.Replacement, inAttrs)
				})

				copiedRecent := !a.CopiedAt.IsZero() && time.Since(a.CopiedAt) < 2*time.Second
				btnIcon := IcoCopy
				btnLabel := "Copy Result"
				if copiedRecent {
					btnIcon = IcoCheck
					btnLabel = "Copied!"
				}
				NextAccessName("copy-result")
				if ButtonExt(btnLabel, ButtonAttrs{
					Icon:     btnIcon,
					Type:     ButtonPrimary,
					Disabled: a.Result.Err != "",
				}, DefaultCtrlButtonLook()) {
					RequestTextCopy(a.Result.Replaced)
					a.CopiedAt = time.Now()
					Toast(IcoCheck, "Copied", "Replaced output copied to clipboard")
				}
			})
		})

		// Replaced Output Preview header
		Container(Attrs(
			Expand, Row, CrossMid, Gap(8), Pad4(6, 12, 6, 12),
			UseSurface(SurfaceSubtle), BorderBottom(1),
		), func() {
			Icon(IcoSparkles, FontSize(13), ToneText(ToneAccent))
			Label("Replaced Output Preview", FontSize(12), FontWeight(WeightSemibold))
			Filler(1)
			if a.Result.Err == "" {
				n := len(a.Result.Matches)
				lbl := fmt.Sprintf("%d replacements", n)
				if n == 1 {
					lbl = "1 replacement"
				}
				Label(lbl, FontSize(11), MutedText)
			}
		})

		// Scrollable replaced output
		if a.Result.Err != "" {
			a.renderEmptyState(IcoAlertTriangle, "Cannot preview replacement", a.Result.Err, ToneDanger)
			return
		}

		Container(Attrs(Grow(1), Expand, Extrinsic, Clip, UseSurface(SurfacePanel)), func() {
			ScrollOnInput()
			ScrollBars()

			availW := max(float32(120), GetAvailableSize()[0]-24)
			Container(Attrs(Expand, Pad(12)), func() {
				if a.Result.Replaced == "" {
					Label("(empty output)", FontSize(12), Fonts(Monospace...), MutedText)
					return
				}
				spans := make([]TextSpan, 0, len(a.Result.ReplacedSpans))
				for _, sp := range a.Result.ReplacedSpans {
					if sp[1] > sp[0] {
						spans = append(spans, Span(sp[0], sp[1],
							TextBackgroundVec(pal.Replaced.Bg),
							TextColorVec(pal.Replaced.Text),
						))
					}
				}
				textStyle := TextStyle(
					Fonts(Monospace...),
					FontSize(12.5),
					LineHeight(1.65),
					TextColorVec(SurfaceFor(SurfacePanel).Text),
				)
				NextAccessName("replace-preview")
				RichTextExt(a.Result.Replaced, RichTextAttrs{
					Style:      textStyle,
					Selectable: true,
					MaxWidth:   availW,
				}, spans...)
			})
		})
	})
}

func (a *AppState) renderEmptyState(icon IconGlyph, title, desc string, tone ToneRole) {
	Container(Attrs(Grow(1), Expand, Center, Pad(24), Gap(8)), func() {
		Icon(icon, FontSize(24), ToneText(tone))
		Label(title, FontSize(14), FontWeight(WeightSemibold))
		Label(desc, FontSize(12), MutedText)
	})
}

func (a *AppState) renderStatusBar() {
	Container(Attrs(
		Expand, Row, CrossMid, Gap(14), Pad4(6, 12, 6, 12),
		UseSurface(SurfaceToolbar), BorderTop(1),
	), func() {
		// Engine status
		Container(Attrs(Row, CrossMid, Gap(5)), func() {
			if a.Result.Err != "" {
				Icon(IcoAlertCircle, FontSize(12), ToneText(ToneDanger))
				Label("Invalid regex", FontSize(11.5), FontWeight(WeightSemibold), ToneText(ToneDanger))
			} else {
				Icon(IcoCheck, FontSize(12), ToneText(ToneSuccess))
				Label("Ready", FontSize(11.5), FontWeight(WeightSemibold), ToneText(ToneSuccess))
			}
		})

		VDivider()

		// Match count
		Container(Attrs(Row, CrossMid, Gap(4)), func() {
			Label("Matches:", FontSize(11.5), MutedText)
			Label(fmt.Sprintf("%d", len(a.Result.Matches)), FontSize(11.5), FontWeight(WeightSemibold), Fonts(Monospace...))
		})

		// Capture group count
		Container(Attrs(Row, CrossMid, Gap(4)), func() {
			Label("Groups:", FontSize(11.5), MutedText)
			Label(fmt.Sprintf("%d", a.Result.GroupCount), FontSize(11.5), FontWeight(WeightSemibold), Fonts(Monospace...))
		})

		// Execution time
		Container(Attrs(Row, CrossMid, Gap(4)), func() {
			Icon(IcoClock, FontSize(11.5), MutedText)
			Label(FormatDuration(a.Result.Duration), FontSize(11.5), FontWeight(WeightSemibold), Fonts(Monospace...))
		})

		Filler(1)

		// Active flags & preset summary
		flagsStr := a.Flags.Letters()
		if flagsStr == "" {
			flagsStr = "none"
		}
		Label("Flags: "+flagsStr, FontSize(11.5), Fonts(Monospace...), MutedText)
		VDivider()
		Label(PresetByID(a.PresetID).Name, FontSize(11.5), MutedText)
	})
}

func formatInlinePreview(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "↵")
	s = strings.ReplaceAll(s, "\t", "→")
	return s
}

func suggestGroupColumnWidth(name string) float32 {
	switch name {
	case "ip", "host", "domain", "key":
		return 112
	case "method", "status", "bytes", "tld", "port", "year", "month", "day", "tz":
		return 74
	case "path", "query", "user", "time", "quoted", "value":
		return 145
	default:
		return 96
	}
}
