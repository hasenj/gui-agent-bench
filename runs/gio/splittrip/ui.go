package main

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"strconv"
	"strings"
	"time"

	"gioui.org/io/clipboard"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
)

type App struct {
	trip     Trip
	dataPath string
	theme    *AppTheme

	// Header buttons
	addExpBtn widget.Clickable
	resetBtn  widget.Clickable
	themeBtn  widget.Clickable

	// Left & Right scroll containers
	leftList widget.List
	expList  widget.List

	// Participants section
	newPersonEd      widget.Editor
	addPersonBtn     widget.Clickable
	removePersonBtns map[string]*widget.Clickable
	personErr        string

	// Settlement section
	copyBtn     widget.Clickable
	copiedUntil time.Time
	statusMsg   string
	statusUntil time.Time

	// Filters
	catFilter          Category
	allCatFilterBtn    widget.Clickable
	catFilterBtns      map[Category]*widget.Clickable
	payerFilter        string
	payerFilterOpen    bool
	payerFilterBtn     widget.Clickable
	allPayerFilterBtn  widget.Clickable
	payerFilterOptBtns map[string]*widget.Clickable

	// Expense row buttons
	editExpBtns map[string]*widget.Clickable
	delExpBtns  map[string]*widget.Clickable

	// Add / Edit Expense modal
	modalOpen         bool
	editingID         string
	scrimClick        widget.Clickable
	modalCardClick    widget.Clickable
	modalCloseBtn     widget.Clickable
	modalCancelBtn    widget.Clickable
	modalSaveBtn      widget.Clickable
	modalList         widget.List
	descEd            widget.Editor
	amountEd          widget.Editor
	modalCategory     Category
	modalCatBtns      map[Category]*widget.Clickable
	modalPayer        string
	modalPayerOpen    bool
	modalPayerBtn     widget.Clickable
	modalPayerOptBtns map[string]*widget.Clickable
	modalSplitMode    SplitMode
	splitEqualBtn     widget.Clickable
	splitCustomBtn    widget.Clickable
	equalChecks       map[string]*widget.Bool
	customEds         map[string]*widget.Editor
	evenFillBtn       widget.Clickable
	modalErr          string
}

func NewApp(dataPath string) *App {
	trip, _, _ := LoadTrip(dataPath)
	a := &App{
		trip:               trip,
		dataPath:           dataPath,
		theme:              NewAppTheme(trip.DarkMode),
		removePersonBtns:   make(map[string]*widget.Clickable),
		catFilterBtns:      make(map[Category]*widget.Clickable),
		payerFilterOptBtns: make(map[string]*widget.Clickable),
		editExpBtns:        make(map[string]*widget.Clickable),
		delExpBtns:         make(map[string]*widget.Clickable),
		modalCatBtns:       make(map[Category]*widget.Clickable),
		modalPayerOptBtns:  make(map[string]*widget.Clickable),
		equalChecks:        make(map[string]*widget.Bool),
		customEds:          make(map[string]*widget.Editor),
	}
	a.leftList.Axis = layout.Vertical
	a.expList.Axis = layout.Vertical
	a.modalList.Axis = layout.Vertical
	a.newPersonEd.SingleLine = true
	a.newPersonEd.Submit = true
	a.descEd.SingleLine = true
	a.amountEd.SingleLine = true
	a.amountEd.InputHint = key.HintNumeric
	a.amountEd.Filter = "0123456789,"
	for _, cat := range AllCategories {
		a.catFilterBtns[cat] = &widget.Clickable{}
		a.modalCatBtns[cat] = &widget.Clickable{}
	}
	return a
}

func (a *App) save() {
	if a.dataPath == "" {
		return
	}
	_ = SaveTrip(a.dataPath, a.trip)
}

func (a *App) setStatus(gtx layout.Context, msg string) {
	a.statusMsg = msg
	a.statusUntil = gtx.Now.Add(3 * time.Second)
	gtx.Execute(op.InvalidateCmd{At: a.statusUntil})
}

func (a *App) ensureClickable(m map[string]*widget.Clickable, key string) *widget.Clickable {
	c, ok := m[key]
	if !ok {
		c = &widget.Clickable{}
		m[key] = c
	}
	return c
}

func (a *App) openAddModal() {
	a.modalOpen = true
	a.editingID = ""
	a.modalErr = ""
	a.modalPayerOpen = false
	a.descEd.SetText("")
	a.amountEd.SetText("")
	a.modalCategory = CategoryFood
	if len(a.trip.Participants) > 0 {
		a.modalPayer = a.trip.Participants[0]
	} else {
		a.modalPayer = ""
	}
	a.modalSplitMode = SplitEqual
	a.equalChecks = make(map[string]*widget.Bool, len(a.trip.Participants))
	a.customEds = make(map[string]*widget.Editor, len(a.trip.Participants))
	for _, p := range a.trip.Participants {
		a.equalChecks[p] = &widget.Bool{Value: true}
		ed := &widget.Editor{SingleLine: true, InputHint: key.HintNumeric, Filter: "0123456789,"}
		a.customEds[p] = ed
	}
}

func (a *App) openEditModal(e Expense) {
	a.modalOpen = true
	a.editingID = e.ID
	a.modalErr = ""
	a.modalPayerOpen = false
	a.descEd.SetText(e.Description)
	a.amountEd.SetText(strconv.FormatInt(e.Amount, 10))
	a.modalCategory = e.Category
	a.modalPayer = e.Payer
	a.modalSplitMode = e.SplitMode
	a.equalChecks = make(map[string]*widget.Bool, len(a.trip.Participants))
	a.customEds = make(map[string]*widget.Editor, len(a.trip.Participants))

	included := make(map[string]bool)
	for _, p := range e.Participants {
		included[p] = true
	}
	shares := ExpenseShares(e)
	for _, p := range a.trip.Participants {
		checked := included[p]
		if e.SplitMode == SplitCustom {
			checked = shares[p] > 0
		}
		a.equalChecks[p] = &widget.Bool{Value: checked}
		ed := &widget.Editor{SingleLine: true, InputHint: key.HintNumeric, Filter: "0123456789,"}
		if v := shares[p]; v > 0 {
			ed.SetText(strconv.FormatInt(v, 10))
		}
		a.customEds[p] = ed
	}
}

