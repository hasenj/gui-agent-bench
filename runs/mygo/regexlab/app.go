package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AppState holds all reactive state for a regexlab window.
type AppState struct {
	presetName    *ui.Signal[string]
	pattern       *ui.Signal[string]
	flagI         *ui.Signal[bool]
	flagM         *ui.Signal[bool]
	flagS         *ui.Signal[bool]
	sampleText    *ui.Signal[string]
	replacement   *ui.Signal[string]
	activeTab     *ui.Signal[int] // 0 = Matches, 1 = Replace
	selectedMatch *ui.Signal[int] // -1 = none
	copied        *ui.Signal[bool]
	splitH        *ui.Signal[float32]
	splitV        *ui.Signal[float32]
}

func newAppState() *AppState {
	p := Presets[0]
	return &AppState{
		presetName:    ui.NewSignal(p.Name),
		pattern:       ui.NewSignal(p.Pattern),
		flagI:         ui.NewSignal(p.Flags.CaseInsensitive),
		flagM:         ui.NewSignal(p.Flags.Multiline),
		flagS:         ui.NewSignal(p.Flags.DotAll),
		sampleText:    ui.NewSignal(p.SampleText),
		replacement:   ui.NewSignal(p.Replacement),
		activeTab:     ui.NewSignal(0),
		selectedMatch: ui.NewSignal(-1),
		copied:        ui.NewSignal(false),
		splitH:        ui.NewSignal[float32](55),
		splitV:        ui.NewSignal[float32](44),
	}
}

func (st *AppState) applyPreset(name string) {
	p, ok := FindPreset(name)
	if !ok {
		return
	}
	st.pattern.Set(p.Pattern)
	st.flagI.Set(p.Flags.CaseInsensitive)
	st.flagM.Set(p.Flags.Multiline)
	st.flagS.Set(p.Flags.DotAll)
	st.sampleText.Set(p.SampleText)
	st.replacement.Set(p.Replacement)
	st.selectedMatch.Set(-1)
}

