package main

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type inspectorTab int

const (
	tabMatches inspectorTab = iota
	tabReplace
)

const monoTypeface font.Typeface = "Go Mono, monospace"

// App holds all UI state, widgets, and regex evaluation results for regexlab.
type App struct {
	th      *material.Theme
	palette Palette
	dark    bool

	presets      []Preset
	activePreset int

	flags       Flags
	patternEd   widget.Editor
	sampleEd    widget.Editor
	replaceEd   widget.Editor
	lastPattern string
	lastSample  string
	lastReplace string

	result        EvalResult
	selectedMatch int

	// Interactive controls
	flagIClick    widget.Clickable
	flagMClick    widget.Clickable
	flagSClick    widget.Clickable
	themeClick    widget.Clickable
	tabMatchClick widget.Clickable
	tabReplClick  widget.Clickable
	copyClick     widget.Clickable
	presetClicks  []widget.Clickable
	matchClicks   []widget.Clickable

	activeTab   inspectorTab
	copiedUntil time.Time

	// Scrollable areas & selectable text widgets
	previewList        widget.List
	previewSelectable  widget.Selectable
	matchesList        widget.List
	replacedList       widget.List
	replacedSelectable widget.Selectable
}

// NewApp constructs the application loaded with the HTTP Access Logs preset.
func NewApp() *App {
	p := LightPalette()
	presets := BuiltinPresets()
	a := &App{
		th:            newMaterialTheme(p),
		palette:       p,
		dark:          false,
		presets:       presets,
		activePreset:  0,
		selectedMatch: 0,
		presetClicks:  make([]widget.Clickable, len(presets)),
	}

	a.patternEd.SingleLine = true
	a.patternEd.Submit = false
	a.sampleEd.SingleLine = false
	a.sampleEd.WrapPolicy = text.WrapHeuristically
	a.replaceEd.SingleLine = false
	a.replaceEd.WrapPolicy = text.WrapHeuristically

	a.previewList.Axis = layout.Vertical
	a.matchesList.Axis = layout.Vertical
	a.replacedList.Axis = layout.Vertical

	a.previewSelectable.WrapPolicy = text.WrapHeuristically
	a.previewSelectable.LineHeightScale = 1.65
	a.replacedSelectable.WrapPolicy = text.WrapHeuristically
	a.replacedSelectable.LineHeightScale = 1.5

	a.ApplyPreset(0)
	return a
}

// SetDark switches between Light and Dark themes.
func (a *App) SetDark(dark bool) {
	a.dark = dark
	if dark {
		a.palette = DarkPalette()
	} else {
		a.palette = LightPalette()
	}
	applyPaletteToMaterial(a.th, a.palette)
}

// ApplyPreset loads a built-in preset's pattern, flags, sample text, and replacement template.
func (a *App) ApplyPreset(idx int) {
	if idx < 0 || idx >= len(a.presets) {
		return
	}
	pr := a.presets[idx]
	a.activePreset = idx
	a.flags = pr.Flags
	a.patternEd.SetText(pr.Pattern)
	a.sampleEd.SetText(pr.SampleText)
	a.replaceEd.SetText(pr.Replacement)
	a.selectedMatch = 0
	a.recompute()
}

// recompute evaluates the current pattern, flags, sample text, and replacement template.
func (a *App) recompute() {
	pat := a.patternEd.Text()
	sample := a.sampleEd.Text()
	repl := a.replaceEd.Text()
	a.lastPattern = pat
	a.lastSample = sample
	a.lastReplace = repl

	a.result = Evaluate(pat, a.flags, sample, repl)

	if len(a.result.Matches) == 0 {
		a.selectedMatch = -1
	} else if a.selectedMatch < 0 || a.selectedMatch >= len(a.result.Matches) {
		a.selectedMatch = 0
	}

	if len(a.matchClicks) < len(a.result.Matches) {
		extra := make([]widget.Clickable, len(a.result.Matches)-len(a.matchClicks))
		a.matchClicks = append(a.matchClicks, extra...)
	}

	a.previewSelectable.SetText(sample)
	a.replacedSelectable.SetText(a.result.Replaced)
}

// Layout renders the entire regexlab workbench for one frame.
func (a *App) Layout(gtx layout.Context) layout.Dimensions {
	a.handleEvents(gtx)

	// Fill window background.
	paint.Fill(gtx.Ops, a.palette.WindowBg)

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.layoutTopBar(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.layoutPatternBar(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if a.result.Err == nil {
				return layout.Dimensions{}
			}
			return a.layoutErrorBanner(gtx)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, a.layoutWorkspace)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.layoutStatusBar(gtx)
		}),
	)
}