func (a *App) fillCustomEvenly() {
	amt, err := ParseJPY(a.amountEd.Text())
	if err != nil || amt <= 0 || len(a.trip.Participants) == 0 {
		return
	}
	n := int64(len(a.trip.Participants))
	base := amt / n
	rem := amt % n
	for i, p := range a.trip.Participants {
		share := base
		if int64(i) < rem {
			share++
		}
		if ed, ok := a.customEds[p]; ok {
			ed.SetText(strconv.FormatInt(share, 10))
		}
	}
}

func (a *App) handleAddParticipant(gtx layout.Context) {
	if err := a.trip.AddParticipant(a.newPersonEd.Text()); err != nil {
		a.personErr = err.Error()
		return
	}
	a.personErr = ""
	a.newPersonEd.SetText("")
	a.save()
	a.setStatus(gtx, "Participant added")
}

func (a *App) handleSaveModal(gtx layout.Context) {
	amt, err := ParseJPY(a.amountEd.Text())
	if err != nil || amt <= 0 {
		a.modalErr = "Enter a valid positive amount in JPY."
		return
	}
	exp := Expense{
		ID:          a.editingID,
		Description: a.descEd.Text(),
		Amount:      amt,
		Category:    a.modalCategory,
		Payer:       a.modalPayer,
		SplitMode:   a.modalSplitMode,
	}
	if a.modalSplitMode == SplitEqual {
		for _, p := range a.trip.Participants {
			if b, ok := a.equalChecks[p]; ok && b.Value {
				exp.Participants = append(exp.Participants, p)
			}
		}
	} else {
		exp.CustomShares = make(map[string]int64)
		for _, p := range a.trip.Participants {
			ed := a.customEds[p]
			if ed == nil || strings.TrimSpace(ed.Text()) == "" {
				continue
			}
			v, perr := ParseJPY(ed.Text())
			if perr != nil || v < 0 {
				a.modalErr = fmt.Sprintf("Invalid share amount for %s.", p)
				return
			}
			if v > 0 {
				exp.CustomShares[p] = v
			}
		}
	}

	if a.editingID == "" {
		if _, err := a.trip.AddExpense(exp); err != nil {
			a.modalErr = err.Error()
			return
		}
		a.setStatus(gtx, "Expense added")
	} else {
		if err := a.trip.UpdateExpense(exp); err != nil {
			a.modalErr = err.Error()
			return
		}
		a.setStatus(gtx, "Expense updated")
	}
	a.modalOpen = false
	a.modalErr = ""
	a.save()
}

func (a *App) Layout(gtx layout.Context) layout.Dimensions {
	// Process top-level clicks
	if a.addExpBtn.Clicked(gtx) {
		a.openAddModal()
	}
	if a.resetBtn.Clicked(gtx) {
		dark := a.trip.DarkMode
		a.trip = SeedTrip()
		a.trip.DarkMode = dark
		a.catFilter = ""
		a.payerFilter = ""
		a.payerFilterOpen = false
		a.personErr = ""
		a.modalOpen = false
		a.save()
		a.setStatus(gtx, "Reset to Kyoto Weekend sample")
	}
	if a.themeBtn.Clicked(gtx) {
		a.trip.DarkMode = !a.trip.DarkMode
		a.theme.SetDark(a.trip.DarkMode)
		a.save()
	}

	// Fill window canvas
	paint.Fill(gtx.Ops, a.theme.Colors.Bg)

	balances := a.trip.ComputeBalances()
	transfers := ComputeSettlements(balances)

	if a.copyBtn.Clicked(gtx) {
		summary := FormatSettlementSummary(&a.trip, balances, transfers)
		gtx.Execute(clipboard.WriteCmd{
			Type: "application/text",
			Data: io.NopCloser(strings.NewReader(summary)),
		})
		a.copiedUntil = gtx.Now.Add(2500 * time.Millisecond)
		gtx.Execute(op.InvalidateCmd{At: a.copiedUntil})
	}

	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.layoutHeader(gtx)
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
							layout.Flexed(0.43, func(gtx layout.Context) layout.Dimensions {
								return a.layoutLeftColumn(gtx, balances, transfers)
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(16)}.Layout),
							layout.Flexed(0.57, func(gtx layout.Context) layout.Dimensions {
								return a.layoutExpensesCard(gtx)
							}),
						)
					})
				}),
			)
		}),
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			if !a.modalOpen {
				return layout.Dimensions{}
			}
			return a.layoutExpenseModal(gtx)
		}),
	)
}

func (a *App) layoutHeader(gtx layout.Context) layout.Dimensions {
	c := a.theme.Colors
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Background{}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					paint.FillShape(gtx.Ops, c.HeaderBg, clip.Rect{Max: gtx.Constraints.Min}.Op())
					return layout.Dimensions{Size: gtx.Constraints.Min}
				},
				func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(12), Left: unit.Dp(20), Right: unit.Dp(20)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							// Brand mark + Title
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return drawPill(gtx, c.Accent, color.NRGBA{}, unit.Dp(9), layout.Inset{
											Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(10), Right: unit.Dp(10),
										}, func(gtx layout.Context) layout.Dimensions {
											return a.theme.Label(unit.Sp(14), "¥", fontMonoBold(), c.AccentText).Layout(gtx)
										})
									}),
									layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Baseline}.Layout(gtx,
													layout.Rigid(a.theme.Label(unit.Sp(17), a.trip.Name, fontBold(), c.TextPrimary).Layout),
													layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
													layout.Rigid(a.theme.Label(unit.Sp(11.5), "splittrip", fontMono(), c.TextMuted).Layout),
												)
											}),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												sub := fmt.Sprintf("%d %s · %d %s · Offline %s",
													len(a.trip.Participants), plural(len(a.trip.Participants), "person", "people"),
													len(a.trip.Expenses), plural(len(a.trip.Expenses), "expense", "expenses"),
													a.trip.Currency,
												)
												if a.statusMsg != "" && gtx.Now.Before(a.statusUntil) {
													sub = a.statusMsg
												}
												col := c.TextSecondary
												if a.statusMsg != "" && gtx.Now.Before(a.statusUntil) {
													col = c.Positive
												}
												return a.theme.Label(unit.Sp(11.5), sub, fontNormal(), col).Layout(gtx)
											}),
										)
									}),
								)
							}),
							layout.Flexed(1, layout.Spacer{}.Layout),
							// Total spend pill
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return drawPill(gtx, c.SurfaceSubtle, c.Border, unit.Dp(8), layout.Inset{
									Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(12), Right: unit.Dp(12),
								}, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(a.theme.Label(unit.Sp(11.5), "Total Spend", fontMedium(), c.TextSecondary).Layout),
										layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
										layout.Rigid(a.theme.Label(unit.Sp(14), FormatJPY(a.trip.TotalSpend()), fontMonoBold(), c.TextPrimary).Layout),
									)
								})
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
							// Add Expense button
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.theme.ActionButton(gtx, &a.addExpBtn, "+ Add Expense", c.Accent, c.AccentText, color.NRGBA{},
									layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(14), Right: unit.Dp(14)}, unit.Sp(12.5))
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
							// Reset Sample button
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.theme.ActionButton(gtx, &a.resetBtn, "Reset Sample", c.SurfaceSubtle, c.TextPrimary, c.Border,
									layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}, unit.Sp(12))
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
							// Theme toggle button
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								label := "Dark"
								if a.theme.Dark {
									label = "Light"
								}
								return a.theme.ActionButton(gtx, &a.themeBtn, label, c.SurfaceSubtle, c.TextPrimary, c.Border,
									layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}, unit.Sp(12))
							}),
						)
					})
				},
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return drawDivider(gtx, c.Border)
		}),
	)
}

