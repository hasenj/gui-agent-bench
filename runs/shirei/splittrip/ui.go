package main

import (
	"fmt"
	"strings"
	"time"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

func categoryIcon(c Category) IconGlyph {
	switch c {
	case CategoryFood:
		return IcoUtensils
	case CategoryTransit:
		return IcoTrainFront
	case CategoryLodging:
		return IcoBedDouble
	case CategoryTickets:
		return IcoTicket
	default:
		return IcoTag
	}
}

func categoryTone(c Category) ToneRole {
	switch c {
	case CategoryFood:
		return ToneWarning
	case CategoryTransit:
		return ToneAccent
	case CategoryLodging:
		return ToneSuccess
	case CategoryTickets:
		return ToneDanger
	default:
		return ToneNeutral
	}
}

func avatarColor(name string, dark bool) (bg, fg Vec4) {
	paletteLight := []struct{ bg, fg Vec4 }{
		{Vec4{24, 72, 90, 1}, Vec4{24, 65, 30, 1}},
		{Vec4{162, 48, 88, 1}, Vec4{162, 58, 25, 1}},
		{Vec4{212, 62, 90, 1}, Vec4{212, 62, 30, 1}},
		{Vec4{340, 58, 91, 1}, Vec4{340, 58, 32, 1}},
		{Vec4{272, 52, 91, 1}, Vec4{272, 50, 34, 1}},
	}
	paletteDark := []struct{ bg, fg Vec4 }{
		{Vec4{24, 42, 26, 1}, Vec4{24, 78, 76, 1}},
		{Vec4{162, 36, 24, 1}, Vec4{162, 66, 72, 1}},
		{Vec4{212, 42, 26, 1}, Vec4{212, 76, 76, 1}},
		{Vec4{340, 38, 26, 1}, Vec4{340, 74, 78, 1}},
		{Vec4{272, 36, 26, 1}, Vec4{272, 70, 78, 1}},
	}
	var h uint32
	for _, r := range name {
		h = h*31 + uint32(r)
	}
	if dark {
		c := paletteDark[int(h)%len(paletteDark)]
		return c.bg, c.fg
	}
	c := paletteLight[int(h)%len(paletteLight)]
	return c.bg, c.fg
}

func initialRune(name string) string {
	for _, r := range strings.TrimSpace(name) {
		return strings.ToUpper(string(r))
	}
	return "?"
}

func (s *AppState) RootView() {
	balances := ComputeBalances(s.Trip)
	transfers := ComputeSettlement(balances)
	filtered := s.FilteredExpenses()

	Container(Attrs(Viewport, UseSurface(SurfaceCanvas)), func() {
		s.renderHeader()
		s.renderKPIStrip(balances, transfers)

		// Main 2-column body: Left = Expenses list & filters, Right = Balances, Settlements, Participants
		Container(Attrs(Row, Grow(1), Expand, Gap(16), Pad4(10, 20, 16, 20)), func() {
			s.renderExpensesPanel(filtered)
			s.renderRightColumn(balances, transfers)
		})
	})

	if s.ModalOpen {
		s.renderExpenseModal()
	}

	if ConfirmDialog(&s.ConfirmResetOpen, "Reset Sample Trip?",
		"Replace the current trip data with the default Kyoto Weekend sample (4 people, 6 expenses)?") {
		s.ResetSample()
	}
}

func (s *AppState) renderHeader() {
	Container(Attrs(Row, Expand, CrossMid, Gap(12), Pad2(12, 20), UseSurface(SurfaceToolbar), BorderBottom(1)), func() {
		// Brand icon mark
		Container(Attrs(FixSize(34, 34), Center, Corners(9), UseSolidTone(ToneAccent)), func() {
			Icon(IcoReceipt, FontSize(17))
		})

		// Title & trip badge
		Container(Attrs(Gap(2)), func() {
			Container(Attrs(Row, CrossMid, Gap(8)), func() {
				Label("SplitTrip", FontSize(16), FontWeight(WeightBold))
				Badge(NoIcon, s.Trip.Name, ToneAccent)
			})
			Label("Offline group expense splitter · "+s.Trip.Currency,
				FontSize(11), TextColorVec(CurrentColorScheme.MutedText))
		})

		Filler(1)

		// Header controls
		NextButtonType(ButtonSubtle)
		NextAccessName("reset-sample-btn")
		if Button(IcoRotateCcw, "Reset Sample") {
			s.ConfirmResetOpen = true
		}

		themeIcon := IcoMoon
		themeLabel := "Dark"
		if s.DarkMode {
			themeIcon = IcoSun
			themeLabel = "Light"
		}
		NextButtonType(ButtonSubtle)
		NextAccessName("toggle-theme-btn")
		if Button(themeIcon, themeLabel) {
			s.ToggleDarkMode()
		}

		NextButtonType(ButtonPrimary)
		NextAccessName("add-expense-btn")
		if Button(IcoPlus, "Add Expense") {
			s.OpenAddExpense()
		}
	})
}

func (s *AppState) renderKPIStrip(balances []PersonBalance, transfers []Transfer) {
	totalSpent := s.Trip.TotalSpent()
	var avgPerPerson int64
	if len(s.Trip.Participants) > 0 {
		avgPerPerson = totalSpent / int64(len(s.Trip.Participants))
	}

	Container(Attrs(Row, Expand, Gap(12), Pad4(14, 20, 4, 20)), func() {
		renderKPICard("TOTAL SPENT", FormatJPY(totalSpent), fmt.Sprintf("%d participants", len(s.Trip.Participants)), true, ToneNeutral)
		renderKPICard("AVG PER PERSON", FormatJPY(avgPerPerson), "Fair share average", true, ToneNeutral)
		renderKPICard("EXPENSES", fmt.Sprintf("%d", len(s.Trip.Expenses)), "Saved locally as JSON", true, ToneNeutral)
		if len(transfers) == 0 {
			renderKPICard("TO SETTLE", "Settled", "All balances are zero", false, ToneSuccess)
		} else {
			unit := "transfers"
			if len(transfers) == 1 {
				unit = "transfer"
			}
			renderKPICard("MINIMUM TRANSFERS", fmt.Sprintf("%d %s", len(transfers), unit), "Optimal settlement plan", false, ToneAccent)
		}
	})
}

func renderKPICard(caption, value, sub string, tabular bool, tone ToneRole) {
	Container(Attrs(Grow(1), Pad2(10, 14), Gap(3), Corners(10), UseSurface(SurfacePanel), BorderWidth(1)), func() {
		Label(caption, FontSize(10), FontWeight(WeightSemibold), TextColorVec(CurrentColorScheme.MutedText))
		valColor := SurfaceFor(SurfacePanel).Text
		if tone != ToneNeutral {
			valColor = ToneFor(tone).Text
		}
		if tabular {
			Label(value, FontSize(19), FontWeight(WeightBold), Fonts(Monospace...), TextColorVec(valColor))
		} else {
			Label(value, FontSize(19), FontWeight(WeightBold), TextColorVec(valColor))
		}
		Label(sub, FontSize(11), TextColorVec(CurrentColorScheme.SubtleText))
	})
}

func (s *AppState) renderExpensesPanel(filtered []Expense) {
	Container(Attrs(ExtrinsicWidth, Grow(1.22), Expand, Corners(12), UseSurface(SurfacePanel), BorderWidth(1), Clip), func() {
		// Panel header with title & filters
		Container(Attrs(Expand, Gap(10), Pad4(14, 16, 12, 16), BorderBottom(1), BorderColorVec(CurrentColorScheme.Divider)), func() {
			Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
				Label("Expenses", FontSize(15), FontWeight(WeightSemibold))
				sub := fmt.Sprintf("%d of %d", len(filtered), len(s.Trip.Expenses))
				Badge(NoIcon, sub, ToneNeutral)
				Filler(1)
				Label(FormatJPY(s.FilteredTotal(filtered)),
					FontSize(13), FontWeight(WeightSemibold), Fonts(Monospace...),
					TextColorVec(CurrentColorScheme.MutedText))
			})

			// Filter row
			Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
				Icon(IcoFilter, FontSize(13), TextColorVec(CurrentColorScheme.MutedText))

				catOpts := make([]SelectOption[Category], 0, len(AllCategories)+1)
				catOpts = append(catOpts, SelectOption[Category]{Value: "", Label: "All categories"})
				for _, c := range AllCategories {
					catOpts = append(catOpts, SelectOption[Category]{Value: c, Label: string(c), Icon: categoryIcon(c)})
				}
				NextAccessName("filter-category")
				SelectExt(&s.FilterCategory, catOpts, SelectAttrs{
					MinWidth:   150,
					ButtonType: ButtonSubtle,
				})

				payerOpts := make([]SelectOption[string], 0, len(s.Trip.Participants)+1)
				payerOpts = append(payerOpts, SelectOption[string]{Value: "", Label: "All payers"})
				for _, p := range s.Trip.Participants {
					payerOpts = append(payerOpts, SelectOption[string]{Value: p, Label: p})
				}
				NextAccessName("filter-payer")
				SelectExt(&s.FilterPayer, payerOpts, SelectAttrs{
					MinWidth:   130,
					ButtonType: ButtonSubtle,
				})

				if s.FilterCategory != "" || s.FilterPayer != "" {
					NextButtonType(ButtonGhost)
					if Button(IcoX, "Clear") {
						s.FilterCategory = ""
						s.FilterPayer = ""
					}
				}
			})
		})

		// Scrollable expense list
		Container(Attrs(Viewport), func() {
			ScrollOnInput()
			Container(Attrs(Expand, Pad2(6, 10), Gap(4)), func() {
				if len(filtered) == 0 {
					Container(Attrs(Expand, Pad2(36, 20), Center, Gap(6)), func() {
						Icon(IcoReceipt, FontSize(24), TextColorVec(CurrentColorScheme.SubtleText))
						if len(s.Trip.Expenses) == 0 {
							Label("No expenses yet", FontSize(14), FontWeight(WeightMedium))
							Label("Click Add Expense to record your first shared cost.", FontSize(12), TextColorVec(CurrentColorScheme.MutedText))
						} else {
							Label("No matching expenses", FontSize(14), FontWeight(WeightMedium))
							Label("Try clearing the category or payer filter.", FontSize(12), TextColorVec(CurrentColorScheme.MutedText))
						}
					})
				} else {
					for i, exp := range filtered {
						s.renderExpenseRow(exp, i < len(filtered)-1)
					}
				}
			})
			ScrollBars()
		})
	})
}

