package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AppState holds all reactive UI state and persistence wiring for SplitTrip.
type AppState struct {
	dataPath string
	trip     *ui.Signal[Trip]
	dark     *ui.Signal[bool]

	// Filters
	filterCategory *ui.Signal[string]
	filterPayer    *ui.Signal[string]

	// Participant add input & inline validation
	newParticipant   *ui.Signal[string]
	participantError *ui.Signal[string]

	// Copy confirmation state
	copied            *ui.Signal[bool]
	cancelCopiedTimer func()

	// Add / Edit Expense modal state
	modalOpen         *ui.Signal[bool]
	modalEditID       *ui.Signal[string]
	formDesc          *ui.Signal[string]
	formAmount        *ui.Signal[string]
	formCategory      *ui.Signal[string]
	formPayer         *ui.Signal[string]
	formSplitTab      *ui.Signal[int] // 0 = Equal split, 1 = Custom amounts
	formError         *ui.Signal[string]
	modalParticipants []string
	modalEqualChecked map[string]*ui.Signal[bool]
	modalCustomInputs map[string]*ui.Signal[string]
}

// NewAppState initializes reactive state from disk (or seeded Kyoto Weekend sample if absent).
func NewAppState(dataPath string, initialDark bool) *AppState {
	trip, loaded, err := LoadTrip(dataPath)
	if err == nil && !loaded && dataPath != "" {
		_ = SaveTrip(dataPath, trip)
	}
	return &AppState{
		dataPath:         dataPath,
		trip:             ui.NewSignalFunc(trip, nil),
		dark:             ui.NewSignal(initialDark),
		filterCategory:   ui.NewSignal("All"),
		filterPayer:      ui.NewSignal("All"),
		newParticipant:   ui.NewSignal(""),
		participantError: ui.NewSignal(""),
		copied:           ui.NewSignal(false),
		modalOpen:        ui.NewSignal(false),
		modalEditID:      ui.NewSignal(""),
		formDesc:         ui.NewSignal(""),
		formAmount:       ui.NewSignal(""),
		formCategory:     ui.NewSignal("Food"),
		formPayer:        ui.NewSignal(""),
		formSplitTab:     ui.NewSignal(0),
		formError:        ui.NewSignal(""),
	}
}

func (a *AppState) saveTrip(next Trip) {
	a.trip.Set(next)
	if err := SaveTrip(a.dataPath, next); err != nil {
		if c := ui.Current(); c != nil {
			c.AddToast(ui.Toast{Title: "Failed to save trip", Description: err.Error(), Type: "error"})
		}
	}
}

func (a *AppState) resetSample() {
	sample := DefaultTrip()
	a.filterCategory.Set("All")
	a.filterPayer.Set("All")
	a.participantError.Set("")
	a.newParticipant.Set("")
	a.saveTrip(sample)
	if c := ui.Current(); c != nil {
		c.Toast("Reset to Kyoto Weekend sample")
	}
}

func (a *AppState) addParticipant() {
	trip := a.trip.Peek()
	next, err := AddParticipant(trip, a.newParticipant.Peek())
	if err != nil {
		a.participantError.Set(err.Error())
		return
	}
	a.participantError.Set("")
	a.newParticipant.Set("")
	a.saveTrip(next)
	if c := ui.Current(); c != nil {
		c.Toast("Added " + next.Participants[len(next.Participants)-1])
	}
}

func (a *AppState) removeParticipant(name string) {
	trip := a.trip.Peek()
	next, err := RemoveParticipant(trip, name)
	if err != nil {
		a.participantError.Set(err.Error())
		return
	}
	a.participantError.Set("")
	if a.filterPayer.Peek() == name {
		a.filterPayer.Set("All")
	}
	a.saveTrip(next)
	if c := ui.Current(); c != nil {
		c.Toast("Removed " + name)
	}
}

func (a *AppState) deleteExpense(id string) {
	trip := a.trip.Peek()
	var desc string
	for _, e := range trip.Expenses {
		if e.ID == id {
			desc = e.Description
			break
		}
	}
	next := DeleteExpense(trip, id)
	a.saveTrip(next)
	if c := ui.Current(); c != nil && desc != "" {
		c.Toast("Deleted " + desc)
	}
}

func (a *AppState) copySettlementSummary() {
	summary := FormatSettlementSummary(a.trip.Peek())
	c := ui.Current()
	if c != nil {
		c.WriteClipboard(summary)
		c.Toast("Settlement summary copied to clipboard")
		if a.cancelCopiedTimer != nil {
			a.cancelCopiedTimer()
		}
		a.copied.Set(true)
		a.cancelCopiedTimer = c.After(2500*time.Millisecond, func() {
			a.copied.Set(false)
			a.cancelCopiedTimer = nil
		})
	}
}