func (a *App) handleEvents(gtx layout.Context) {
	needsEval := false

	// Drain editor events BEFORE Layout (Editor.Layout consumes pending events).
	for _, ed := range []*widget.Editor{&a.patternEd, &a.sampleEd, &a.replaceEd} {
		for {
			ev, ok := ed.Update(gtx)
			if !ok {
				break
			}
			if _, changed := ev.(widget.ChangeEvent); changed {
				needsEval = true
			}
		}
	}

	if a.themeClick.Clicked(gtx) {
		a.SetDark(!a.dark)
	}
	if a.flagIClick.Clicked(gtx) {
		a.flags.CaseInsensitive = !a.flags.CaseInsensitive
		needsEval = true
	}
	if a.flagMClick.Clicked(gtx) {
		a.flags.Multiline = !a.flags.Multiline
		needsEval = true
	}
	if a.flagSClick.Clicked(gtx) {
		a.flags.DotAll = !a.flags.DotAll
		needsEval = true
	}
	if a.tabMatchClick.Clicked(gtx) {
		a.activeTab = tabMatches
	}
	if a.tabReplClick.Clicked(gtx) {
		a.activeTab = tabReplace
	}
	if a.copyClick.Clicked(gtx) {
		gtx.Execute(clipboard.WriteCmd{
			Type: "application/text",
			Data: io.NopCloser(strings.NewReader(a.result.Replaced)),
		})
		a.copiedUntil = gtx.Now.Add(2 * time.Second)
		gtx.Execute(op.InvalidateCmd{At: a.copiedUntil})
	}

	for i := range a.presetClicks {
		if a.presetClicks[i].Clicked(gtx) {
			a.ApplyPreset(i)
			return
		}
	}

	for i := 0; i < len(a.result.Matches) && i < len(a.matchClicks); i++ {
		if a.matchClicks[i].Clicked(gtx) {
			if a.selectedMatch == i {
				a.selectedMatch = -1
			} else {
				a.selectedMatch = i
			}
		}
	}

	// Fallback comparison in case text changed without an emitted ChangeEvent.
	if !needsEval && (a.patternEd.Text() != a.lastPattern || a.sampleEd.Text() != a.lastSample || a.replaceEd.Text() != a.lastReplace) {
		needsEval = true
	}

	if needsEval {
		// Check if user diverged from active preset.
		if a.activePreset >= 0 && a.activePreset < len(a.presets) {
			pr := a.presets[a.activePreset]
			if a.patternEd.Text() != pr.Pattern || a.flags != pr.Flags {
				a.activePreset = -1
			}
		}
		a.recompute()
	}
}

func (a *App) layoutTopBar(gtx layout.Context) layout.Dimensions {
	showSubtitle := gtx.Constraints.Max.X >= gtx.Dp(1140)
	return drawBox(gtx, a.palette.Surface, color.NRGBA{}, 0, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return drawPill(gtx, a.palette.Accent, color.NRGBA{}, 6, layout.Inset{Top: 3, Bottom: 3, Left: 7, Right: 7}, func(gtx layout.Context) layout.Dimensions {
										lbl := material.Body2(a.th, "/.*/")
										lbl.Font = font.Font{Typeface: monoTypeface, Weight: font.Bold}
										lbl.TextSize = unit.Sp(12)
										lbl.Color = a.palette.AccentText
										return lbl.Layout(gtx)
									})
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									lbl := material.Body1(a.th, "regexlab")
									lbl.Font.Weight = font.Bold
									lbl.TextSize = unit.Sp(15)
									lbl.Color = a.palette.Text
									return lbl.Layout(gtx)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if !showSubtitle {
										return layout.Dimensions{}
									}
									return layout.Inset{Left: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										lbl := material.Body2(a.th, "Live Regex & Replacement Workbench")
										lbl.TextSize = unit.Sp(12)
										lbl.Color = a.palette.TextMuted
										return lbl.Layout(gtx)
									})
								}),
							)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									lbl := material.Body2(a.th, "Presets:")
									lbl.TextSize = unit.Sp(11.5)
									lbl.Font.Weight = font.Medium
									lbl.Color = a.palette.TextMuted
									return layout.Inset{Right: unit.Dp(6)}.Layout(gtx, lbl.Layout)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									children := make([]layout.FlexChild, 0, len(a.presets)*2)
									for i := range a.presets {
										idx := i
										pr := a.presets[idx]
										active := a.activePreset == idx
										children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.layoutPillButton(gtx, &a.presetClicks[idx], pr.ShortLabel, active, false)
										}))
										if idx < len(a.presets)-1 {
											children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout))
										}
									}
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return drawVRule(gtx, a.palette.Border, unit.Dp(20))
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									label := "Dark Mode"
									if a.dark {
										label = "Light Mode"
									}
									return a.layoutPillButton(gtx, &a.themeClick, label, false, false)
								}),
							)
						}),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return drawHRule(gtx, a.palette.Border)
			}),
		)
	})
}