func (s *AppState) renderExpenseRow(exp Expense, showDivider bool) {
	ContainerWithKey(exp.ID, Attrs(Expand), func() {
		rowAttrs := Attrs(Row, Expand, CrossMid, Gap(12), Pad2(10, 10), Corners(8))
		if IsHovered() {
			rowAttrs = AttrsWith(rowAttrs, UseSurface(SurfaceSubtle))
		}
		Container(rowAttrs, func() {
			// Category icon badge
			tone := categoryTone(exp.Category)
			Container(Attrs(FixSize(34, 34), Center, Corners(8), UseTone(tone), BorderWidth(1)), func() {
				Icon(categoryIcon(exp.Category), FontSize(16))
			})

			// Description + metadata
			Container(Attrs(Grow(1), Gap(3), Clip), func() {
				Container(Attrs(Row, CrossMid, Gap(6)), func() {
					Label(exp.Description, FontSize(13.5), FontWeight(WeightSemibold), MaxLines(1), TextEllipsis())
				})
				splitMeta := fmt.Sprintf("Equal split (%d)", exp.SplitParticipantCount())
				if exp.SplitMode == SplitCustom {
					splitMeta = fmt.Sprintf("Custom split (%d)", exp.SplitParticipantCount())
				}
				metaText := fmt.Sprintf("Paid by %s · %s · %s", exp.Payer, string(exp.Category), splitMeta)
				Label(metaText, FontSize(11.5), TextColorVec(CurrentColorScheme.MutedText), MaxLines(1), TextEllipsis())
			})

			// Amount (tabular numerals)
			Container(Attrs(MinWidth(86), CrossAlign(AlignEnd)), func() {
				Label(FormatJPY(exp.Amount), FontSize(14), FontWeight(WeightBold), Fonts(Monospace...))
			})

			// Edit & Delete actions
			Container(Attrs(Row, CrossMid, Gap(2)), func() {
				NextButtonType(ButtonGhost)
				NextAccessName("edit-" + exp.ID)
				if Button(IcoPencil, "") {
					s.OpenEditExpense(exp.ID)
				}
				NextButtonType(ButtonGhost)
				NextAccessName("delete-" + exp.ID)
				if Button(IcoTrash2, "") {
					s.DeleteExpense(exp.ID)
				}
			})
		})

		if showDivider {
			Element(Attrs(Expand, FixHeight(1), Margin0Divider(), BackgroundVec(CurrentColorScheme.Divider)))
		}
	})
}