func (a *App) layoutLeftColumn(gtx layout.Context, balances []PersonBalance, transfers []Transfer) layout.Dimensions {
	sections := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return a.layoutBalancesCard(gtx, balances)
		},
		func(gtx layout.Context) layout.Dimensions {
			return a.layoutSettlementCard(gtx, transfers)
		},
		func(gtx layout.Context) layout.Dimensions {
			return a.layoutParticipantsCard(gtx, balances)
		},
	}
	return a.leftList.Layout(gtx, len(sections), func(gtx layout.Context, i int) layout.Dimensions {
		bottom := unit.Dp(14)
		if i == len(sections)-1 {
			bottom = 0
		}
		return layout.Inset{Bottom: bottom}.Layout(gtx, sections[i])
	})
}

func (a *App) layoutBalancesCard(gtx layout.Context, balances []PersonBalance) layout.Dimensions {
	c := a.theme.Colors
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

	return drawCard(gtx, c, unit.Dp(10), layout.UniformInset(unit.Dp(16)), func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(a.theme.Label(unit.Sp(14.5), "Balances", fontBold(), c.TextPrimary).Layout),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return drawDot(gtx, c.Negative)
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
							layout.Rigid(a.theme.Label(unit.Sp(11), "Owes", fontNormal(), c.TextSecondary).Layout),
							layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return drawDot(gtx, c.Positive)
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
							layout.Rigid(a.theme.Label(unit.Sp(11), "Owed", fontNormal(), c.TextSecondary).Layout),
						)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		}

		for i, bal := range balances {
			b := bal
			isLast := i == len(balances)-1
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.layoutBalanceRow(gtx, b, maxAbs, isLast)
			}))
		}

		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func drawDot(gtx layout.Context, col color.NRGBA) layout.Dimensions {
	d := gtx.Dp(unit.Dp(8))
	sz := image.Point{X: d, Y: d}
	paint.FillShape(gtx.Ops, col, clip.UniformRRect(image.Rectangle{Max: sz}, d/2).Op(gtx.Ops))
	return layout.Dimensions{Size: sz}
}

func (a *App) layoutBalanceRow(gtx layout.Context, b PersonBalance, maxAbs int64, isLast bool) layout.Dimensions {
	c := a.theme.Colors
	netCol := c.TextSecondary
	statusTxt := "Settled"
	statusBg := c.SurfaceSubtle
	if b.Net > 0 {
		netCol = c.Positive
		statusTxt = "Owed"
		statusBg = c.PositiveSoft
	} else if b.Net < 0 {
		netCol = c.Negative
		statusTxt = "Owes"
		statusBg = c.NegativeSoft
	}

	bottom := unit.Dp(11)
	if isLast {
		bottom = 0
	}
	return layout.Inset{Bottom: bottom}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(a.theme.Label(unit.Sp(13.5), b.Name, fontBold(), c.TextPrimary).Layout),
					layout.Rigid(layout.Spacer{Width: unit.Dp(7)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return drawPill(gtx, statusBg, color.NRGBA{}, unit.Dp(5), layout.Inset{
							Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(6), Right: unit.Dp(6),
						}, a.theme.Label(unit.Sp(10.5), statusTxt, fontMedium(), netCol).Layout)
					}),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(a.theme.Label(unit.Sp(13.5), FormatSignedJPY(b.Net), fontMonoBold(), netCol).Layout),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(a.theme.Label(unit.Sp(11), "Paid ", fontNormal(), c.TextMuted).Layout),
					layout.Rigid(a.theme.Label(unit.Sp(11), FormatJPY(b.Paid), fontMono(), c.TextSecondary).Layout),
					layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
					layout.Rigid(a.theme.Label(unit.Sp(11), "Share ", fontNormal(), c.TextMuted).Layout),
					layout.Rigid(a.theme.Label(unit.Sp(11), FormatJPY(b.FairShare), fontMono(), c.TextSecondary).Layout),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.layoutDivergingBar(gtx, b.Net, maxAbs)
			}),
		)
	})
}