func (a *App) layoutPatternBar(gtx layout.Context) layout.Dimensions {
	borderCol := a.palette.Border
	if a.result.Err != nil {
		borderCol = a.palette.ErrorBorder
	} else if gtx.Focused(&a.patternEd) {
		borderCol = a.palette.Accent
	}

	return drawBox(gtx, a.palette.Surface, color.NRGBA{}, 0, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							lbl := material.Body2(a.th, "PATTERN")
							lbl.Font.Weight = font.Bold
							lbl.TextSize = unit.Sp(11)
							lbl.Color = a.palette.TextMuted
							return layout.Inset{Right: unit.Dp(10)}.Layout(gtx, lbl.Layout)
						}),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return drawBox(gtx, a.palette.WindowBg, borderCol, 7, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											lbl := material.Body1(a.th, "/")
											lbl.Font = font.Font{Typeface: monoTypeface, Weight: font.Bold}
											lbl.TextSize = unit.Sp(14)
											lbl.Color = a.palette.TextSubtle
											return layout.Inset{Right: unit.Dp(4)}.Layout(gtx, lbl.Layout)
										}),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											ed := material.Editor(a.th, &a.patternEd, "Enter regular expression...")
											ed.Font = font.Font{Typeface: monoTypeface}
											ed.TextSize = unit.Sp(13)
											ed.Color = a.palette.Text
											ed.HintColor = a.palette.TextSubtle
											ed.SelectionColor = a.palette.SelectionBg
											return ed.Layout(gtx)
										}),
										layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											suffix := "/" + a.flags.String()
											lbl := material.Body1(a.th, suffix)
											lbl.Font = font.Font{Typeface: monoTypeface, Weight: font.Bold}
											lbl.TextSize = unit.Sp(13)
											lbl.Color = a.palette.Accent
											return lbl.Layout(gtx)
										}),
									)
								})
							})
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							lbl := material.Body2(a.th, "FLAGS")
							lbl.Font.Weight = font.Bold
							lbl.TextSize = unit.Sp(10.5)
							lbl.Color = a.palette.TextMuted
							return layout.Inset{Right: unit.Dp(6)}.Layout(gtx, lbl.Layout)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.layoutFlagToggle(gtx, &a.flagIClick, "i", "case-insensitive", a.flags.CaseInsensitive)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.layoutFlagToggle(gtx, &a.flagMClick, "m", "multiline", a.flags.Multiline)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.layoutFlagToggle(gtx, &a.flagSClick, "s", "dotall", a.flags.DotAll)
						}),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return drawHRule(gtx, a.palette.Border)
			}),
		)
	})
}

func (a *App) layoutFlagToggle(gtx layout.Context, clk *widget.Clickable, flagChar, desc string, active bool) layout.Dimensions {
	bg := a.palette.SurfaceAlt
	border := a.palette.Border
	fg := a.palette.TextMuted
	if active {
		bg = a.palette.Accent
		border = a.palette.Accent
		fg = a.palette.AccentText
	} else if clk.Hovered() {
		bg = a.palette.SurfaceHover
		fg = a.palette.Text
	}
	return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return drawPill(gtx, bg, border, 6, layout.Inset{Top: 5, Bottom: 5, Left: 9, Right: 9}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Body2(a.th, flagChar)
					lbl.Font = font.Font{Typeface: monoTypeface, Weight: font.Bold}
					lbl.TextSize = unit.Sp(12.5)
					lbl.Color = fg
					return lbl.Layout(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if gtx.Constraints.Max.X < gtx.Dp(60) {
						return layout.Dimensions{}
					}
					lbl := material.Body2(a.th, " "+desc)
					lbl.TextSize = unit.Sp(11)
					lbl.Color = fg
					return lbl.Layout(gtx)
				}),
			)
		})
	})
}

func (a *App) layoutErrorBanner(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return drawBox(gtx, a.palette.ErrorBg, a.palette.ErrorBorder, 7, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Body2(a.th, "REGEX ERROR:")
						lbl.Font.Weight = font.Bold
						lbl.TextSize = unit.Sp(11.5)
						lbl.Color = a.palette.ErrorText
						return layout.Inset{Right: unit.Dp(8)}.Layout(gtx, lbl.Layout)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						lbl := material.Body2(a.th, a.result.Err.Error())
						lbl.Font = font.Font{Typeface: monoTypeface}
						lbl.TextSize = unit.Sp(12)
						lbl.Color = a.palette.ErrorText
						return lbl.Layout(gtx)
					}),
				)
			})
		})
	})
}

func (a *App) layoutWorkspace(gtx layout.Context) layout.Dimensions {
	// Horizontal split on wide windows, vertical stack on narrow windows.
	if gtx.Constraints.Max.X < gtx.Dp(780) {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Flexed(0.55, a.layoutLeftPane),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			layout.Flexed(0.45, a.layoutRightPane),
		)
	}
	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
		layout.Flexed(0.55, a.layoutLeftPane),
		layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
		layout.Flexed(0.45, a.layoutRightPane),
	)
}

func (a *App) layoutLeftPane(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Flexed(0.42, a.layoutSampleCard),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Flexed(0.58, a.layoutHighlightedPreviewCard),
	)
}

func (a *App) layoutSampleCard(gtx layout.Context) layout.Dimensions {
	sample := a.sampleEd.Text()
	lineCount := 0
	if len(sample) > 0 {
		lineCount = strings.Count(sample, "\n") + 1
	}
	meta := fmt.Sprintf("%d lines · %d chars", lineCount, len([]rune(sample)))

	return drawCard(gtx, a.palette, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.layoutCardHeader(gtx, "SAMPLE TEXT", func(gtx layout.Context) layout.Dimensions {
					lbl := material.Body2(a.th, meta)
					lbl.Font = font.Font{Typeface: monoTypeface}
					lbl.TextSize = unit.Sp(11)
					lbl.Color = a.palette.TextMuted
					return lbl.Layout(gtx)
				})
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					ed := material.Editor(a.th, &a.sampleEd, "Paste or type sample text / logs here...")
					ed.Font = font.Font{Typeface: monoTypeface}
					ed.TextSize = unit.Sp(11.3)
					ed.LineHeightScale = 1.55
					ed.Color = a.palette.Text
					ed.HintColor = a.palette.TextSubtle
					ed.SelectionColor = a.palette.SelectionBg
					return ed.Layout(gtx)
				})
			}),
		)
	})
}