func Margin0Divider() AttrsFn {
	return func(a *AttrSet) {
		a.Transparency = 0.55
	}
}

func (s *AppState) renderRightColumn(balances []PersonBalance, transfers []Transfer) {
	Container(Attrs(Viewport, Grow(1.0), Expand), func() {
		ScrollOnInput()
		Container(Attrs(Expand, Gap(10)), func() {
			s.renderBalancesCard(balances)
			s.renderSettlementCard(transfers)
			s.renderParticipantsCard(balances)
		})
		ScrollBars()
	})
}

func (s *AppState) renderBalancesCard(balances []PersonBalance) {
	var maxAbs int64
	for _, b := range balances {
		v := b.Net
		if v < 0 {
			v = -v
		}
		if v > maxAbs {
			maxAbs = v
		}
	}

	Container(Attrs(Expand, Pad2(12, 16), Gap(9), Corners(12), UseSurface(SurfacePanel), BorderWidth(1)), func() {
		Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
			Label("Balances", FontSize(14.5), FontWeight(WeightSemibold))
			Filler(1)
			// Compact legend
			Container(Attrs(Row, CrossMid, Gap(10)), func() {
				Container(Attrs(Row, CrossMid, Gap(4)), func() {
					Element(Attrs(FixSize(8, 8), Corners(4), BackgroundVec(ToneFor(ToneSuccess).Solid)))
					Label("Owed", FontSize(11), TextColorVec(CurrentColorScheme.MutedText))
				})
				Container(Attrs(Row, CrossMid, Gap(4)), func() {
					Element(Attrs(FixSize(8, 8), Corners(4), BackgroundVec(ToneFor(ToneDanger).Solid)))
					Label("Owes", FontSize(11), TextColorVec(CurrentColorScheme.MutedText))
				})
			})
		})

		barWidth := GetContentWidth()
		if barWidth < 160 {
			barWidth = 420
		}

		for _, bal := range balances {
			b := bal
			ContainerWithKey("bal-"+b.Name, Attrs(Expand, Gap(4)), func() {
				// Top row: avatar + name + paid/share summary + right-aligned net
				Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
					avBg, avFg := avatarColor(b.Name, s.DarkMode)
					Container(Attrs(FixSize(22, 22), Center, Corners(11), BackgroundVec(avBg)), func() {
						Label(initialRune(b.Name), FontSize(10.5), FontWeight(WeightBold), TextColorVec(avFg))
					})
					Label(b.Name, FontSize(13), FontWeight(WeightSemibold))
					Label(fmt.Sprintf("Paid %s · Share %s", FormatJPY(b.Paid), FormatJPY(b.FairShare)),
						FontSize(10.5), Fonts(Monospace...), TextColorVec(CurrentColorScheme.SubtleText))
					Filler(1)
					netCol := CurrentColorScheme.MutedText
					if b.Net > 0 {
						netCol = ToneFor(ToneSuccess).Text
					} else if b.Net < 0 {
						netCol = ToneFor(ToneDanger).Text
					}
					Label(FormatSignedJPY(b.Net), FontSize(13), FontWeight(WeightBold), Fonts(Monospace...), TextColorVec(netCol))
				})

				// Diverging horizontal balance bar (green right for positive, red/amber left for negative)
				s.renderBalanceBar(b.Name, b.Net, maxAbs, barWidth)
			})
		}
	})
}