func (a *AppState) openAddExpenseModal() {
	trip := a.trip.Peek()
	if len(trip.Participants) == 0 {
		a.participantError.Set("Add at least one participant before adding an expense")
		return
	}
	a.modalEditID.Set("")
	a.formDesc.Set("")
	a.formAmount.Set("")
	a.formCategory.Set("Food")
	a.formPayer.Set(trip.Participants[0])
	a.formSplitTab.Set(0)
	a.formError.Set("")

	a.modalParticipants = slices.Clone(trip.Participants)
	a.modalEqualChecked = make(map[string]*ui.Signal[bool], len(trip.Participants))
	a.modalCustomInputs = make(map[string]*ui.Signal[string], len(trip.Participants))
	for _, p := range trip.Participants {
		a.modalEqualChecked[p] = ui.NewSignal(true)
		a.modalCustomInputs[p] = ui.NewSignal("")
	}
	a.modalOpen.Set(true)
}

func (a *AppState) openEditExpenseModal(exp Expense) {
	trip := a.trip.Peek()
	a.modalEditID.Set(exp.ID)
	a.formDesc.Set(exp.Description)
	a.formAmount.Set(fmt.Sprintf("%d", exp.Amount))
	a.formCategory.Set(exp.Category)
	a.formPayer.Set(exp.Payer)
	if exp.SplitMode == SplitCustom {
		a.formSplitTab.Set(1)
	} else {
		a.formSplitTab.Set(0)
	}
	a.formError.Set("")

	a.modalParticipants = slices.Clone(trip.Participants)
	a.modalEqualChecked = make(map[string]*ui.Signal[bool], len(trip.Participants))
	a.modalCustomInputs = make(map[string]*ui.Signal[string], len(trip.Participants))

	shares := ComputeExpenseShares(exp, trip.Participants)
	for _, p := range trip.Participants {
		checked := slices.Contains(exp.SplitAmong, p)
		if exp.SplitMode == SplitCustom {
			checked = shares[p] > 0
		}
		a.modalEqualChecked[p] = ui.NewSignal(checked)
		if v := shares[p]; v > 0 {
			a.modalCustomInputs[p] = ui.NewSignal(fmt.Sprintf("%d", v))
		} else {
			a.modalCustomInputs[p] = ui.NewSignal("0")
		}
	}
	a.modalOpen.Set(true)
}

func (a *AppState) fillCustomEqually() {
	amount, err := ParseAmount(a.formAmount.Peek())
	if err != nil {
		a.formError.Set(err.Error())
		return
	}
	a.formError.Set("")
	n := int64(len(a.modalParticipants))
	if n == 0 {
		return
	}
	base := amount / n
	rem := amount % n
	for i, p := range a.modalParticipants {
		share := base
		if int64(i) < rem {
			share++
		}
		if sig, ok := a.modalCustomInputs[p]; ok {
			sig.Set(fmt.Sprintf("%d", share))
		}
	}
}

func (a *AppState) submitExpenseForm() {
	amount, err := ParseAmount(a.formAmount.Peek())
	if err != nil {
		a.formError.Set(err.Error())
		return
	}
	exp := Expense{
		ID:          a.modalEditID.Peek(),
		Description: strings.TrimSpace(a.formDesc.Peek()),
		Amount:      amount,
		Category:    a.formCategory.Peek(),
		Payer:       a.formPayer.Peek(),
	}
	if a.formSplitTab.Peek() == 0 {
		exp.SplitMode = SplitEqual
		for _, p := range a.modalParticipants {
			if sig, ok := a.modalEqualChecked[p]; ok && sig.Peek() {
				exp.SplitAmong = append(exp.SplitAmong, p)
			}
		}
	} else {
		exp.SplitMode = SplitCustom
		exp.CustomSplit = make(map[string]int64, len(a.modalParticipants))
		for _, p := range a.modalParticipants {
			raw := ""
			if sig, ok := a.modalCustomInputs[p]; ok {
				raw = sig.Peek()
			}
			v, perr := ParseShareAmount(raw)
			if perr != nil {
				a.formError.Set(perr.Error())
				return
			}
			if v > 0 {
				exp.CustomSplit[p] = v
			}
		}
	}

	isEdit := exp.ID != ""
	next, err := UpsertExpense(a.trip.Peek(), exp)
	if err != nil {
		a.formError.Set(err.Error())
		return
	}
	a.formError.Set("")
	a.saveTrip(next)
	a.modalOpen.Set(false)
	if c := ui.Current(); c != nil {
		if isEdit {
			c.Toast("Updated " + exp.Description)
		} else {
			c.Toast("Added " + exp.Description)
		}
	}
}