func (a *App) layoutHighlightedPreviewCard(gtx layout.Context) layout.Dimensions {
	return drawCard(gtx, a.palette, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.layoutCardHeader(gtx, "HIGHLIGHTED PREVIEW", a.layoutHighlightLegend)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return material.List(a.th, &a.previewList).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(8), Right: unit.Dp(10)}.Layout(gtx, a.layoutHighlightedText)
					})
				})
			}),
		)
	})
}

func (a *App) layoutHighlightLegend(gtx layout.Context) layout.Dimensions {
	children := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.layoutLegendChip(gtx, "Match", a.palette.MatchBg, a.palette.MatchBorder, a.palette.Text)
		}),
	}
	maxLegendGroups := a.result.GroupCount
	if maxLegendGroups > 6 {
		maxLegendGroups = 6
	}
	for g := 1; g <= maxLegendGroups; g++ {
		groupIdx := g
		label := fmt.Sprintf("$%d", groupIdx)
		if groupIdx-1 < len(a.result.GroupNames) && a.result.GroupNames[groupIdx-1] != "" {
			label = fmt.Sprintf("$%d:%s", groupIdx, a.result.GroupNames[groupIdx-1])
		}
		gc := a.palette.GroupColorFor(groupIdx)
		children = append(children,
			layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.layoutLegendChip(gtx, label, gc.BadgeBg, gc.HighlightBorder, gc.BadgeText)
			}),
		)
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
}

func (a *App) layoutLegendChip(gtx layout.Context, label string, bg, border, fg color.NRGBA) layout.Dimensions {
	return drawPill(gtx, bg, border, 4, layout.Inset{Top: 2, Bottom: 2, Left: 5, Right: 5}, func(gtx layout.Context) layout.Dimensions {
		lbl := material.Body2(a.th, label)
		lbl.Font = font.Font{Typeface: monoTypeface, Weight: font.Medium}
		lbl.TextSize = unit.Sp(10.5)
		lbl.Color = fg
		return lbl.Layout(gtx)
	})
}

// layoutHighlightedText renders the sample text using widget.Selectable and paints
// exact inline rounded highlight spans underneath for full matches and capture groups.
func (a *App) layoutHighlightedText(gtx layout.Context) layout.Dimensions {
	sample := a.previewSelectable.Text()
	if sample == "" {
		lbl := material.Body2(a.th, "Sample text is empty.")
		lbl.Color = a.palette.TextSubtle
		return lbl.Layout(gtx)
	}

	textColorMacro := op.Record(gtx.Ops)
	paint.ColorOp{Color: a.palette.Text}.Add(gtx.Ops)
	textMat := textColorMacro.Stop()

	selColorMacro := op.Record(gtx.Ops)
	paint.ColorOp{Color: a.palette.SelectionBg}.Add(gtx.Ops)
	selMat := selColorMacro.Stop()

	// Record selectable text layout first so Regions() has exact shaped glyph bounds.
	macro := op.Record(gtx.Ops)
	dims := a.previewSelectable.Layout(
		gtx,
		a.th.Shaper,
		font.Font{Typeface: monoTypeface},
		unit.Sp(11.3),
		textMat,
		selMat,
	)
	textCall := macro.Stop()

	// Paint highlight spans underneath the text glyphs.
	if a.result.Err == nil && len(a.result.Matches) > 0 {
		var regions []widget.Region
		radius := gtx.Dp(3)

		// Pass 1: Full match spans.
		for _, m := range a.result.Matches {
			if m.RuneStart == m.RuneEnd {
				continue
			}
			regions = a.previewSelectable.Regions(m.RuneStart, m.RuneEnd, regions[:0])
			isSelected := m.Index == a.selectedMatch
			bg := a.palette.MatchBg
			border := a.palette.MatchBorder
			strokeW := float32(gtx.Dp(1))
			padY := 0
			if isSelected {
				bg = a.palette.SelectedMatchBg
				border = a.palette.SelectedBorder
				strokeW = float32(gtx.Dp(2))
				padY = gtx.Dp(1)
			}
			for _, r := range regions {
				rect := expandRect(r.Bounds, 1, padY)
				rr := clip.UniformRRect(rect, radius)
				paint.FillShape(gtx.Ops, bg, rr.Op(gtx.Ops))
				if isSelected {
					paint.FillShape(gtx.Ops, border, clip.Stroke{
						Path:  rr.Path(gtx.Ops),
						Width: strokeW,
					}.Op())
				}
			}
		}

		// Pass 2: Distinct inline highlight spans for capture groups ($1, $2, ...).
		for _, m := range a.result.Matches {
			for _, g := range m.Groups {
				if !g.Matched || g.RuneStart == g.RuneEnd {
					continue
				}
				regions = a.previewSelectable.Regions(g.RuneStart, g.RuneEnd, regions[:0])
				gc := a.palette.GroupColorFor(g.Index)
				for _, r := range regions {
					rect := expandRect(r.Bounds, 0, 0)
					rr := clip.UniformRRect(rect, gtx.Dp(2))
					paint.FillShape(gtx.Ops, gc.HighlightBg, rr.Op(gtx.Ops))
					// Subtle bottom accent bar to clearly distinguish adjacent capture groups.
					underline := image.Rect(rect.Min.X, rect.Max.Y-gtx.Dp(2), rect.Max.X, rect.Max.Y)
					paint.FillShape(gtx.Ops, gc.HighlightBorder, clip.Rect(underline).Op())
				}
			}
		}
	}

	// Replay crisp text glyphs on top of highlight spans.
	textCall.Add(gtx.Ops)
	return dims
}