func (a *App) layoutDivergingBar(gtx layout.Context, net, maxAbs int64) layout.Dimensions {
	c := a.theme.Colors
	w := gtx.Constraints.Max.X
	h := gtx.Dp(unit.Dp(9))
	if w <= 0 {
		return layout.Dimensions{}
	}
	r := h / 2
	// Background track
	paint.FillShape(gtx.Ops, c.BarTrack, clip.UniformRRect(image.Rectangle{Max: image.Point{X: w, Y: h}}, r).Op(gtx.Ops))

	mid := w / 2
	halfW := mid - gtx.Dp(unit.Dp(2))
	if maxAbs > 0 && net != 0 && halfW > 0 {
		absNet := net
		if absNet < 0 {
			absNet = -absNet
		}
		barLen := int((absNet * int64(halfW)) / maxAbs)
		if barLen < gtx.Dp(unit.Dp(4)) {
			barLen = gtx.Dp(unit.Dp(4))
		}
		if net > 0 {
			rect := image.Rect(mid, 0, min(w, mid+barLen), h)
			paint.FillShape(gtx.Ops, c.Positive, clip.UniformRRect(rect, r).Op(gtx.Ops))
		} else {
			rect := image.Rect(max(0, mid-barLen), 0, mid, h)
			paint.FillShape(gtx.Ops, c.Negative, clip.UniformRRect(rect, r).Op(gtx.Ops))
		}
	}

	// Center zero-axis tick
	axisW := max(1, gtx.Dp(unit.Dp(1.5)))
	axisRect := image.Rect(mid-axisW/2, 0, mid+axisW-axisW/2, h)
	paint.FillShape(gtx.Ops, c.BarAxis, clip.Rect(axisRect).Op())

	return layout.Dimensions{Size: image.Point{X: w, Y: h}}
}

func (a *App) layoutSettlementCard(gtx layout.Context, transfers []Transfer) layout.Dimensions {
	c := a.theme.Colors
	copied := gtx.Now.Before(a.copiedUntil)

	return drawCard(gtx, c, unit.Dp(10), layout.UniformInset(unit.Dp(16)), func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(a.theme.Label(unit.Sp(14.5), "Settlement Plan", fontBold(), c.TextPrimary).Layout),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						cntTxt := fmt.Sprintf("%d %s", len(transfers), plural(len(transfers), "transfer", "transfers"))
						return drawPill(gtx, c.AccentSoft, color.NRGBA{}, unit.Dp(10), layout.Inset{
							Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(8), Right: unit.Dp(8),
						}, a.theme.Label(unit.Sp(11), cntTxt, fontMedium(), c.Accent).Layout)
					}),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btnLabel := "Copy Summary"
						btnBg := c.SurfaceSubtle
						btnFg := c.TextPrimary
						btnBorder := c.Border
						if copied {
							btnLabel = "Copied!"
							btnBg = c.PositiveSoft
							btnFg = c.Positive
							btnBorder = c.Positive
						}
						return a.theme.ActionButton(gtx, &a.copyBtn, btnLabel, btnBg, btnFg, btnBorder,
							layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(5), Left: unit.Dp(10), Right: unit.Dp(10)}, unit.Sp(11.5))
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		}

		if len(transfers) == 0 {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return drawPill(gtx, c.PositiveSoft, color.NRGBA{}, unit.Dp(8), layout.UniformInset(unit.Dp(12)),
					a.theme.Label(unit.Sp(12.5), "Everyone is settled up — no transfers needed.", fontMedium(), c.Positive).Layout)
			}))
		} else {
			for i, tr := range transfers {
				t := tr
				bottom := unit.Dp(7)
				if i == len(transfers)-1 {
					bottom = 0
				}
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Bottom: bottom}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return drawPill(gtx, c.SurfaceSubtle, c.Divider, unit.Dp(8), layout.Inset{
							Top: unit.Dp(9), Bottom: unit.Dp(9), Left: unit.Dp(12), Right: unit.Dp(12),
						}, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(a.theme.Label(unit.Sp(13), t.From, fontBold(), c.Negative).Layout),
								layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
								layout.Rigid(a.theme.Label(unit.Sp(13), "→", fontBold(), c.TextMuted).Layout),
								layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
								layout.Rigid(a.theme.Label(unit.Sp(13), t.To, fontBold(), c.Positive).Layout),
								layout.Flexed(1, layout.Spacer{}.Layout),
								layout.Rigid(a.theme.Label(unit.Sp(13.5), FormatJPY(t.Amount), fontMonoBold(), c.TextPrimary).Layout),
							)
						})
					})
				}))
			}
		}

		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (a *App) layoutParticipantsCard(gtx layout.Context, balances []PersonBalance) layout.Dimensions {
	c := a.theme.Colors

	// Handle Enter submit on participant editor
	for {
		ev, ok := a.newPersonEd.Update(gtx)
		if !ok {
			break
		}
		if _, isSubmit := ev.(widget.SubmitEvent); isSubmit {
			a.handleAddParticipant(gtx)
		}
	}
	if a.addPersonBtn.Clicked(gtx) {
		a.handleAddParticipant(gtx)
	}

	// Process remove clicks
	for _, b := range balances {
		btn := a.ensureClickable(a.removePersonBtns, b.Name)
		if btn.Clicked(gtx) {
			if err := a.trip.RemoveParticipant(b.Name); err != nil {
				a.personErr = err.Error()
			} else {
				a.personErr = ""
				if a.payerFilter == b.Name {
					a.payerFilter = ""
				}
				a.save()
				a.setStatus(gtx, fmt.Sprintf("Removed %s", b.Name))
			}
		}
	}

	return drawCard(gtx, c, unit.Dp(10), layout.UniformInset(unit.Dp(16)), func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(a.theme.Label(unit.Sp(14.5), fmt.Sprintf("Participants (%d)", len(a.trip.Participants)), fontBold(), c.TextPrimary).Layout),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(a.theme.Label(unit.Sp(11), "0-expense members can be removed", fontNormal(), c.TextMuted).Layout),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			// Add participant row
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.theme.InputBox(gtx, &a.newPersonEd, "Add participant name...", false)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.theme.ActionButton(gtx, &a.addPersonBtn, "Add", c.Accent, c.AccentText, color.NRGBA{},
							layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(14), Right: unit.Dp(14)}, unit.Sp(12.5))
					}),
				)
			}),
		}

		if a.personErr != "" {
			children = append(children,
				layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
				layout.Rigid(a.theme.Label(unit.Sp(11.5), a.personErr, fontMedium(), c.Negative).Layout),
			)
		}

		children = append(children, layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout))

		// Participant rows in 2-column grid
		for i := 0; i < len(balances); i += 2 {
			left := balances[i]
			hasRight := i+1 < len(balances)
			var right PersonBalance
			if hasRight {
				right = balances[i+1]
			}
			bottom := unit.Dp(7)
			if i+2 >= len(balances) {
				bottom = 0
			}
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: bottom}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.layoutParticipantTile(gtx, left)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							if !hasRight {
								return layout.Dimensions{}
							}
							return a.layoutParticipantTile(gtx, right)
						}),
					)
				})
			}))
		}

		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (a *App) layoutParticipantTile(gtx layout.Context, b PersonBalance) layout.Dimensions {
	c := a.theme.Colors
	canRemove := b.ExpenseCount == 0
	btn := a.ensureClickable(a.removePersonBtns, b.Name)
	return drawPill(gtx, c.SurfaceSubtle, c.Divider, unit.Dp(8), layout.Inset{
		Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(10), Right: unit.Dp(8),
	}, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(a.theme.Label(unit.Sp(12.5), b.Name, fontBold(), c.TextPrimary).Layout),
					layout.Rigid(a.theme.Label(unit.Sp(10.5),
						fmt.Sprintf("%d %s", b.ExpenseCount, plural(b.ExpenseCount, "expense", "expenses")),
						fontNormal(), c.TextMuted).Layout),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if canRemove {
					return a.theme.ActionButton(gtx, btn, "×", c.NegativeSoft, c.Negative, color.NRGBA{},
						layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(7), Right: unit.Dp(7)}, unit.Sp(12))
				}
				return drawPill(gtx, c.Surface, c.Border, unit.Dp(5), layout.Inset{
					Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(6), Right: unit.Dp(6),
				}, a.theme.Label(unit.Sp(10), "Active", fontNormal(), c.TextMuted).Layout)
			}),
		)
	})
}