// BuildView constructs the entire native MyGo UI tree for SplitTrip.
func (a *AppState) BuildView() {
	balancesMemo := ui.NewMemoFunc(func() []Balance {
		return ComputeBalances(a.trip.Get())
	}, nil)

	transfersMemo := ui.NewMemoFunc(func() []Transfer {
		return ComputeSettlements(balancesMemo.Get())
	}, nil)

	filteredExpensesMemo := ui.NewMemoFunc(func() []Expense {
		trip := a.trip.Get()
		cat := a.filterCategory.Get()
		payer := a.filterPayer.Get()
		out := make([]Expense, 0, len(trip.Expenses))
		for _, e := range trip.Expenses {
			if cat != "All" && e.Category != cat {
				continue
			}
			if payer != "All" && e.Payer != payer {
				continue
			}
			out = append(out, e)
		}
		return out
	}, nil)

	payerFilterOptions := ui.NewMemoFunc(func() []string {
		ps := a.trip.Get().Participants
		opts := make([]string, 0, len(ps)+1)
		opts = append(opts, "All")
		opts = append(opts, ps...)
		return opts
	}, slices.Equal)

	ui.Themed(func() *ui.Theme {
		if a.dark.Get() {
			return warmDarkTheme
		}
		return warmLightTheme
	}).Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	).Children(func() {
		a.buildHeader()
		a.buildMainWorkspace(balancesMemo, transfersMemo, filteredExpensesMemo, payerFilterOptions)
		a.buildExpenseDialog()
	})
}

func (a *AppState) buildHeader() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Background(colHeaderBg),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
		s.Padding(11, 20),
		s.Align(s.Center),
		s.Gap(12),
	).Children(func() {
		// Brand badge + Trip title
		ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Box().Style(
				s.Size(34),
				s.Radius(10),
				s.Background(s.Palette.Accent),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
			).Children(func() {
				ui.Text("¥").Style(
					s.FontSize(18),
					s.FontWeight(s.Bold),
					s.TextColor(s.Palette.AccentText),
				)
			})
			ui.Column().Style(s.Gap(1)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(func() string {
						return a.trip.Get().Name
					}).Style(
						s.FontSize(17),
						s.FontWeight(s.Bold),
						s.TextColor(s.Palette.Text),
					)
					ui.Box().Style(
						s.Background(colAccentSoftBg),
						s.Radius(99),
						s.Padding(2, 8),
					).Children(func() {
						ui.Text(func() string {
							return a.trip.Get().Currency
						}).Style(
							s.FontSize(11),
							s.FontWeight(s.Semibold),
							s.TextColor(colAccentSoftFg),
						)
					})
				})
				ui.Text("SplitTrip · Offline Group Expense Splitter").Style(styleMutedSmall)
			})
		})

		ui.Spacer()

		// Right-side toolbar actions
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Button("Reset Sample").Style(styleSubtleBtn).OnClick(a.resetSample)

			ui.Button(func() string {
				if a.dark.Get() {
					return "☀ Light"
				}
				return "☾ Dark"
			}).Label("Toggle theme").Style(styleSubtleBtn).OnClick(func() {
				a.dark.Update(func(v bool) bool { return !v })
			})

			ui.PrimaryButton("+ Add Expense").Style(
				s.Padding(7, 14),
				s.Radius(8),
				s.FontSize(13),
				s.FontWeight(s.Semibold),
			).OnClick(a.openAddExpenseModal)
		})
	})
}

func (a *AppState) buildMainWorkspace(
	balancesMemo *ui.Memo[[]Balance],
	transfersMemo *ui.Memo[[]Transfer],
	filteredExpensesMemo *ui.Memo[[]Expense],
	payerFilterOptions *ui.Memo[[]string],
) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.Padding(14, 20),
		s.Gap(12),
		s.Overflow(s.Clip),
	).Children(func() {
		a.buildKPIStrip(transfersMemo)

		// Two-column main content area
		ui.Row().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.Gap(14),
			s.Align(s.Stretch),
			s.Overflow(s.Clip),
		).Children(func() {
			// Left Column: Expenses Card (takes ~57% width)
			ui.Column().Style(
				s.Grow(13),
				s.Basis(0),
				s.Height(s.Fill),
				s.Overflow(s.Clip),
			).Children(func() {
				a.buildExpensesCard(filteredExpensesMemo, payerFilterOptions)
			})

			// Right Column: Balances + Settlement Plan + Participants (~43% width)
			ui.ScrollView().Style(
				s.Grow(10),
				s.Basis(0),
				s.Height(s.Fill),
			).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.PaddingBottom(4)).Children(func() {
					a.buildBalancesCard(balancesMemo)
					a.buildSettlementCard(transfersMemo)
					a.buildParticipantsCard()
				})
			})
		})
	})
}