func (a *App) layoutRightPane(gtx layout.Context) layout.Dimensions {
	return drawCard(gtx, a.palette, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(a.layoutInspectorTabBar),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if a.activeTab == tabReplace {
					return a.layoutReplaceTab(gtx)
				}
				return a.layoutMatchesTab(gtx)
			}),
		)
	})
}

func (a *App) layoutInspectorTabBar(gtx layout.Context) layout.Dimensions {
	matchTabLabel := fmt.Sprintf("Matches (%d)", len(a.result.Matches))
	return drawBox(gtx, a.palette.SurfaceAlt, color.NRGBA{}, 0, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.layoutTabButton(gtx, &a.tabMatchClick, matchTabLabel, a.activeTab == tabMatches)
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.layoutTabButton(gtx, &a.tabReplClick, "Replace", a.activeTab == tabReplace)
								}),
							)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if a.activeTab == tabMatches {
								hint := "Click a row to highlight"
								if a.selectedMatch >= 0 && a.selectedMatch < len(a.result.Matches) {
									m := a.result.Matches[a.selectedMatch]
									hint = fmt.Sprintf("Selected #%d [%d:%d]", m.Index+1, m.ByteStart, m.ByteEnd)
								}
								lbl := material.Body2(a.th, hint)
								lbl.Font = font.Font{Typeface: monoTypeface}
								lbl.TextSize = unit.Sp(11)
								lbl.Color = a.palette.TextMuted
								return lbl.Layout(gtx)
							}
							return a.layoutCopyButton(gtx)
						}),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return drawHRule(gtx, a.palette.Border)
			}),
		)
	})
}

func (a *App) layoutTabButton(gtx layout.Context, clk *widget.Clickable, title string, active bool) layout.Dimensions {
	bg := color.NRGBA{}
	border := color.NRGBA{}
	fg := a.palette.TextMuted
	weight := font.Medium
	if active {
		bg = a.palette.Surface
		border = a.palette.Border
		fg = a.palette.Accent
		weight = font.Bold
	} else if clk.Hovered() {
		bg = a.palette.SurfaceHover
		fg = a.palette.Text
	}
	return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return drawPill(gtx, bg, border, 6, layout.Inset{Top: 5, Bottom: 5, Left: 12, Right: 12}, func(gtx layout.Context) layout.Dimensions {
			lbl := material.Body2(a.th, title)
			lbl.Font.Weight = weight
			lbl.TextSize = unit.Sp(12)
			lbl.Color = fg
			return lbl.Layout(gtx)
		})
	})
}

func (a *App) layoutCopyButton(gtx layout.Context) layout.Dimensions {
	copied := gtx.Now.Before(a.copiedUntil)
	label := "Copy Result"
	bg := a.palette.Accent
	border := a.palette.Accent
	fg := a.palette.AccentText
	if copied {
		label = "Copied!"
		bg = a.palette.SuccessBg
		border = a.palette.SuccessBorder
		fg = a.palette.SuccessText
	}
	return a.copyClick.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return drawPill(gtx, bg, border, 6, layout.Inset{Top: 5, Bottom: 5, Left: 10, Right: 10}, func(gtx layout.Context) layout.Dimensions {
			lbl := material.Body2(a.th, label)
			lbl.Font.Weight = font.Bold
			lbl.TextSize = unit.Sp(11.5)
			lbl.Color = fg
			return lbl.Layout(gtx)
		})
	})
}

func (a *App) layoutMatchesTab(gtx layout.Context) layout.Dimensions {
	if a.result.Err != nil {
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			lbl := material.Body2(a.th, "Fix the regex syntax error above to inspect matches.")
			lbl.Color = a.palette.ErrorText
			return lbl.Layout(gtx)
		})
	}
	if len(a.result.Matches) == 0 {
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			lbl := material.Body2(a.th, "No matches found for the current pattern.")
			lbl.Color = a.palette.TextMuted
			return lbl.Layout(gtx)
		})
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return drawBox(gtx, a.palette.Surface, color.NRGBA{}, 0, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min.X = gtx.Dp(34)
									lbl := material.Body2(a.th, "#")
									lbl.Font.Weight = font.Bold
									lbl.TextSize = unit.Sp(11)
									lbl.Color = a.palette.TextSubtle
									return lbl.Layout(gtx)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min.X = gtx.Dp(74)
									lbl := material.Body2(a.th, "SPAN")
									lbl.Font.Weight = font.Bold
									lbl.TextSize = unit.Sp(11)
									lbl.Color = a.palette.TextSubtle
									return lbl.Layout(gtx)
								}),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									lbl := material.Body2(a.th, "MATCH & CAPTURE GROUPS")
									lbl.Font.Weight = font.Bold
									lbl.TextSize = unit.Sp(11)
									lbl.Color = a.palette.TextSubtle
									return lbl.Layout(gtx)
								}),
							)
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return drawHRule(gtx, a.palette.Border)
					}),
				)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return material.List(a.th, &a.matchesList).Layout(gtx, len(a.result.Matches), func(gtx layout.Context, i int) layout.Dimensions {
				return a.layoutMatchRow(gtx, i)
			})
		}),
	)
}