func (a *App) layoutExpensesCard(gtx layout.Context) layout.Dimensions {
	c := a.theme.Colors

	// Process filter clicks
	if a.allCatFilterBtn.Clicked(gtx) {
		a.catFilter = ""
	}
	for _, cat := range AllCategories {
		if a.catFilterBtns[cat].Clicked(gtx) {
			if a.catFilter == cat {
				a.catFilter = ""
			} else {
				a.catFilter = cat
			}
		}
	}
	if a.payerFilterBtn.Clicked(gtx) {
		a.payerFilterOpen = !a.payerFilterOpen
	}
	if a.allPayerFilterBtn.Clicked(gtx) {
		a.payerFilter = ""
		a.payerFilterOpen = false
	}
	for _, p := range a.trip.Participants {
		if a.ensureClickable(a.payerFilterOptBtns, p).Clicked(gtx) {
			a.payerFilter = p
			a.payerFilterOpen = false
		}
	}

	filtered := a.trip.FilteredExpenses(a.catFilter, a.payerFilter)
	var filteredSum int64
	for _, e := range filtered {
		filteredSum += e.Amount
	}

	// Process edit/delete clicks on visible expenses
	for _, e := range filtered {
		if a.ensureClickable(a.editExpBtns, e.ID).Clicked(gtx) {
			a.openEditModal(e)
			break
		}
		if a.ensureClickable(a.delExpBtns, e.ID).Clicked(gtx) {
			a.trip.DeleteExpense(e.ID)
			a.save()
			a.setStatus(gtx, fmt.Sprintf("Deleted %q", e.Description))
			filtered = a.trip.FilteredExpenses(a.catFilter, a.payerFilter)
			break
		}
	}

	return drawCard(gtx, c, unit.Dp(10), layout.UniformInset(unit.Dp(16)), func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			// Card Header
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(a.theme.Label(unit.Sp(15), "Expenses", fontBold(), c.TextPrimary).Layout),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(a.theme.Label(unit.Sp(12),
						fmt.Sprintf("%d shown · ", len(filtered)),
						fontNormal(), c.TextSecondary).Layout),
					layout.Rigid(a.theme.Label(unit.Sp(12.5), FormatJPY(filteredSum), fontMonoBold(), c.TextPrimary).Layout),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			// Category filter pills + Payer filter dropdown trigger
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.layoutExpenseFilterBar(gtx)
			}),
			// Optional expanded payer filter options
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !a.payerFilterOpen {
					return layout.Dimensions{}
				}
				return a.layoutPayerFilterOptions(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
			// Table column headers
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(10), Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, a.theme.Label(unit.Sp(11), "DESCRIPTION & SPLIT", fontMedium(), c.TextMuted).Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							w := gtx.Dp(unit.Dp(82))
							gtx.Constraints.Min.X = w
							gtx.Constraints.Max.X = w
							return a.theme.Label(unit.Sp(11), "CATEGORY", fontMedium(), c.TextMuted).Layout(gtx)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							w := gtx.Dp(unit.Dp(64))
							gtx.Constraints.Min.X = w
							gtx.Constraints.Max.X = w
							return a.theme.Label(unit.Sp(11), "PAYER", fontMedium(), c.TextMuted).Layout(gtx)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							w := gtx.Dp(unit.Dp(86))
							gtx.Constraints.Min.X = w
							gtx.Constraints.Max.X = w
							lbl := a.theme.Label(unit.Sp(11), "AMOUNT", fontMedium(), c.TextMuted)
							lbl.Alignment = text.End
							return lbl.Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							w := gtx.Dp(unit.Dp(78))
							return layout.Dimensions{Size: image.Point{X: w, Y: 1}}
						}),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return drawDivider(gtx, c.Border)
			}),
			// Expense rows list
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if len(filtered) == 0 {
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						msg := "No expenses match the current filters."
						if len(a.trip.Expenses) == 0 {
							msg = "No expenses yet. Click + Add Expense to record one."
						}
						return a.theme.Label(unit.Sp(13), msg, fontNormal(), c.TextMuted).Layout(gtx)
					})
				}
				return a.expList.Layout(gtx, len(filtered), func(gtx layout.Context, i int) layout.Dimensions {
					return a.layoutExpenseRow(gtx, filtered[i], i == len(filtered)-1)
				})
			}),
		)
	})
}