func (s *AppState) renderBalanceBar(name string, net, maxAbs int64, width float32) {
	const barH float32 = 10
	trackCol := SurfaceFor(SurfaceSubtle).Background
	centerTickCol := CurrentColorScheme.Divider
	posCol := ToneFor(ToneSuccess).Solid
	negCol := ToneFor(ToneDanger).Solid

	DrawCanvas("balance-bar-"+name, Vec2{width, barH}, func(c *VectorCanvas) {
		w := c.Size()[0]
		h := c.Size()[1]
		mid := w * 0.5
		r := h * 0.5

		// Background track
		c.FillRoundRect(0, 1, w, h-2, r, trackCol)

		// Bar segment from center
		if maxAbs > 0 && net != 0 {
			frac := float32(net) / float32(maxAbs)
			if frac < 0 {
				frac = -frac
			}
			// Keep small non-zero balances visible
			segW := frac * (mid - 4)
			if segW < 5 {
				segW = 5
			}
			if net > 0 {
				c.FillRoundRect(mid+1, 1, segW, h-2, 4, posCol)
			} else {
				c.FillRoundRect(mid-1-segW, 1, segW, h-2, 4, negCol)
			}
		}

		// Crisp zero center line
		c.Line(mid, 0, mid, h, 1.5, centerTickCol)
	})
}