func (a *App) layoutMatchRow(gtx layout.Context, i int) layout.Dimensions {
	m := a.result.Matches[i]
	selected := i == a.selectedMatch
	clk := &a.matchClicks[i]

	bg := a.palette.Surface
	if i%2 == 1 {
		bg = a.palette.RowAlt
	}
	if clk.Hovered() {
		bg = a.palette.SurfaceHover
	}
	if selected {
		bg = a.palette.RowSelected
	}

	return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return drawBox(gtx, bg, color.NRGBA{}, 0, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					macro := op.Record(gtx.Ops)
					dims := layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							// Primary match row: #index, [start:end], full match text
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Start}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min.X = gtx.Dp(34)
										lbl := material.Body2(a.th, fmt.Sprintf("#%d", m.Index+1))
										lbl.Font = font.Font{Typeface: monoTypeface, Weight: font.Bold}
										lbl.TextSize = unit.Sp(11.5)
										if selected {
											lbl.Color = a.palette.Accent
										} else {
											lbl.Color = a.palette.TextMuted
										}
										return lbl.Layout(gtx)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min.X = gtx.Dp(74)
										lbl := material.Body2(a.th, fmt.Sprintf("[%d:%d]", m.ByteStart, m.ByteEnd))
										lbl.Font = font.Font{Typeface: monoTypeface}
										lbl.TextSize = unit.Sp(11)
										lbl.Color = a.palette.TextSubtle
										return lbl.Layout(gtx)
									}),
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										display := sanitizeInline(m.Text)
										if display == "" {
											display = "(empty match)"
										}
										lbl := material.Body2(a.th, display)
										lbl.Font = font.Font{Typeface: monoTypeface, Weight: font.Medium}
										lbl.TextSize = unit.Sp(11.5)
										lbl.MaxLines = 2
										lbl.Color = a.palette.Text
										return lbl.Layout(gtx)
									}),
								)
							}),
							// Capture groups chips (2-column compact table for clean alignment)
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if len(m.Groups) == 0 {
									return layout.Dimensions{}
								}
								return layout.Inset{Top: unit.Dp(6), Left: unit.Dp(34)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return a.layoutGroupGrid(gtx, m.Groups)
								})
							}),
						)
					})
					call := macro.Stop()
					if selected && dims.Size.Y > 0 {
						paint.FillShape(gtx.Ops, a.palette.Accent, clip.Rect(image.Rect(0, 0, gtx.Dp(3), dims.Size.Y)).Op())
					}
					call.Add(gtx.Ops)
					return dims
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return drawHRule(gtx, a.palette.Border)
				}),
			)
		})
	})
}

func (a *App) layoutGroupGrid(gtx layout.Context, groups []CaptureGroup) layout.Dimensions {
	rows := make([]layout.FlexChild, 0, (len(groups)+1)/2*2)
	for i := 0; i < len(groups); i += 2 {
		leftGroup := groups[i]
		hasRight := i+1 < len(groups)
		var rightGroup CaptureGroup
		if hasRight {
			rightGroup = groups[i+1]
		}
		rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return a.layoutGroupItem(gtx, leftGroup)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if !hasRight {
						return layout.Dimensions{}
					}
					return a.layoutGroupItem(gtx, rightGroup)
				}),
			)
		}))
		if i+2 < len(groups) {
			rows = append(rows, layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout))
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (a *App) layoutGroupItem(gtx layout.Context, g CaptureGroup) layout.Dimensions {
	gc := a.palette.GroupColorFor(g.Index)
	tag := fmt.Sprintf("$%d", g.Index)
	if g.Name != "" {
		tag = fmt.Sprintf("$%d %s", g.Index, g.Name)
	}
	val := sanitizeInline(g.Text)
	valColor := a.palette.Text
	if !g.Matched {
		val = "(unmatched)"
		valColor = a.palette.TextSubtle
	} else if val == "" {
		val = `""`
		valColor = a.palette.TextSubtle
	}

	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return drawPill(gtx, gc.BadgeBg, color.NRGBA{}, 4, layout.Inset{Top: 2, Bottom: 2, Left: 5, Right: 5}, func(gtx layout.Context) layout.Dimensions {
				lbl := material.Body2(a.th, tag)
				lbl.Font = font.Font{Typeface: monoTypeface, Weight: font.Bold}
				lbl.TextSize = unit.Sp(10.5)
				lbl.Color = gc.BadgeText
				return lbl.Layout(gtx)
			})
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			lbl := material.Body2(a.th, val)
			lbl.Font = font.Font{Typeface: monoTypeface}
			lbl.TextSize = unit.Sp(11)
			lbl.MaxLines = 1
			lbl.Color = valColor
			return lbl.Layout(gtx)
		}),
	)
}