func (a *App) layoutExpenseFilterBar(gtx layout.Context) layout.Dimensions {
	c := a.theme.Colors
	chip := func(btn *widget.Clickable, label string, active bool) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			bg := c.SurfaceSubtle
			fg := c.TextSecondary
			border := c.Border
			if active {
				bg = c.Accent
				fg = c.AccentText
				border = color.NRGBA{}
			}
			return layout.Inset{Right: unit.Dp(5)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.theme.ActionButton(gtx, btn, label, bg, fg, border,
					layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(5), Left: unit.Dp(9), Right: unit.Dp(9)}, unit.Sp(11.5))
			})
		})
	}

	items := []layout.FlexChild{
		chip(&a.allCatFilterBtn, "All", a.catFilter == ""),
	}
	for _, cat := range AllCategories {
		items = append(items, chip(a.catFilterBtns[cat], string(cat), a.catFilter == cat))
	}
	items = append(items,
		layout.Flexed(1, layout.Spacer{}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			payerTxt := "Payer: All"
			bg := c.SurfaceSubtle
			fg := c.TextPrimary
			border := c.Border
			if a.payerFilter != "" {
				payerTxt = fmt.Sprintf("Payer: %s", a.payerFilter)
				bg = c.AccentSoft
				fg = c.Accent
				border = c.Accent
			}
			return a.payerFilterBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				fill := bg
				if a.payerFilterBtn.Hovered() {
					fill = shiftBrightness(bg, a.theme.Dark)
				}
				return drawPill(gtx, fill, border, unit.Dp(7), layout.Inset{
					Top: unit.Dp(5), Bottom: unit.Dp(5), Left: unit.Dp(10), Right: unit.Dp(9),
				}, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(a.theme.Label(unit.Sp(11.5), payerTxt, fontMedium(), fg).Layout),
						layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return drawChevronDown(gtx, fg)
						}),
					)
				})
			})
		}),
	)

	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, items...)
}

func (a *App) layoutPayerFilterOptions(gtx layout.Context) layout.Dimensions {
	c := a.theme.Colors
	return layout.Inset{Top: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return drawPill(gtx, c.SurfaceSubtle, c.Border, unit.Dp(8), layout.Inset{
			Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(8), Right: unit.Dp(8),
		}, func(gtx layout.Context) layout.Dimensions {
			opts := []layout.FlexChild{
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: unit.Dp(6)}.Layout(gtx,
						a.theme.Label(unit.Sp(11), "Filter by payer:", fontMedium(), c.TextMuted).Layout)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					bg, fg := c.Surface, c.TextSecondary
					if a.payerFilter == "" {
						bg, fg = c.Accent, c.AccentText
					}
					return layout.Inset{Right: unit.Dp(5)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.theme.ActionButton(gtx, &a.allPayerFilterBtn, "All", bg, fg, c.Border,
							layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(9), Right: unit.Dp(9)}, unit.Sp(11.5))
					})
				}),
			}
			for _, p := range a.trip.Participants {
				name := p
				opts = append(opts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					bg, fg := c.Surface, c.TextPrimary
					if a.payerFilter == name {
						bg, fg = c.Accent, c.AccentText
					}
					return layout.Inset{Right: unit.Dp(5)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.theme.ActionButton(gtx, a.ensureClickable(a.payerFilterOptBtns, name), name, bg, fg, c.Border,
							layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(9), Right: unit.Dp(9)}, unit.Sp(11.5))
					})
				}))
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, opts...)
		})
	})
}

func (a *App) layoutExpenseRow(gtx layout.Context, e Expense, isLast bool) layout.Dimensions {
	c := a.theme.Colors
	badge := c.CategoryBadge(e.Category, a.theme.Dark)
	editBtn := a.ensureClickable(a.editExpBtns, e.ID)
	delBtn := a.ensureClickable(a.delExpBtns, e.ID)

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(11), Bottom: unit.Dp(11), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					// Description & Split metadata
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									lbl := a.theme.Label(unit.Sp(13.5), e.Description, fontMedium(), c.TextPrimary)
									lbl.MaxLines = 1
									return lbl.Layout(gtx)
								}),
								layout.Rigid(layout.Spacer{Height: unit.Dp(2)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.theme.Label(unit.Sp(11), SplitSummaryLabel(e), fontNormal(), c.TextMuted).Layout(gtx)
								}),
							)
						})
					}),
					// Category badge
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						w := gtx.Dp(unit.Dp(82))
						gtx.Constraints.Min.X = w
						gtx.Constraints.Max.X = w
						return layout.W.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return drawPill(gtx, badge.Bg, color.NRGBA{}, unit.Dp(6), layout.Inset{
								Top: unit.Dp(3), Bottom: unit.Dp(3), Left: unit.Dp(8), Right: unit.Dp(8),
							}, a.theme.Label(unit.Sp(11), string(e.Category), fontMedium(), badge.Fg).Layout)
						})
					}),
					// Payer
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						w := gtx.Dp(unit.Dp(64))
						gtx.Constraints.Min.X = w
						gtx.Constraints.Max.X = w
						return a.theme.Label(unit.Sp(12.5), e.Payer, fontMedium(), c.TextSecondary).Layout(gtx)
					}),
					// Tabular JPY Amount
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						w := gtx.Dp(unit.Dp(86))
						gtx.Constraints.Min.X = w
						gtx.Constraints.Max.X = w
						lbl := a.theme.Label(unit.Sp(13.5), FormatJPY(e.Amount), fontMonoBold(), c.TextPrimary)
						lbl.Alignment = text.End
						return lbl.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
					// Edit & Delete buttons
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						w := gtx.Dp(unit.Dp(78))
						gtx.Constraints.Min.X = w
						return layout.E.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.theme.ActionButton(gtx, editBtn, "Edit", c.SurfaceSubtle, c.TextPrimary, c.Border,
										layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(8), Right: unit.Dp(8)}, unit.Sp(11))
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.theme.ActionButton(gtx, delBtn, "Del", c.NegativeSoft, c.Negative, color.NRGBA{},
										layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(8), Right: unit.Dp(8)}, unit.Sp(11))
								}),
							)
						})
					}),
				)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if isLast {
				return layout.Dimensions{}
			}
			return drawDivider(gtx, c.Divider)
		}),
	)
}