func (a *AppState) buildKPIStrip(transfersMemo *ui.Memo[[]Transfer]) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		kpiTile("Total Trip Spend", func() string {
			return FormatJPY(TotalSpend(a.trip.Get()))
		}, func() string {
			t := a.trip.Get()
			return fmt.Sprintf("%d participants", len(t.Participants))
		}, s.Palette.Text)

		kpiTile("Average / Person", func() string {
			t := a.trip.Get()
			if len(t.Participants) == 0 {
				return "¥0"
			}
			avg := TotalSpend(t) / int64(len(t.Participants))
			return FormatJPY(avg)
		}, func() string {
			return "Mean fair share"
		}, s.Palette.Text)

		kpiTile("Logged Expenses", func() string {
			return fmt.Sprintf("%d", len(a.trip.Get().Expenses))
		}, func() string {
			return "Saved locally as JSON"
		}, s.Palette.Text)

		kpiTile("Minimum Transfers", func() string {
			n := len(transfersMemo.Get())
			return fmt.Sprintf("%d", n)
		}, func() string {
			n := len(transfersMemo.Get())
			if n == 0 {
				return "Everyone is settled up"
			}
			if n == 1 {
				return "1 transfer settles all"
			}
			return fmt.Sprintf("%d transfers settle all", n)
		}, s.Palette.Accent)
	})
}

func kpiTile(label string, value func() string, sub func() string, valColor s.Color) {
	ui.Column().Style(
		s.Grow(1),
		s.Basis(0),
		s.Background(colCardBg),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(11),
		s.Padding(10, 14),
		s.Gap(2),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 4, Color: colCardShadow}),
	).Children(func() {
		ui.Text(label).Style(
			s.FontSize(11.5),
			s.FontWeight(s.Medium),
			s.TextColor(s.Palette.TextMuted),
		)
		ui.Text(value).Style(
			s.FontSize(18.5),
			s.FontWeight(s.Bold),
			s.TextColor(valColor),
			styleTabular,
		)
		ui.Text(sub).Style(
			s.FontSize(11),
			s.TextColor(s.Palette.TextMuted),
		)
	})
}

func (a *AppState) buildExpensesCard(
	filteredExpensesMemo *ui.Memo[[]Expense],
	payerFilterOptions *ui.Memo[[]string],
) {
	catOptions := append([]string{"All"}, Categories...)

	ui.Column().Style(
		styleCard,
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(0),
		s.Overflow(s.Clip),
	).Children(func() {
		// Card Header & Filters
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(14, 16),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(colDivider),
			s.Align(s.Center),
			s.Gap(10),
		).Children(func() {
			ui.Column().Style(s.Gap(1)).Children(func() {
				ui.Text("Expenses").Style(styleSectionTitle)
				ui.Text(func() string {
					shown := len(filteredExpensesMemo.Get())
					total := len(a.trip.Get().Expenses)
					if shown == total {
						return fmt.Sprintf("%d items", total)
					}
					return fmt.Sprintf("Showing %d of %d items", shown, total)
				}).Style(styleMutedSmall)
			})

			ui.Spacer()

			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("Category").Style(styleMutedSmall)
				ui.Select(a.filterCategory, catOptions).
					Label("Filter by category").
					Style(s.MinWidth(104))

				ui.Text("Payer").Style(styleMutedSmall)
				ui.Select(a.filterPayer, payerFilterOptions).
					Label("Filter by payer").
					Style(s.MinWidth(96))
			})
		})

		// Scrollable Expense Rows
		ui.ScrollView().Style(
			s.Width(s.Fill),
			s.Grow(1),
		).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8, 10), s.Gap(4)).Children(func() {
				ui.Show(func() bool {
					return len(filteredExpensesMemo.Get()) == 0
				}, func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.Padding(36, 16),
						s.Align(s.Center),
						s.Gap(6),
					).Children(func() {
						ui.Text("No matching expenses").Style(
							s.FontSize(14),
							s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Text),
						)
						ui.Text("Try clearing filters or click + Add Expense to record one.").Style(styleMutedSmall)
					})
				}, func() {
					ui.For(filteredExpensesMemo, func(e Expense) string {
						return e.ID
					}, func(exp Expense) {
						a.buildExpenseRow(exp)
					})
				})
			})
		})
	})
}