func regexLabView(st *AppState) func() {
	return func() {
		c := ui.Current()
		light := appLightTheme()
		dark := appDarkTheme()
		c.SetThemes(light, dark)

		// Apply preset whenever the user changes the preset selector.
		ui.Watch(st.presetName.Get, func(name, prev string) {
			if prev != "" && name != prev {
				st.applyPreset(name)
			}
		})

		// Live regex evaluation memo shared across preview, inspector, and status bar.
		eval := ui.NewMemoFunc(func() EvalResult {
			flags := Flags{
				CaseInsensitive: st.flagI.Get(),
				Multiline:       st.flagM.Get(),
				DotAll:          st.flagS.Get(),
			}
			return Evaluate(st.pattern.Get(), flags, st.sampleText.Get(), st.replacement.Get())
		}, nil)

		// Clear selection if matches shrink below the selected index.
		ui.Watch(func() int { return len(eval.Get().Matches) }, func(n, _ int) {
			if sel := st.selectedMatch.Peek(); sel >= n {
				st.selectedMatch.Set(-1)
			}
		})

		// Pre-computed inline highlight spans for the preview pane.
		previewSpans := ui.NewMemoFunc(func() []ui.Span {
			res := eval.Get()
			txt := st.sampleText.Get()
			if len(txt) == 0 {
				return []ui.Span{{
					Text:  "Enter sample text above to inspect live matches...",
					Style: s.TextColor(s.Palette.TextMuted),
				}}
			}
			if !res.Valid || len(res.Matches) == 0 {
				return []ui.Span{{Text: txt}}
			}
			segs := BuildHighlightSegments(txt, res.Matches, st.selectedMatch.Get())
			spans := make([]ui.Span, 0, len(segs))
			for _, seg := range segs {
				if seg.MatchIdx < 0 {
					spans = append(spans, ui.Span{Text: seg.Text})
					continue
				}
				var stAttr s.Attr
				if seg.Selected {
					if seg.GroupIdx > 0 {
						stAttr = s.Of(
							s.TextBackground(groupBg(seg.GroupIdx)),
							s.TextColor(groupFg(seg.GroupIdx)),
							s.Underline(true),
							s.DecorationColor(s.Palette.Accent),
							s.DecorationThickness(2),
							s.FontWeight(s.Bold),
						)
					} else {
						stAttr = s.Of(
							s.TextBackground(colSelectedBg),
							s.TextColor(colSelectedFg),
							s.Underline(true),
							s.DecorationColor(s.Palette.Accent),
							s.DecorationThickness(2),
							s.FontWeight(s.Semibold),
						)
					}
				} else {
					stAttr = s.Of(
						s.TextBackground(groupBg(seg.GroupIdx)),
						s.TextColor(groupFg(seg.GroupIdx)),
						s.FontWeight(s.Medium),
					)
				}
				spans = append(spans, ui.Span{
					Text:  seg.Text,
					Style: stAttr,
				})
			}
			return spans
		}, nil)

		isSelectedMatch := ui.NewSelector(st.selectedMatch)

		ui.Column().Style(stRoot).Children(func() {
			// 1. Top Toolbar: Branding, Preset Selector, Light/Dark Mode Toggle
			ui.Row().Style(stToolbar).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Box().Style(
						s.Padding(3, 8),
						s.Radius(6),
						s.Background(colBrandBg),
					).Children(func() {
						ui.Text("/.*/").Style(
							s.Font("monospace"),
							s.FontSize(12),
							s.FontWeight(s.Bold),
							s.TextColor(colBrandFg),
						)
					})
					ui.Text("regexlab").Style(
						s.FontSize(15),
						s.FontWeight(s.Bold),
						s.LetterSpacing(-0.2),
					)
				})

				ui.Divider().Style(s.Height(18))

				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text("Preset").Style(
						s.FontSize(12),
						s.FontWeight(s.Medium),
						s.TextColor(s.Palette.TextMuted),
					)
					ui.Select(st.presetName, PresetNames()).
						Label("Preset").
						Style(s.Width(190))
				})

				ui.Spacer()

				ui.Button(func() string {
					if c.Theme().Dark {
						return "Light Mode"
					}
					return "Dark Mode"
				}).Label("Toggle Theme").OnClick(func() {
					if c.Theme().Dark {
						c.SetTheme(light)
					} else {
						c.SetTheme(dark)
					}
				}).Style(s.FontSize(12), s.Padding(5, 11))
			})

			// 2. Pattern & Flags Bar
			ui.Row().Style(stPatternBar).Children(func() {
				ui.Text("Pattern").Style(
					s.FontSize(12),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.TextMuted),
					s.NoShrink(true),
				)

				// Delimited monospace regex input
				ui.Row().Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Gap(6),
					s.Padding(2, 10),
					s.Radius(6),
					s.Background(colCodeBg),
					s.BorderWidth(1),
					s.BorderColor(func() s.Color {
						if !eval.Get().Valid {
							return s.Palette.Danger
						}
						return s.Palette.Border
					}),
					s.FocusWithin(s.BorderColor(s.Palette.Accent)),
				).Children(func() {
					ui.Text("/").Style(
						s.Font("monospace"),
						s.FontSize(15),
						s.FontWeight(s.Bold),
						s.TextColor(s.Palette.TextMuted),
						s.NoShrink(true),
					)
					ui.TextInput(st.pattern).
						Placeholder("Enter regular expression...").
						Autocorrect(false).
						Capitalize(ui.CapitalizeNone).
						Label("Regex Pattern").
						Style(
							s.Grow(1),
							s.MinWidth(0),
							s.Font("monospace"),
							s.FontSize(13),
							s.Background(s.Transparent),
							s.BorderWidth(0),
							s.Padding(4, 2),
						)
					ui.Text("/").Style(
						s.Font("monospace"),
						s.FontSize(15),
						s.FontWeight(s.Bold),
						s.TextColor(s.Palette.TextMuted),
						s.NoShrink(true),
					)
					ui.Text(func() string {
						f := Flags{
							CaseInsensitive: st.flagI.Get(),
							Multiline:       st.flagM.Get(),
							DotAll:          st.flagS.Get(),
						}
						if s := f.Short(); s != "—" {
							return s
						}
						return ""
					}).Style(
						s.Font("monospace"),
						s.FontSize(12.5),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.Accent),
						s.NoShrink(true),
					)
				})

				// Interactive flag toggles: i, m, s
				flagToggleStyle := s.Of(
					s.Font("monospace"),
					s.FontWeight(s.Bold),
					s.MinWidth(30),
					s.Checked(s.Background(colBrandBg), s.TextColor(colBrandFg)),
				)
				ui.ToggleGroup(func() {
					ui.Toggle(st.flagI, "i").
						Label("Flag i").
						Tooltip("Case-insensitive (?i)").
						Style(flagToggleStyle)
					ui.Toggle(st.flagM, "m").
						Label("Flag m").
						Tooltip("Multiline ^ and $ (?m)").
						Style(flagToggleStyle)
					ui.Toggle(st.flagS, "s").
						Label("Flag s").
						Tooltip("Dot matches newline (?s)").
						Style(flagToggleStyle)
				}).Label("Regex Flags")
			})

			// 2b. Inline Error Banner (only mounted when regex is invalid)
			ui.Show(func() bool { return !eval.Get().Valid }, func() {
				ui.Row().Style(stErrorBanner).Children(func() {
					ui.Box().Style(
						s.Padding(2, 6),
						s.Radius(4),
						s.Background(s.Palette.Danger),
					).Children(func() {
						ui.Text("ERROR").Style(
							s.FontSize(10),
							s.FontWeight(s.Bold),
							s.TextColor(s.Hex("#FFFFFF")),
						)
					})
					ui.Text(func() string { return eval.Get().Err }).Style(
						s.Font("monospace"),
						s.FontSize(12),
						s.TextColor(colErrText),
						s.Grow(1),
						s.MinWidth(0),
					)
				})
			})

			// 3. Split-Pane Live Workspace
			leftPane := func() {
				ui.SplitVerticalPercent(st.splitV,
					// Top-left: Editable Sample Text
					func() {
						ui.Column().Style(stPane).Children(func() {
							ui.Row().Style(stPaneHeader).Children(func() {
								ui.Text("SAMPLE TEXT").Style(stSectionLabel)
								ui.Spacer()
								ui.Text(func() string {
									txt := st.sampleText.Get()
									lines := 0
									if len(txt) > 0 {
										lines = strings.Count(txt, "\n") + 1
									}
									return fmt.Sprintf("%d lines · %d chars", lines, len([]rune(txt)))
								}).Style(
									s.Font("monospace"),
									s.FontSize(11),
									s.TextColor(s.Palette.TextMuted),
								)
							})
							ui.Box().Style(
								s.Grow(1),
								s.MinHeight(0),
								s.Padding(10),
								s.Background(colCodeBg),
							).Children(func() {
								ui.TextArea(st.sampleText).
									Placeholder("Paste or type sample text or log lines...").
									Autocorrect(false).
									Capitalize(ui.CapitalizeNone).
									Label("Sample Text").
									Style(
										s.Width(s.Fill),
										s.Height(s.Fill),
										s.MinHeight(0),
										s.Font("monospace"),
										s.FontSize(12.5),
										s.LineHeight(1.5),
										s.Background(colCodeBg),
										s.BorderWidth(0),
										s.Padding(2),
									)
							})
						})
					},
					// Bottom-left: Live Highlighted Preview
					func() {
						ui.Column().Style(stPane).Children(func() {
							ui.Row().Style(stPaneHeader).Children(func() {
								ui.Text("HIGHLIGHTED PREVIEW").Style(stSectionLabel)
								ui.Spacer()
								// Color legend chips for full match + capture groups
								ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
									legendChip("Match", 0)
									for g := 1; g <= 6; g++ {
										gIdx := g
										ui.Show(func() bool { return eval.Get().GroupCount >= gIdx }, func() {
											legendChip(fmt.Sprintf("$%d", gIdx), gIdx)
										})
									}
								})
							})
							ui.ScrollView().Style(
								s.Grow(1),
								s.MinHeight(0),
								s.Background(colCodeBg),
							).Children(func() {
								ui.Box().Style(s.Width(s.Fill), s.Padding(12)).Selectable().Children(func() {
									ui.Spans(previewSpans).Style(stMonoText, s.Width(s.Fill))
								})
							})
						})
					},
				).Limits(ui.SplitLimits{FirstMin: 120, SecondMin: 140}).
					Reset(44).
					Label("Sample and Preview split").
					Style(s.Width(s.Fill), s.Height(s.Fill))
			}

			rightPane := func() {
				ui.Column().Style(stPane).Children(func() {
					// Tab Header Row
					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(6, 12),
						s.Gap(10),
						s.Align(s.Center),
						s.Background(colPaneHead),
						s.BorderWidth(0, 0, 1, 0),
						s.BorderColor(s.Palette.Border),
					).Children(func() {
						ui.Tabs(st.activeTab, "Matches", "Replace")
						ui.Spacer()
						ui.Box().Style(
							s.Padding(2, 8),
							s.Radius(999),
							s.Background(colPillBg),
						).Children(func() {
							ui.Text(func() string {
								res := eval.Get()
								if !res.Valid {
									return "Invalid"
								}
								n := len(res.Matches)
								if n == 1 {
									return "1 match"
								}
								return fmt.Sprintf("%d matches", n)
							}).Style(
								s.Font("monospace"),
								s.FontSize(11),
								s.FontWeight(s.Semibold),
								s.TextColor(s.Palette.Text),
							)
						})
					})

					// Tab Panels
					matchesPanel := func() {
						ui.Column().Style(stPane).Children(func() {
							ui.Show(func() bool {
								res := eval.Get()
								return !res.Valid || len(res.Matches) == 0
							}, func() {
								ui.Column().Style(
									s.Grow(1),
									s.Align(s.Center),
									s.Justify(s.Center),
									s.Padding(24),
									s.Gap(6),
								).Children(func() {
									ui.Text(func() string {
										res := eval.Get()
										if !res.Valid {
											return "Invalid regular expression"
										}
										if res.Empty {
											return "Enter a regex pattern above"
										}
										return "No matches found"
									}).Style(
										s.FontSize(14),
										s.FontWeight(s.Semibold),
										s.TextColor(s.Palette.TextMuted),
									)
									ui.Text(func() string {
										if !eval.Get().Valid {
											return "Fix the syntax error in the pattern bar to inspect matches."
										}
										return "Edit the pattern, flags, or sample text to see live capture groups."
									}).Style(
										s.FontSize(12),
										s.TextColor(s.Palette.TextMuted),
									)
								})
							}, func() {
								matchesMemo := ui.NewMemoFunc(func() []Match {
									return eval.Get().Matches
								}, nil)
								ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
									ui.Column().Style(s.Width(s.Fill), s.Padding(10), s.Gap(8)).Children(func() {
										ui.For(matchesMemo, func(m Match) int { return m.Index }, func(m Match) {
											matchIdx := m.Index
											ui.Column().
												Label(fmt.Sprintf("Match #%d", matchIdx+1)).
												Style(
													stMatchCard,
													s.When(func() bool { return isSelectedMatch.Is(matchIdx) }, stMatchCardSelected),
												).
												OnClick(func() {
													if st.selectedMatch.Peek() == matchIdx {
														st.selectedMatch.Set(-1)
													} else {
														st.selectedMatch.Set(matchIdx)
													}
												}).
												Children(func() {
													// Top row: #index, [start:end], full match preview
													ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
														ui.Box().Style(
															s.Padding(2, 6),
															s.Radius(4),
															s.Background(colMatchBg),
															s.NoShrink(true),
														).Children(func() {
															ui.Text(fmt.Sprintf("#%d", matchIdx+1)).Style(
																s.Font("monospace"),
																s.FontSize(11),
																s.FontWeight(s.Bold),
																s.TextColor(colMatchFg),
															)
														})
														ui.Text(fmt.Sprintf("[%d:%d]", m.Start, m.End)).Style(
															s.Font("monospace"),
															s.FontSize(11),
															s.TextColor(s.Palette.TextMuted),
															s.NoShrink(true),
														)
														ui.Text(compactPreview(m.Text, 80)).Style(
															s.Font("monospace"),
															s.FontSize(12),
															s.FontWeight(s.Medium),
															s.SingleLine(true),
															s.Grow(1),
															s.MinWidth(0),
														)
													})

													// Capture groups list ($1, $2, ...)
													if len(m.Groups) > 0 {
														ui.Row().Style(
															s.Wrap(true),
															s.GapX(6),
															s.GapY(5),
															s.Width(s.Fill),
														).Children(func() {
															for _, g := range m.Groups {
																groupChip(g)
															}
														})
													}
												})
										})
									})
								})
							})
						})
					}

					replacePanel := func() {
						ui.Column().Style(stPane).Children(func() {
							// Replacement template input block
							ui.Column().Style(
								s.Width(s.Fill),
								s.Padding(12),
								s.Gap(6),
								s.Background(colToolbarBg),
								s.BorderWidth(0, 0, 1, 0),
								s.BorderColor(s.Palette.Border),
							).Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
									ui.Text("REPLACEMENT TEMPLATE").Style(stSectionLabel)
									ui.Spacer()
									ui.Text("Supports $0, $1, $2, ${name}, $$").Style(
										s.Font("monospace"),
										s.FontSize(10.5),
										s.TextColor(s.Palette.TextMuted),
									)
								})
								ui.TextInput(st.replacement).
									Placeholder("Replacement template (e.g. [$4] $2 $3)...").
									Autocorrect(false).
									Capitalize(ui.CapitalizeNone).
									Label("Replacement Template").
									Style(
										s.Width(s.Fill),
										s.Font("monospace"),
										s.FontSize(12.5),
									)
							})

							// Replaced output header + Copy Result button
							ui.Row().Style(stPaneHeader).Children(func() {
								ui.Text("REPLACED OUTPUT").Style(stSectionLabel)
								ui.Spacer()
								ui.PrimaryButton(func() string {
									if st.copied.Get() {
										return "Copied!"
									}
									return "Copy Result"
								}).Label("Copy Result").
									Disabled(func() bool { return !eval.Get().Valid }).
									OnClick(func() {
										out := eval.Peek().Replaced
										c.WriteClipboard(out)
										st.copied.Set(true)
										c.Toast("Copied replaced output to clipboard")
										c.After(1800*time.Millisecond, func() {
											st.copied.Set(false)
										})
									}).Style(s.FontSize(12), s.Padding(4, 12))
							})

							// Live replaced preview
							ui.ScrollView().Style(
								s.Grow(1),
								s.MinHeight(0),
								s.Background(colCodeBg),
							).Children(func() {
								ui.Box().Style(s.Width(s.Fill), s.Padding(12)).Selectable().Children(func() {
									ui.Text(func() string {
										res := eval.Get()
										if !res.Valid {
											return "Fix the regex syntax error to preview replaced output."
										}
										return res.Replaced
									}).Style(
										stMonoText,
										s.Width(s.Fill),
										s.TextColor(func() s.Color {
											if !eval.Get().Valid {
												return s.Palette.TextMuted
											}
											return s.Palette.Text
										}),
									)
								})
							})
						})
					}

					ui.TabPanels(st.activeTab, matchesPanel, replacePanel).
						Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
				})
			}

			ui.SplitPercent(st.splitH, leftPane, rightPane).
				Limits(ui.SplitLimits{FirstMin: 340, SecondMin: 320}).
				Reset(55).
				Label("Workspace split").
				Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))

			// 4. Summary Status Bar
			ui.Row().Style(stStatusBar).Children(func() {
				// Status indicator dot + validity
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Box().Style(
						s.Width(8),
						s.Height(8),
						s.Radius(999),
						s.Background(func() s.Color {
							res := eval.Get()
							if !res.Valid {
								return s.Palette.Danger
							}
							if res.Empty {
								return s.Palette.Warning
							}
							return s.Palette.Success
						}),
					)
					ui.Text(func() string {
						res := eval.Get()
						if !res.Valid {
							return "Invalid regex"
						}
						if res.Empty {
							return "Empty pattern"
						}
						return "Valid"
					}).Style(s.FontSize(11.5), s.FontWeight(s.Semibold))
				})

				ui.Divider().Style(s.Height(14))

				// Live match count
				ui.Text(func() string {
					res := eval.Get()
					if !res.Valid {
						return "Matches: —"
					}
					return fmt.Sprintf("Matches: %d", len(res.Matches))
				}).Style(s.Font("monospace"), s.FontSize(11.5))

				ui.Divider().Style(s.Height(14))

				// Live capture group count
				ui.Text(func() string {
					res := eval.Get()
					if !res.Valid {
						return "Groups: —"
					}
					return fmt.Sprintf("Groups: %d", res.GroupCount)
				}).Style(s.Font("monospace"), s.FontSize(11.5))

				ui.Divider().Style(s.Height(14))

				// Live execution time
				ui.Text(func() string {
					return fmt.Sprintf("Time: %s", FormatDuration(eval.Get().Duration))
				}).Style(s.Font("monospace"), s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))

				ui.Spacer()

				// Selected match info if any
				ui.Show(func() bool {
					idx := st.selectedMatch.Get()
					return idx >= 0 && idx < len(eval.Get().Matches)
				}, func() {
					ui.Text(func() string {
						idx := st.selectedMatch.Get()
						ms := eval.Get().Matches
						if idx < 0 || idx >= len(ms) {
							return ""
						}
						m := ms[idx]
						return fmt.Sprintf("Selected #%d [%d:%d]", m.Index+1, m.Start, m.End)
					}).Style(
						s.Font("monospace"),
						s.FontSize(11.5),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.Accent),
					)
				})

				ui.Text(func() string {
					return "Preset: " + st.presetName.Get()
				}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
			})
		})
	}
}