func (s *AppState) renderSettlementCard(transfers []Transfer) {
	Container(Attrs(Expand, Pad2(12, 16), Gap(8), Corners(12), UseSurface(SurfacePanel), BorderWidth(1)), func() {
		Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
			Label("Settlement Plan", FontSize(14.5), FontWeight(WeightSemibold))
			if len(transfers) == 0 {
				Badge(IcoCheck, "Settled", ToneSuccess)
			} else {
				Badge(NoIcon, fmt.Sprintf("%d min", len(transfers)), ToneAccent)
			}
			Filler(1)

			copied := !GetHost().HeadlessRender && time.Now().Before(s.CopiedUntil)
			copyIcon := IcoCopy
			copyLabel := "Copy Summary"
			if copied {
				copyIcon = IcoCheck
				copyLabel = "Copied!"
				NextButtonAccent(ToneFor(ToneSuccess).Solid)
			} else {
				NextButtonType(ButtonSubtle)
			}
			NextAccessName("copy-summary-btn")
			if Button(copyIcon, copyLabel) {
				s.CopySettlementSummary()
			}
		})

		if len(transfers) == 0 {
			Container(Attrs(Expand, Pad2(10, 12), Corners(8), UseTone(ToneSuccess), BorderWidth(1), Row, CrossMid, Gap(8)), func() {
				Icon(IcoCheck, FontSize(15))
				Label("Everyone is settled up — no transfers needed.", FontSize(12.5), FontWeight(WeightMedium))
			})
		} else {
			Container(Attrs(Expand, Gap(5)), func() {
				for _, tr := range transfers {
					t := tr
					ContainerWithKey("tr-"+t.From+"-"+t.To,
						Attrs(Row, Expand, CrossMid, Gap(8), Pad2(7, 12), Corners(8), UseSurface(SurfaceSubtle), BorderWidth(1)),
						func() {
							avFromBg, avFromFg := avatarColor(t.From, s.DarkMode)
							Container(Attrs(FixSize(20, 20), Center, Corners(10), BackgroundVec(avFromBg)), func() {
								Label(initialRune(t.From), FontSize(10), FontWeight(WeightBold), TextColorVec(avFromFg))
							})
							Label(t.From, FontSize(13), FontWeight(WeightSemibold))
							Icon(IcoArrowRight, FontSize(14), TextColorVec(CurrentColorScheme.MutedText))
							avToBg, avToFg := avatarColor(t.To, s.DarkMode)
							Container(Attrs(FixSize(20, 20), Center, Corners(10), BackgroundVec(avToBg)), func() {
								Label(initialRune(t.To), FontSize(10), FontWeight(WeightBold), TextColorVec(avToFg))
							})
							Label(t.To, FontSize(13), FontWeight(WeightSemibold))
							Filler(1)
							Label(FormatJPY(t.Amount), FontSize(13.5), FontWeight(WeightBold), Fonts(Monospace...),
								TextColorVec(ToneFor(ToneAccent).Text))
						})
				}
			})
		}
	})
}