func (a *AppState) buildExpenseRow(exp Expense) {
	catBg, catFg := categoryColors(exp.Category)
	splitSummary := ExpenseSplitSummary(exp, a.trip.Peek().Participants)

	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(10, 10),
		s.Radius(9),
		s.Align(s.Center),
		s.Gap(10),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colDivider),
		s.Hover(s.Background(colRowHover)),
	).Children(func() {
		// Left: Description + Meta line (Category pill, Payer, Split summary)
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(4)).Children(func() {
			ui.Text(exp.Description).Style(
				s.FontSize(13.5),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			)
			ui.Row().Style(s.Align(s.Center), s.Gap(7), s.Wrap(true)).Children(func() {
				ui.Box().Style(
					s.Background(catBg),
					s.Radius(99),
					s.Padding(2, 8),
				).Children(func() {
					ui.Text(exp.Category).Style(
						s.FontSize(11),
						s.FontWeight(s.Semibold),
						s.TextColor(catFg),
					)
				})
				ui.Text("Paid by " + exp.Payer).Style(
					s.FontSize(11.5),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.TextMuted),
				)
				ui.Text("·").Style(styleMutedSmall)
				ui.Text(splitSummary).Style(
					s.FontSize(11.5),
					s.TextColor(s.Palette.TextMuted),
				)
			})
		})

		// Right: Tabular amount + Edit & Delete controls
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
			ui.Text(FormatJPY(exp.Amount)).Style(
				s.FontSize(14.5),
				s.FontWeight(s.Bold),
				s.TextColor(s.Palette.Text),
				s.TextAlign(s.End),
				s.MinWidth(76),
				styleTabular,
			)
			ui.Button("Edit").
				Label("Edit " + exp.Description).
				Style(styleIconTextBtn).
				OnClick(func() { a.openEditExpenseModal(exp) })
			ui.Button("Delete").
				Label("Delete " + exp.Description).
				Style(styleDangerGhostBtn).
				OnClick(func() { a.deleteExpense(exp.ID) })
		})
	})
}

func (a *AppState) buildBalancesCard(balancesMemo *ui.Memo[[]Balance]) {
	ui.Column().Style(styleCard, s.Width(s.Fill), s.Gap(9)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Gap(1)).Children(func() {
				ui.Text("Balances").Style(styleSectionTitle)
				ui.Text("Paid vs. fair share · Green is owed, red owes").Style(styleMutedSmall)
			})
		})

		ui.Dynamic(func() {
			bals := balancesMemo.Get()
			if len(bals) == 0 {
				ui.Text("No participants yet.").Style(styleMutedSmall)
				return
			}
			maxAbs := MaxAbsNet(bals)
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				for _, b := range bals {
					buildBalanceRow(b, maxAbs)
				}
			})
		})
	})
}

func buildBalanceRow(b Balance, maxAbs int64) {
	netColor := s.Palette.TextMuted
	if b.Net > 0 {
		netColor = colPositive
	} else if b.Net < 0 {
		netColor = colNegative
	}

	pct := float32(math.Abs(float64(b.Net))) / float32(maxAbs) * 100
	if b.Net != 0 && pct < 4 {
		pct = 4
	}
	if pct > 100 {
		pct = 100
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		// Top line: Avatar + Name | Paid / Share | Net Balance
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(7)).Children(func() {
			avatarDot(b.Name, 20)
			ui.Text(b.Name).Style(
				s.FontSize(13),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			)
			ui.Spacer()
			ui.Text(fmt.Sprintf("Paid %s · Share %s", FormatJPY(b.Paid), FormatJPY(b.FairShare))).Style(
				s.FontSize(11.5),
				s.TextColor(s.Palette.TextMuted),
				styleTabular,
			)
			ui.Text(FormatSignedJPY(b.Net)).Style(
				s.FontSize(13),
				s.FontWeight(s.Bold),
				s.TextColor(netColor),
				s.MinWidth(74),
				s.TextAlign(s.End),
				styleTabular,
			)
		})

		// Bidirectional horizontal balance bar centered around zero
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(8),
			s.Background(colTrackBg),
			s.Radius(4),
			s.Align(s.Stretch),
			s.Overflow(s.Clip),
		).Children(func() {
			// Negative half (grows leftward from center)
			ui.Row().Style(
				s.Grow(1),
				s.Basis(0),
				s.Height(s.Fill),
				s.Justify(s.End),
			).Children(func() {
				if b.Net < 0 {
					ui.Box().Style(
						s.Width(s.Percent(pct)),
						s.Height(s.Fill),
						s.Background(colNegative),
						s.Radius(4, 0, 0, 4),
					)
				}
			})

			// Zero center axis tick
			ui.Box().Style(
				s.Width(2),
				s.Height(s.Fill),
				s.Background(colAxisLine),
				s.NoShrink(true),
			)

			// Positive half (grows rightward from center)
			ui.Row().Style(
				s.Grow(1),
				s.Basis(0),
				s.Height(s.Fill),
				s.Justify(s.Start),
			).Children(func() {
				if b.Net > 0 {
					ui.Box().Style(
						s.Width(s.Percent(pct)),
						s.Height(s.Fill),
						s.Background(colPositive),
						s.Radius(0, 4, 4, 0),
					)
				}
			})
		})
	})
}