func legendChip(label string, groupIdx int) {
	ui.Row().Style(
		s.Gap(4),
		s.Align(s.Center),
		s.Padding(2, 6),
		s.Radius(4),
		s.Background(groupBg(groupIdx)),
	).Children(func() {
		ui.Box().Style(
			s.Width(6),
			s.Height(6),
			s.Radius(999),
			s.Background(groupDot(groupIdx)),
		)
		ui.Text(label).Style(
			s.Font("monospace"),
			s.FontSize(10.5),
			s.FontWeight(s.Semibold),
			s.TextColor(groupFg(groupIdx)),
		)
	})
}

func groupChip(g GroupMatch) {
	tag := fmt.Sprintf("$%d", g.Index)
	if g.Name != "" {
		tag = fmt.Sprintf("$%d %s", g.Index, g.Name)
	}
	val := compactPreview(g.Text, 38)
	if !g.Matched {
		val = "∅"
	}
	ui.Row().Style(
		s.Gap(5),
		s.Align(s.Center),
		s.Padding(2, 6),
		s.Radius(4),
		s.Background(groupBg(g.Index)),
	).Children(func() {
		ui.Text(tag).Style(
			s.Font("monospace"),
			s.FontSize(10.5),
			s.FontWeight(s.Bold),
			s.TextColor(groupFg(g.Index)),
		)
		ui.Text(val).Style(
			s.Font("monospace"),
			s.FontSize(11),
			s.TextColor(s.Palette.Text),
		)
	})
}

func compactPreview(txt string, maxRunes int) string {
	clean := strings.ReplaceAll(txt, "\n", "↵")
	clean = strings.ReplaceAll(clean, "\t", "⇥")
	runes := []rune(clean)
	if len(runes) <= maxRunes {
		return clean
	}
	return string(runes[:maxRunes-1]) + "…"
}