func (a *App) layoutExpenseModal(gtx layout.Context) layout.Dimensions {
	c := a.theme.Colors

	// Handle modal button clicks
	if a.modalCloseBtn.Clicked(gtx) || a.modalCancelBtn.Clicked(gtx) {
		a.modalOpen = false
		return layout.Dimensions{}
	}
	if a.splitEqualBtn.Clicked(gtx) {
		a.modalSplitMode = SplitEqual
		a.modalErr = ""
	}
	if a.splitCustomBtn.Clicked(gtx) {
		a.modalSplitMode = SplitCustom
		a.modalErr = ""
		// Pre-fill evenly if all custom inputs are currently blank
		allBlank := true
		for _, p := range a.trip.Participants {
			if ed := a.customEds[p]; ed != nil && strings.TrimSpace(ed.Text()) != "" {
				allBlank = false
				break
			}
		}
		if allBlank {
			a.fillCustomEvenly()
		}
	}
	if a.evenFillBtn.Clicked(gtx) {
		a.fillCustomEvenly()
	}
	for _, cat := range AllCategories {
		if a.modalCatBtns[cat].Clicked(gtx) {
			a.modalCategory = cat
		}
	}
	if a.modalPayerBtn.Clicked(gtx) {
		a.modalPayerOpen = !a.modalPayerOpen
	}
	for _, p := range a.trip.Participants {
		if a.ensureClickable(a.modalPayerOptBtns, p).Clicked(gtx) {
			a.modalPayer = p
			a.modalPayerOpen = false
		}
	}
	if a.modalSaveBtn.Clicked(gtx) {
		a.handleSaveModal(gtx)
		if !a.modalOpen {
			return layout.Dimensions{}
		}
	}
	if a.scrimClick.Clicked(gtx) {
		a.modalOpen = false
		return layout.Dimensions{}
	}
	// Consume clicks inside the modal card so they don't close the modal via scrimClick.
	_ = a.modalCardClick.Clicked(gtx)

	return layout.Stack{Alignment: layout.Center}.Layout(gtx,
		// Dimmed clickable scrim
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return a.scrimClick.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				paint.FillShape(gtx.Ops, c.Scrim, clip.Rect{Max: gtx.Constraints.Max}.Op())
				return layout.Dimensions{Size: gtx.Constraints.Max}
			})
		}),
		// Centered modal dialog card
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			maxW := min(gtx.Dp(unit.Dp(540)), gtx.Constraints.Max.X-gtx.Dp(unit.Dp(40)))
			maxH := min(gtx.Dp(unit.Dp(640)), gtx.Constraints.Max.Y-gtx.Dp(unit.Dp(40)))
			gtx.Constraints = layout.Constraints{
				Min: image.Point{X: maxW},
				Max: image.Point{X: maxW, Y: maxH},
			}
			return a.modalCardClick.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return drawCard(gtx, c, unit.Dp(12), layout.UniformInset(unit.Dp(20)), func(gtx layout.Context) layout.Dimensions {
					return a.layoutModalBody(gtx)
				})
			})
		}),
	)
}

func (a *App) layoutModalBody(gtx layout.Context) layout.Dimensions {
	c := a.theme.Colors
	title := "Add Expense"
	saveTxt := "Save Expense"
	if a.editingID != "" {
		title = "Edit Expense"
		saveTxt = "Save Changes"
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		// Header
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(a.theme.Label(unit.Sp(16.5), title, fontBold(), c.TextPrimary).Layout),
				layout.Flexed(1, layout.Spacer{}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.theme.ActionButton(gtx, &a.modalCloseBtn, "×", c.SurfaceSubtle, c.TextSecondary, c.Border,
						layout.Inset{Top: unit.Dp(3), Bottom: unit.Dp(3), Left: unit.Dp(9), Right: unit.Dp(9)}, unit.Sp(14))
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return drawDivider(gtx, c.Divider)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		// Scrollable form body
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			fields := []layout.Widget{
				// Description
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(a.theme.Label(unit.Sp(11.5), "Description", fontMedium(), c.TextSecondary).Layout),
						layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.theme.InputBox(gtx, &a.descEd, "e.g., Gion Ramen & Gyoza", false)
						}),
					)
				},
				// Amount & Payer side by side
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(a.theme.Label(unit.Sp(11.5), "Amount (JPY ¥)", fontMedium(), c.TextSecondary).Layout),
								layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.theme.InputBox(gtx, &a.amountEd, "e.g., 6400", true)
								}),
							)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(a.theme.Label(unit.Sp(11.5), "Paid By", fontMedium(), c.TextSecondary).Layout),
								layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									payerLabel := a.modalPayer
									if payerLabel == "" {
										payerLabel = "Select payer"
									}
									return a.modalPayerBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return drawPill(gtx, c.SurfaceSubtle, c.Border, unit.Dp(7), layout.Inset{
											Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(10), Right: unit.Dp(10),
										}, func(gtx layout.Context) layout.Dimensions {
											return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
												layout.Flexed(1, a.theme.Label(unit.Sp(13), payerLabel, fontMedium(), c.TextPrimary).Layout),
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													return drawChevronDown(gtx, c.TextMuted)
												}),
											)
										})
									})
								}),
							)
						}),
					)
				},
				// Expanded payer dropdown options
				func(gtx layout.Context) layout.Dimensions {
					if !a.modalPayerOpen {
						return layout.Dimensions{}
					}
					return drawPill(gtx, c.SurfaceSubtle, c.Border, unit.Dp(8), layout.UniformInset(unit.Dp(8)), func(gtx layout.Context) layout.Dimensions {
						var opts []layout.FlexChild
						for _, p := range a.trip.Participants {
							name := p
							opts = append(opts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								bg, fg := c.Surface, c.TextPrimary
								if a.modalPayer == name {
									bg, fg = c.Accent, c.AccentText
								}
								return layout.Inset{Right: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return a.theme.ActionButton(gtx, a.ensureClickable(a.modalPayerOptBtns, name), name, bg, fg, c.Border,
										layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(5), Left: unit.Dp(10), Right: unit.Dp(10)}, unit.Sp(12))
								})
							}))
						}
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, opts...)
					})
				},
				// Category picker
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(a.theme.Label(unit.Sp(11.5), "Category", fontMedium(), c.TextSecondary).Layout),
						layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							var chips []layout.FlexChild
							for _, cat := range AllCategories {
								catVal := cat
								active := a.modalCategory == catVal
								bg, fg, border := c.SurfaceSubtle, c.TextSecondary, c.Border
								if active {
									bc := c.CategoryBadge(catVal, a.theme.Dark)
									bg, fg, border = bc.Bg, bc.Fg, bc.Fg
								}
								chips = append(chips, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Right: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return a.theme.ActionButton(gtx, a.modalCatBtns[catVal], string(catVal), bg, fg, border,
											layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(11), Right: unit.Dp(11)}, unit.Sp(12))
									})
								}))
							}
							return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, chips...)
						}),
					)
				},
				// Split mode & member allocation
				func(gtx layout.Context) layout.Dimensions {
					return a.layoutModalSplitSection(gtx)
				},
			}
			return a.modalList.Layout(gtx, len(fields), func(gtx layout.Context, i int) layout.Dimensions {
				return layout.Inset{Bottom: unit.Dp(12)}.Layout(gtx, fields[i])
			})
		}),
		// Error message
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if a.modalErr == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return drawPill(gtx, c.NegativeSoft, c.Negative, unit.Dp(7), layout.Inset{
					Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(10), Right: unit.Dp(10),
				}, a.theme.Label(unit.Sp(12), a.modalErr, fontMedium(), c.Negative).Layout)
			})
		}),
		// Footer actions
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return drawDivider(gtx, c.Divider)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, layout.Spacer{}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.theme.ActionButton(gtx, &a.modalCancelBtn, "Cancel", c.SurfaceSubtle, c.TextPrimary, c.Border,
						layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(16), Right: unit.Dp(16)}, unit.Sp(12.5))
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.theme.ActionButton(gtx, &a.modalSaveBtn, saveTxt, c.Accent, c.AccentText, color.NRGBA{},
						layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(18), Right: unit.Dp(18)}, unit.Sp(12.5))
				}),
			)
		}),
	)
}