func (a *App) layoutReplaceTab(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(10), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Body2(a.th, "REPLACEMENT TEMPLATE")
						lbl.Font.Weight = font.Bold
						lbl.TextSize = unit.Sp(11)
						lbl.Color = a.palette.TextMuted
						return lbl.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Body2(a.th, "Supports $0, $1, $2, $name, $$")
						lbl.Font = font.Font{Typeface: monoTypeface}
						lbl.TextSize = unit.Sp(10.5)
						lbl.Color = a.palette.TextSubtle
						return lbl.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				borderCol := a.palette.Border
				if gtx.Focused(&a.replaceEd) {
					borderCol = a.palette.Accent
				}
				return drawBox(gtx, a.palette.WindowBg, borderCol, 7, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.Y = gtx.Dp(54)
					gtx.Constraints.Max.Y = gtx.Dp(96)
					return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						ed := material.Editor(a.th, &a.replaceEd, "Replacement template, e.g. [$status] $method $path")
						ed.Font = font.Font{Typeface: monoTypeface}
						ed.TextSize = unit.Sp(12.5)
						ed.LineHeightScale = 1.4
						ed.Color = a.palette.Text
						ed.HintColor = a.palette.TextSubtle
						ed.SelectionColor = a.palette.SelectionBg
						return ed.Layout(gtx)
					})
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Body2(a.th, "REPLACED OUTPUT PREVIEW")
						lbl.Font.Weight = font.Bold
						lbl.TextSize = unit.Sp(11)
						lbl.Color = a.palette.TextMuted
						return lbl.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Body2(a.th, fmt.Sprintf("%d chars", len([]rune(a.result.Replaced))))
						lbl.Font = font.Font{Typeface: monoTypeface}
						lbl.TextSize = unit.Sp(11)
						lbl.Color = a.palette.TextSubtle
						return lbl.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return drawBox(gtx, a.palette.WindowBg, a.palette.Border, 7, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return material.List(a.th, &a.replacedList).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
							return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(6), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								textColorMacro := op.Record(gtx.Ops)
								paint.ColorOp{Color: a.palette.Text}.Add(gtx.Ops)
								textMat := textColorMacro.Stop()

								selColorMacro := op.Record(gtx.Ops)
								paint.ColorOp{Color: a.palette.SelectionBg}.Add(gtx.Ops)
								selMat := selColorMacro.Stop()

								return a.replacedSelectable.Layout(
									gtx,
									a.th.Shaper,
									font.Font{Typeface: monoTypeface},
									unit.Sp(12),
									textMat,
									selMat,
								)
							})
						})
					})
				})
			}),
		)
	})
}

func (a *App) layoutStatusBar(gtx layout.Context) layout.Dimensions {
	dotColor := a.palette.SuccessText
	statusText := fmt.Sprintf("%d matches", len(a.result.Matches))
	if len(a.result.Matches) == 1 {
		statusText = "1 match"
	}
	if a.result.Err != nil {
		dotColor = a.palette.ErrorText
		statusText = "Invalid regex"
	}

	groupText := fmt.Sprintf("%d capture groups", a.result.GroupCount)
	if a.result.GroupCount == 1 {
		groupText = "1 capture group"
	}
	if a.result.TotalCaptures > 0 {
		groupText = fmt.Sprintf("%s (%d captures)", groupText, a.result.TotalCaptures)
	}

	timeText := FormatDuration(a.result.Duration)
	flagsStr := a.flags.String()
	if flagsStr == "" {
		flagsStr = "none"
	}

	return drawBox(gtx, a.palette.SurfaceAlt, color.NRGBA{}, 0, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return drawHRule(gtx, a.palette.Border)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return drawStatusDot(gtx, dotColor, unit.Dp(8))
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(7)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									lbl := material.Body2(a.th, statusText)
									lbl.Font.Weight = font.Bold
									lbl.TextSize = unit.Sp(11.5)
									lbl.Color = a.palette.Text
									return lbl.Layout(gtx)
								}),
								layout.Rigid(a.layoutStatusSep),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									lbl := material.Body2(a.th, groupText)
									lbl.TextSize = unit.Sp(11.5)
									lbl.Color = a.palette.TextMuted
									return lbl.Layout(gtx)
								}),
								layout.Rigid(a.layoutStatusSep),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									lbl := material.Body2(a.th, "Exec: "+timeText)
									lbl.Font = font.Font{Typeface: monoTypeface}
									lbl.TextSize = unit.Sp(11.5)
									lbl.Color = a.palette.TextMuted
									return lbl.Layout(gtx)
								}),
							)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									lbl := material.Body2(a.th, "Flags: "+flagsStr)
									lbl.Font = font.Font{Typeface: monoTypeface}
									lbl.TextSize = unit.Sp(11)
									lbl.Color = a.palette.TextMuted
									return lbl.Layout(gtx)
								}),
								layout.Rigid(a.layoutStatusSep),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									themeName := "Light"
									if a.dark {
										themeName = "Dark"
									}
									lbl := material.Body2(a.th, "Theme: "+themeName+" · Go RE2")
									lbl.TextSize = unit.Sp(11)
									lbl.Color = a.palette.TextSubtle
									return lbl.Layout(gtx)
								}),
							)
						}),
					)
				})
			}),
		)
	})
}