func (s *AppState) renderParticipantsCard(balances []PersonBalance) {
	Container(Attrs(Expand, Pad2(12, 16), Gap(8), Corners(12), UseSurface(SurfacePanel), BorderWidth(1)), func() {
		Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
			Label("Participants", FontSize(14.5), FontWeight(WeightSemibold))
			Badge(IcoUsers, fmt.Sprintf("%d", len(s.Trip.Participants)), ToneNeutral)
			Filler(1)
			Label("Remove unused", FontSize(11), TextColorVec(CurrentColorScheme.SubtleText))
		})

		// Participant chips (wrapping row)
		Container(Attrs(Row, Expand, ExtrinsicWidth, Wrap, Gap(6)), func() {
			for _, bal := range balances {
				b := bal
				canRemove := s.CanRemoveParticipant(b.Name, balances)
				ContainerWithKey("chip-"+b.Name,
					Attrs(Row, CrossMid, Gap(6), Pad4(5, 8, 5, 10), Corners(16), UseSurface(SurfaceSubtle), BorderWidth(1)),
					func() {
						Label(b.Name, FontSize(12.5), FontWeight(WeightMedium))
						if canRemove {
							NextButtonType(ButtonGhost)
							NextAccessName("remove-participant-" + b.Name)
							if Button(IcoX, "") {
								s.RemoveParticipant(b.Name)
							}
						} else {
							Label(fmt.Sprintf("%d", b.ExpenseCount),
								FontSize(10.5), Fonts(Monospace...), TextColorVec(CurrentColorScheme.SubtleText))
						}
					})
			}
		})

		// Add participant row
		Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
			attrs := DefaultTextInputAttrs()
			attrs.NoAutoFocus = true
			attrs.Placeholder = "Add friend's name..."
			attrs.Invalid = s.ParticipantError != ""
			NextAccessName("new-participant-input")
			TextInputExt(&s.NewParticipantName, attrs)

			NextButtonType(ButtonDefault)
			NextAccessName("add-participant-btn")
			if Button(IcoUserPlus, "Add") {
				s.AddParticipant()
			}
		})

		if s.ParticipantError != "" {
			Label(s.ParticipantError, FontSize(11.5), TextColorVec(ToneFor(ToneDanger).Text))
		}
	})
}