func (a *App) layoutModalSplitSection(gtx layout.Context) layout.Dimensions {
	c := a.theme.Colors
	totalAmt, amtErr := ParseJPY(a.amountEd.Text())
	if amtErr != nil || totalAmt < 0 {
		totalAmt = 0
	}

	equalBg, equalFg := c.SurfaceSubtle, c.TextSecondary
	customBg, customFg := c.SurfaceSubtle, c.TextSecondary
	if a.modalSplitMode == SplitEqual {
		equalBg, equalFg = c.Accent, c.AccentText
	} else {
		customBg, customFg = c.Accent, c.AccentText
	}

	children := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(a.theme.Label(unit.Sp(11.5), "Split Mode", fontMedium(), c.TextSecondary).Layout),
				layout.Flexed(1, layout.Spacer{}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.theme.ActionButton(gtx, &a.splitEqualBtn, "Equal Split", equalBg, equalFg, c.Border,
						layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(5), Left: unit.Dp(11), Right: unit.Dp(11)}, unit.Sp(11.5))
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.theme.ActionButton(gtx, &a.splitCustomBtn, "Custom Amounts", customBg, customFg, c.Border,
						layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(5), Left: unit.Dp(11), Right: unit.Dp(11)}, unit.Sp(11.5))
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
	}

	if a.modalSplitMode == SplitEqual {
		selectedCount := 0
		for _, p := range a.trip.Participants {
			if b, ok := a.equalChecks[p]; ok && b.Value {
				selectedCount++
			}
		}
		var perPerson int64
		if selectedCount > 0 && totalAmt > 0 {
			perPerson = totalAmt / int64(selectedCount)
		}
		for _, p := range a.trip.Participants {
			name := p
			b, ok := a.equalChecks[name]
			if !ok {
				b = &widget.Bool{Value: true}
				a.equalChecks[name] = b
			}
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						bg := c.SurfaceSubtle
						border := c.Border
						mark := "[ ]"
						markCol := c.TextMuted
						if b.Value {
							bg = c.AccentSoft
							border = c.Accent
							mark = "[x]"
							markCol = c.Accent
						}
						return drawPill(gtx, bg, border, unit.Dp(7), layout.Inset{
							Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(10), Right: unit.Dp(12),
						}, func(gtx layout.Context) layout.Dimensions {
							shareTxt := "¥0"
							if b.Value && selectedCount > 0 {
								shareTxt = FormatJPY(perPerson)
							}
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(a.theme.Label(unit.Sp(12), mark, fontMonoBold(), markCol).Layout),
								layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
								layout.Flexed(1, a.theme.Label(unit.Sp(13), name, fontMedium(), c.TextPrimary).Layout),
								layout.Rigid(a.theme.Label(unit.Sp(12.5), shareTxt, fontMono(), c.TextSecondary).Layout),
							)
						})
					})
				})
			}))
		}
	} else {
		var customSum int64
		for _, p := range a.trip.Participants {
			if ed := a.customEds[p]; ed != nil {
				if v, err := ParseJPY(ed.Text()); err == nil && v > 0 {
					customSum += v
				}
			}
		}
		rem := totalAmt - customSum
		remTxt := "Balanced (¥0 remaining)"
		remBg, remFg := c.PositiveSoft, c.Positive
		if totalAmt == 0 {
			remTxt = "Enter a total amount above"
			remBg, remFg = c.SurfaceSubtle, c.TextMuted
		} else if rem > 0 {
			remTxt = fmt.Sprintf("Remaining: %s to assign", FormatJPY(rem))
			remBg, remFg = c.WarningSoft, c.Warning
		} else if rem < 0 {
			remTxt = fmt.Sprintf("Over by %s", FormatJPY(-rem))
			remBg, remFg = c.NegativeSoft, c.Negative
		}

		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return drawPill(gtx, remBg, color.NRGBA{}, unit.Dp(7), layout.Inset{
							Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10),
						}, a.theme.Label(unit.Sp(11.5), remTxt, fontMedium(), remFg).Layout)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.theme.ActionButton(gtx, &a.evenFillBtn, "Fill Evenly", c.SurfaceSubtle, c.TextPrimary, c.Border,
							layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10)}, unit.Sp(11.5))
					}),
				)
			})
		}))

		for _, p := range a.trip.Participants {
			name := p
			ed, ok := a.customEds[name]
			if !ok {
				ed = &widget.Editor{SingleLine: true, InputHint: key.HintNumeric, Filter: "0123456789,"}
				a.customEds[name] = ed
			}
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, a.theme.Label(unit.Sp(13), name, fontMedium(), c.TextPrimary).Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Dp(unit.Dp(140))
							gtx.Constraints.Max.X = gtx.Dp(unit.Dp(140))
							return a.theme.InputBox(gtx, ed, "0", true)
						}),
					)
				})
			}))
		}
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}