func (a *App) layoutStatusSep(gtx layout.Context) layout.Dimensions {
	lbl := material.Body2(a.th, "·")
	lbl.TextSize = unit.Sp(12)
	lbl.Color = a.palette.BorderStrong
	return layout.Inset{Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx, lbl.Layout)
}

func (a *App) layoutCardHeader(gtx layout.Context, title string, right layout.Widget) layout.Dimensions {
	return drawBox(gtx, a.palette.SurfaceAlt, color.NRGBA{}, 0, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(12), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							lbl := material.Body2(a.th, title)
							lbl.Font.Weight = font.Bold
							lbl.TextSize = unit.Sp(11)
							lbl.Color = a.palette.TextMuted
							return lbl.Layout(gtx)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if right == nil {
								return layout.Dimensions{}
							}
							return right(gtx)
						}),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return drawHRule(gtx, a.palette.Border)
			}),
		)
	})
}

func (a *App) layoutPillButton(gtx layout.Context, clk *widget.Clickable, label string, active, mono bool) layout.Dimensions {
	bg := a.palette.SurfaceAlt
	border := a.palette.Border
	fg := a.palette.TextMuted
	weight := font.Medium
	if active {
		bg = a.palette.AccentSoft
		border = a.palette.Accent
		fg = a.palette.AccentSoftText
		weight = font.Bold
	} else if clk.Hovered() {
		bg = a.palette.SurfaceHover
		fg = a.palette.Text
	}
	return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return drawPill(gtx, bg, border, 6, layout.Inset{Top: 5, Bottom: 5, Left: 9, Right: 9}, func(gtx layout.Context) layout.Dimensions {
			lbl := material.Body2(a.th, label)
			if mono {
				lbl.Font = font.Font{Typeface: monoTypeface, Weight: weight}
			} else {
				lbl.Font.Weight = weight
			}
			lbl.TextSize = unit.Sp(11.5)
			lbl.Color = fg
			return lbl.Layout(gtx)
		})
	})
}

// Drawing helpers

func drawCard(gtx layout.Context, p Palette, content layout.Widget) layout.Dimensions {
	radius := gtx.Dp(8)
	macro := op.Record(gtx.Ops)
	dims := content(gtx)
	call := macro.Stop()

	rect := image.Rectangle{Max: dims.Size}
	rr := clip.UniformRRect(rect, radius)
	paint.FillShape(gtx.Ops, p.Surface, rr.Op(gtx.Ops))

	stack := rr.Push(gtx.Ops)
	call.Add(gtx.Ops)
	stack.Pop()

	paint.FillShape(gtx.Ops, p.Border, clip.Stroke{
		Path:  rr.Path(gtx.Ops),
		Width: float32(gtx.Dp(1)),
	}.Op())
	return dims
}

func drawBox(gtx layout.Context, bg, border color.NRGBA, radiusDp unit.Dp, content layout.Widget) layout.Dimensions {
	radius := gtx.Dp(radiusDp)
	macro := op.Record(gtx.Ops)
	dims := content(gtx)
	call := macro.Stop()

	rect := image.Rectangle{Max: dims.Size}
	rr := clip.UniformRRect(rect, radius)
	if bg.A > 0 {
		paint.FillShape(gtx.Ops, bg, rr.Op(gtx.Ops))
	}
	if radius > 0 {
		stack := rr.Push(gtx.Ops)
		call.Add(gtx.Ops)
		stack.Pop()
	} else {
		call.Add(gtx.Ops)
	}
	if border.A > 0 {
		paint.FillShape(gtx.Ops, border, clip.Stroke{
			Path:  rr.Path(gtx.Ops),
			Width: float32(gtx.Dp(1)),
		}.Op())
	}
	return dims
}

func drawPill(gtx layout.Context, bg, border color.NRGBA, radiusDp unit.Dp, inset layout.Inset, content layout.Widget) layout.Dimensions {
	return drawBox(gtx, bg, border, radiusDp, func(gtx layout.Context) layout.Dimensions {
		return inset.Layout(gtx, content)
	})
}

func drawHRule(gtx layout.Context, col color.NRGBA) layout.Dimensions {
	h := max(1, gtx.Dp(1))
	sz := image.Pt(gtx.Constraints.Max.X, h)
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rectangle{Max: sz}).Op())
	return layout.Dimensions{Size: sz}
}

func drawVRule(gtx layout.Context, col color.NRGBA, height unit.Dp) layout.Dimensions {
	w := max(1, gtx.Dp(1))
	sz := image.Pt(w, gtx.Dp(height))
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rectangle{Max: sz}).Op())
	return layout.Dimensions{Size: sz}
}

func drawStatusDot(gtx layout.Context, col color.NRGBA, size unit.Dp) layout.Dimensions {
	d := gtx.Dp(size)
	sz := image.Pt(d, d)
	rr := clip.UniformRRect(image.Rectangle{Max: sz}, d/2)
	paint.FillShape(gtx.Ops, col, rr.Op(gtx.Ops))
	return layout.Dimensions{Size: sz}
}

func expandRect(r image.Rectangle, dx, dy int) image.Rectangle {
	return image.Rect(r.Min.X-dx, r.Min.Y-dy, r.Max.X+dx, r.Max.Y+dy)
}

func sanitizeInline(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "↵")
	s = strings.ReplaceAll(s, "\n", "↵")
	s = strings.ReplaceAll(s, "\t", "→")
	return s
}