func (s *AppState) renderExpenseModal() {
	Modal(520, s.CloseModal, func() {
		// Modal title bar
		title := "Add Expense"
		if s.EditingID != "" {
			title = "Edit Expense"
		}
		Container(Attrs(Row, Expand, CrossMid), func() {
			Label(title, FontSize(17), FontWeight(WeightBold))
			Filler(1)
			NextButtonType(ButtonGhost)
			if Button(IcoX, "") {
				s.CloseModal()
			}
		})

		// Description
		Container(Attrs(Expand, Gap(4)), func() {
			Label("Description", FontSize(12), FontWeight(WeightSemibold))
			descAttrs := DefaultTextInputAttrs()
			descAttrs.Placeholder = "e.g. Ramen lunch, Taxi to station..."
			NextAccessName("expense-desc-input")
			TextInputExt(&s.FormDesc, descAttrs)
		})

		// Amount + Category
		Container(Attrs(Row, Expand, Gap(12)), func() {
			Container(Attrs(Grow(1), Gap(4)), func() {
				Label("Amount (JPY)", FontSize(12), FontWeight(WeightSemibold))
				amtAttrs := DefaultTextInputAttrs()
				amtAttrs.NoAutoFocus = true
				amtAttrs.Placeholder = "e.g. 4800"
				NextAccessName("expense-amount-input")
				TextInputExt(&s.FormAmount, amtAttrs)
			})
			Container(Attrs(Grow(1), Gap(4)), func() {
				Label("Category", FontSize(12), FontWeight(WeightSemibold))
				catOpts := make([]SelectOption[Category], 0, len(AllCategories))
				for _, c := range AllCategories {
					catOpts = append(catOpts, SelectOption[Category]{Value: c, Label: string(c), Icon: categoryIcon(c)})
				}
				NextAccessName("expense-category-select")
				SelectExt(&s.FormCategory, catOpts, SelectAttrs{Expand: true})
			})
		})

		// Payer
		Container(Attrs(Expand, Gap(4)), func() {
			Label("Paid by", FontSize(12), FontWeight(WeightSemibold))
			payerOpts := make([]SelectOption[string], 0, len(s.Trip.Participants))
			for _, p := range s.Trip.Participants {
				payerOpts = append(payerOpts, SelectOption[string]{Value: p, Label: p})
			}
			NextAccessName("expense-payer-select")
			SelectExt(&s.FormPayer, payerOpts, SelectAttrs{Expand: true})
		})

		// Split mode selector
		Container(Attrs(Expand, Gap(6)), func() {
			Label("Split mode", FontSize(12), FontWeight(WeightSemibold))
			segAttrs := DefaultSegmentedControlAttrs()
			segAttrs.Expand = true
			SegmentedControlExt(&s.FormSplitMode, segAttrs, func() {
				SegmentedCell("Equal split", SplitEqual)
				SegmentedCell("Custom amounts", SplitCustom)
			})
		})

		// Split configuration box
		Container(Attrs(Expand, Pad(12), Gap(8), Corners(8), UseSurface(SurfaceSubtle), BorderWidth(1)), func() {
			if s.FormSplitMode == SplitEqual {
				selectedCount := 0
				for _, p := range s.Trip.Participants {
					if s.FormEqualSelected[p] {
						selectedCount++
					}
				}
				Container(Attrs(Row, Expand, CrossMid), func() {
					Label("Split between", FontSize(12), FontWeight(WeightSemibold))
					Filler(1)
					if amt, err := parsePositiveJPY(s.FormAmount); err == nil && selectedCount > 0 {
						per := amt / int64(selectedCount)
						Label(fmt.Sprintf("%s / person (%d)", FormatJPY(per), selectedCount),
							FontSize(12), Fonts(Monospace...), TextColorVec(ToneFor(ToneAccent).Text))
					} else {
						Label(fmt.Sprintf("%d selected", selectedCount),
							FontSize(12), TextColorVec(CurrentColorScheme.MutedText))
					}
				})

				Container(Attrs(Row, Expand, ExtrinsicWidth, Wrap, Gap(14)), func() {
					for _, p := range s.Trip.Participants {
						name := p
						ContainerWithKey("eq-"+name, Attrs(), func() {
							checked := s.FormEqualSelected[name]
							CheckBox(&checked, name)
							s.FormEqualSelected[name] = checked
						})
					}
				})
			} else {
				total, assigned, rem, ok := s.CustomSplitStatus()
				Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
					Label("Custom amounts (JPY)", FontSize(12), FontWeight(WeightSemibold))
					NextButtonType(ButtonGhost)
					if Button(NoIcon, "Split evenly") {
						s.FillCustomEvenly()
					}
					Filler(1)
					if !ok || total == 0 {
						Label("Enter valid total & shares", FontSize(11.5), TextColorVec(CurrentColorScheme.MutedText))
					} else if rem == 0 {
						Badge(IcoCheck, fmt.Sprintf("Assigned %s · ¥0 left", FormatJPY(assigned)), ToneSuccess)
					} else if rem > 0 {
						Badge(NoIcon, fmt.Sprintf("%s remaining", FormatJPY(rem)), ToneWarning)
					} else {
						Badge(NoIcon, fmt.Sprintf("Over by %s", FormatJPY(-rem)), ToneDanger)
					}
				})

				Container(Attrs(Expand, Gap(6)), func() {
					for _, p := range s.Trip.Participants {
						name := p
						buf := s.ensureCustomBuf(name)
						ContainerWithKey("custom-"+name, Attrs(Row, Expand, CrossMid, Gap(10)), func() {
							Container(Attrs(FixWidth(110)), func() {
								Label(name, FontSize(12.5), FontWeight(WeightMedium))
							})
							cAttrs := DefaultTextInputAttrs()
							cAttrs.NoAutoFocus = true
							cAttrs.Placeholder = "0"
							TextInputExt(buf, cAttrs)
						})
					}
				})
			}
		})

		if s.FormError != "" {
			Container(Attrs(Expand, Pad2(8, 12), Corners(6), UseTone(ToneDanger), BorderWidth(1)), func() {
				Label(s.FormError, FontSize(12), FontWeight(WeightMedium))
			})
		}

		// Footer buttons
		Container(Attrs(Row, Expand, MainAlign(AlignEnd), Gap(8), Pad4(4, 0, 0, 0)), func() {
			NextButtonType(ButtonSubtle)
			NextAccessName("modal-cancel-btn")
			if Button(NoIcon, "Cancel") {
				s.CloseModal()
			}
			saveLabel := "Add Expense"
			if s.EditingID != "" {
				saveLabel = "Save Changes"
			}
			NextButtonType(ButtonPrimary)
			NextAccessName("modal-save-btn")
			if Button(IcoCheck, saveLabel) {
				s.SubmitExpenseForm()
			}
		})
	})
}