func (a *AppState) buildSettlementCard(transfersMemo *ui.Memo[[]Transfer]) {
	ui.Column().Style(styleCard, s.Width(s.Fill), s.Gap(9)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Gap(1)).Children(func() {
				ui.Text("Settlement Plan").Style(styleSectionTitle)
				ui.Text(func() string {
					n := len(transfersMemo.Get())
					if n == 0 {
						return "No transfers needed"
					}
					if n == 1 {
						return "Minimum 1 bank transfer"
					}
					return fmt.Sprintf("Minimum %d bank transfers", n)
				}).Style(styleMutedSmall)
			})

			ui.Spacer()

			ui.Button(func() string {
				if a.copied.Get() {
					return "✓ Copied!"
				}
				return "Copy Summary"
			}).Label("Copy Settlement Summary").Style(
				styleSubtleBtn,
				s.When(a.copied, s.Background(colPositiveBg), s.BorderColor(colPositive), s.TextColor(colPositive)),
			).OnClick(a.copySettlementSummary)
		})

		ui.Dynamic(func() {
			transfers := transfersMemo.Get()
			if len(transfers) == 0 {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Background(colPositiveBg),
					s.Radius(8),
					s.Padding(10, 12),
					s.Align(s.Center),
					s.Gap(8),
				).Children(func() {
					ui.Text("✓ Everyone is completely settled up.").Style(
						s.FontSize(12.5),
						s.FontWeight(s.Medium),
						s.TextColor(colPositive),
					)
				})
				return
			}

			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				for _, tr := range transfers {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Background(colSubtleBg),
						s.BorderWidth(1),
						s.BorderColor(colDivider),
						s.Radius(8),
						s.Padding(7, 11),
						s.Align(s.Center),
						s.Gap(8),
					).Children(func() {
						avatarDot(tr.From, 20)
						ui.Text(tr.From).Style(
							s.FontSize(13),
							s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Text),
						)
						ui.Text("→").Style(
							s.FontSize(13),
							s.FontWeight(s.Bold),
							s.TextColor(s.Palette.Accent),
						)
						avatarDot(tr.To, 20)
						ui.Text(tr.To).Style(
							s.FontSize(13),
							s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Text),
						)
						ui.Spacer()
						ui.Text(FormatJPY(tr.Amount)).Style(
							s.FontSize(14),
							s.FontWeight(s.Bold),
							s.TextColor(s.Palette.Text),
							styleTabular,
						)
					})
				}
			})
		})
	})
}

func (a *AppState) buildParticipantsCard() {
	ui.Column().Style(styleCard, s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text("Participants").Style(styleSectionTitle)
			ui.Spacer()
			ui.Text(func() string {
				return fmt.Sprintf("%d people", len(a.trip.Get().Participants))
			}).Style(styleMutedSmall)
		})

		// Participant chips with optional remove button when they have 0 expenses
		ui.Dynamic(func() {
			trip := a.trip.Get()
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(7)).Children(func() {
				for _, p := range trip.Participants {
					name := p
					count := ParticipantExpenseCount(trip, name)
					ui.Row().Style(
						s.Background(colSubtleBg),
						s.BorderWidth(1),
						s.BorderColor(colDivider),
						s.Radius(99),
						s.Padding(4, 8, 4, 6),
						s.Align(s.Center),
						s.Gap(6),
					).Children(func() {
						avatarDot(name, 20)
						ui.Text(name).Style(
							s.FontSize(12.5),
							s.FontWeight(s.Medium),
							s.TextColor(s.Palette.Text),
						)
						if count > 0 {
							ui.Text(fmt.Sprintf("%d", count)).Style(
								s.FontSize(11),
								s.TextColor(s.Palette.TextMuted),
								styleTabular,
							).Tooltip(fmt.Sprintf("Involved in %d expense(s)", count))
						} else {
							ui.Button("×").
								Label("Remove " + name).
								Style(
									s.Background(s.Transparent),
									s.BorderWidth(0),
									s.Padding(0, 4),
									s.Radius(99),
									s.FontSize(13),
									s.FontWeight(s.Bold),
									s.TextColor(s.Palette.TextMuted),
									s.Hover(s.Background(colNegativeBg), s.TextColor(colNegative)),
								).
								OnClick(func() { a.removeParticipant(name) })
						}
					})
				}
			})
		})

		// Add participant inline form
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.TextInput(a.newParticipant).
				Placeholder("Add participant name…").
				OnChange(func() { a.participantError.Set("") }).
				OnSubmit(a.addParticipant).
				Label("New participant name").
				Style(s.Grow(1), s.Basis(0))

			ui.Button("Add").
				Label("Add participant").
				Style(styleSubtleBtn, s.Padding(6, 14)).
				OnClick(a.addParticipant)
		})

		// Inline validation error for participant add/remove
		ui.Show(func() bool {
			return a.participantError.Get() != ""
		}, func() {
			ui.Text(a.participantError).Style(
				s.FontSize(12),
				s.FontWeight(s.Medium),
				s.TextColor(colNegative),
			)
		})
	})
}

func (a *AppState) buildExpenseDialog() {
	ui.Dialog(a.modalOpen, func(panel ui.Element) {
		panel.Label("Expense Editor")
		panel.Style(
			s.Width(480),
			s.Padding(20),
			s.Radius(14),
			s.Background(colCardBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Gap(14),
		)

		// Header
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				if a.modalEditID.Get() != "" {
					return "Edit Expense"
				}
				return "Add Expense"
			}).Style(s.FontSize(16.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
			ui.Spacer()
			ui.Button("✕").Label("Close dialog").Style(styleIconTextBtn).OnClick(func() {
				a.modalOpen.Set(false)
			})
		})

		// Description
		formField("Description", func() {
			ui.TextInput(a.formDesc).
				Placeholder("e.g. Uji Matcha Cafe").
				OnChange(func() { a.formError.Set("") }).
				Label("Expense description").
				Style(s.Width(s.Fill)).
				Focus()
		})

		// Amount + Category side-by-side
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(4)).Children(func() {
				ui.Text("Amount (JPY)").Style(styleMutedSmall)
				ui.TextInput(a.formAmount).
					Placeholder("e.g. 4800").
					OnChange(func() { a.formError.Set("") }).
					Label("Expense amount").
					Style(s.Width(s.Fill), styleTabular)
			})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(4)).Children(func() {
				ui.Text("Category").Style(styleMutedSmall)
				ui.Select(a.formCategory, Categories).
					Label("Expense category").
					Style(s.Width(s.Fill))
			})
		})

		// Payer dropdown
		formField("Paid By", func() {
			ui.Select(a.formPayer, a.modalParticipants).
				Label("Expense payer").
				Style(s.Width(s.Fill))
		})

		// Split mode segmented toggle
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text("Split Mode").Style(styleMutedSmall)
				ui.Spacer()
				ui.Segmented(a.formSplitTab, "Equal Split", "Custom Amounts").
					Label("Split mode")
			})

			ui.Show(func() bool {
				return a.formSplitTab.Get() == 0
			}, func() {
				// Equal split: member checkboxes + live per-person preview
				ui.Column().Style(
					s.Width(s.Fill),
					s.Background(colSubtleBg),
					s.BorderWidth(1),
					s.BorderColor(colDivider),
					s.Radius(10),
					s.Padding(12),
					s.Gap(8),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(12)).Children(func() {
						for _, p := range a.modalParticipants {
							if sig, ok := a.modalEqualChecked[p]; ok {
								ui.Checkbox(sig, p)
							}
						}
					})
					ui.Text(func() string {
						selected := 0
						for _, p := range a.modalParticipants {
							if sig, ok := a.modalEqualChecked[p]; ok && sig.Get() {
								selected++
							}
						}
						if selected == 0 {
							return "Select at least one person"
						}
						amt, err := ParseAmount(a.formAmount.Get())
						if err != nil {
							return fmt.Sprintf("%d selected · enter amount to preview per-person share", selected)
						}
						per := amt / int64(selected)
						rem := amt % int64(selected)
						if rem == 0 {
							return fmt.Sprintf("%d selected · %s / person", selected, FormatJPY(per))
						}
						return fmt.Sprintf("%d selected · %s–%s / person (exact ¥ split)", selected, FormatJPY(per), FormatJPY(per+1))
					}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), styleTabular)
				})
			}, func() {
				// Custom amounts: per-participant inputs + live remainder check
				ui.Column().Style(
					s.Width(s.Fill),
					s.Background(colSubtleBg),
					s.BorderWidth(1),
					s.BorderColor(colDivider),
					s.Radius(10),
					s.Padding(12),
					s.Gap(8),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						ui.Text("Enter each person's share (JPY)").Style(styleMutedSmall)
						ui.Spacer()
						ui.Button("Fill Equally").Style(styleIconTextBtn).OnClick(a.fillCustomEqually)
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						for _, p := range a.modalParticipants {
							name := p
							if sig, ok := a.modalCustomInputs[name]; ok {
								ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
									avatarDot(name, 20)
									ui.Text(name).Style(s.Width(96), s.FontSize(13), s.FontWeight(s.Medium))
									ui.TextInput(sig).
										Placeholder("0").
										OnChange(func() { a.formError.Set("") }).
										Label("Share for " + name).
										Style(s.Grow(1), s.Basis(0), styleTabular)
								})
							}
						}
					})

					// Live remainder status bar
					remStatus := ui.NewMemo(func() int64 {
						amt, err := ParseAmount(a.formAmount.Get())
						if err != nil {
							return math.MinInt64
						}
						var sum int64
						for _, p := range a.modalParticipants {
							if sig, ok := a.modalCustomInputs[p]; ok {
								v, perr := ParseShareAmount(sig.Get())
								if perr != nil {
									return math.MinInt64 + 1
								}
								sum += v
							}
						}
						return amt - sum
					})

					ui.Row().Style(
						s.Width(s.Fill),
						s.Radius(7),
						s.Padding(7, 10),
						s.When(func() bool { return remStatus.Get() == 0 }, s.Background(colPositiveBg)),
						s.When(func() bool { v := remStatus.Get(); return v > 0 }, s.Background(colWarningBg)),
						s.When(func() bool { v := remStatus.Get(); return v < 0 && v > math.MinInt64+1 }, s.Background(colNegativeBg)),
					).Children(func() {
						ui.Text(func() string {
							rem := remStatus.Get()
							switch {
							case rem == math.MinInt64:
								return "Enter total amount above to check remainder"
							case rem == math.MinInt64+1:
								return "Shares must be whole numbers ≥ 0"
							case rem == 0:
								return "✓ Remaining: ¥0 — Shares match total"
							case rem > 0:
								return fmt.Sprintf("Remaining: %s left to assign", FormatJPY(rem))
							default:
								return fmt.Sprintf("Over by %s — reduce shares", FormatJPY(-rem))
							}
						}).Style(
							s.FontSize(12),
							s.FontWeight(s.Semibold),
							styleTabular,
							s.TextColor(s.Palette.TextMuted),
							s.When(func() bool { return remStatus.Get() == 0 }, s.TextColor(colPositive)),
							s.When(func() bool { return remStatus.Get() > 0 }, s.TextColor(colWarningText)),
							s.When(func() bool { v := remStatus.Get(); return v < 0 && v > math.MinInt64+1 }, s.TextColor(colNegative)),
						)
					})
				})
			})
		})

		// Validation Error Banner
		ui.Show(func() bool {
			return a.formError.Get() != ""
		}, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Background(colNegativeBg),
				s.BorderWidth(1),
				s.BorderColor(colNegative),
				s.Radius(8),
				s.Padding(8, 10),
			).Children(func() {
				ui.Text(a.formError).Style(
					s.FontSize(12.5),
					s.FontWeight(s.Medium),
					s.TextColor(colNegative),
				)
			})
		})

		// Dialog Footer Buttons
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button("Cancel").Style(styleSubtleBtn).OnClick(func() {
				a.modalOpen.Set(false)
			})
			ui.PrimaryButton(func() string {
				if a.modalEditID.Get() != "" {
					return "Save Changes"
				}
				return "Add Expense"
			}).Label("Save Expense").Style(
				s.Padding(7, 16),
				s.Radius(8),
				s.FontWeight(s.Semibold),
			).OnClick(a.submitExpenseForm)
		})
	})
}

func formField(label string, content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Text(label).Style(styleMutedSmall)
		content()
	})
}

func avatarDot(name string, size float32) {
	initial := "?"
	if r, _ := utf8.DecodeRuneInString(strings.TrimSpace(name)); r != utf8.RuneError && r != 0 {
		initial = strings.ToUpper(string(r))
	}
	ui.Box().Style(
		s.Size(size),
		s.Radius(99),
		s.Background(participantColor(name)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
	).Children(func() {
		ui.Text(initial).Style(
			s.FontSize(size*0.52),
			s.FontWeight(s.Bold),
			s.TextColor(s.Hex("#FFFDF9")),
		)
	})
}
