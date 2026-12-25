package main

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	filterAllCategories = "All categories"
	filterAllPayers     = "All payers"
)

// SplitTripUI coordinates state, persistence, theme switching, and UI views.
type SplitTripUI struct {
	app   fyne.App
	win   fyne.Window
	store *Store
	trip  *Trip
	theme *SplitTripTheme

	categoryFilter string
	payerFilter    string
	addMemberErr   string
	addMemberDraft string
	copiedFeedback bool
	copySeq        atomic.Int64

	// Root stack container so theme + content rebuild cleanly in place.
	root *fyne.Container

	// Key interactive widgets kept accessible for testing and programmatic verification.
	addExpenseBtn      *widget.Button
	resetBtn           *widget.Button
	themeBtn           *widget.Button
	categoryFilterSel  *widget.Select
	payerFilterSel     *widget.Select
	participantEntry   *widget.Entry
	addParticipantBtn  *widget.Button
	copySummaryBtn     *widget.Button
}

// NewSplitTripUI creates and builds the full desktop UI inside the provided app and window.
func NewSplitTripUI(a fyne.App, w fyne.Window, store *Store, dark bool) (*SplitTripUI, error) {
	trip, err := store.LoadOrSeed()
	if err != nil {
		// Fall back cleanly to seeded trip while still surfacing the error if caller cares.
		if trip == nil {
			trip = SeedTrip()
		}
	}

	th := NewSplitTripTheme(dark)
	a.Settings().SetTheme(th)

	u := &SplitTripUI{
		app:            a,
		win:            w,
		store:          store,
		trip:           trip,
		theme:          th,
		categoryFilter: filterAllCategories,
		payerFilter:    filterAllPayers,
		root:           container.NewStack(),
	}

	w.SetPadded(false)
	u.rebuild()
	w.SetContent(u.root)
	return u, err
}

// SetDark switches between light and dark theme and refreshes the entire interface.
func (u *SplitTripUI) SetDark(dark bool) {
	if u.theme.Dark == dark {
		return
	}
	u.theme = NewSplitTripTheme(dark)
	u.app.Settings().SetTheme(u.theme)
	u.rebuild()
}

// ToggleTheme switches between light and dark mode.
func (u *SplitTripUI) ToggleTheme() {
	u.SetDark(!u.theme.Dark)
}

// AddExpense validates, appends, persists, and refreshes the UI.
func (u *SplitTripUI) AddExpense(e Expense) (Expense, error) {
	created, err := u.trip.AddExpense(e)
	if err != nil {
		return Expense{}, err
	}
	_ = u.store.Save(u.trip)
	u.rebuild()
	return created, nil
}

// UpdateExpense validates, updates, persists, and refreshes the UI.
func (u *SplitTripUI) UpdateExpense(e Expense) error {
	if err := u.trip.UpdateExpense(e); err != nil {
		return err
	}
	_ = u.store.Save(u.trip)
	u.rebuild()
	return nil
}

// DeleteExpense deletes an expense by ID, persists, and refreshes the UI.
func (u *SplitTripUI) DeleteExpense(id int) {
	if u.trip.DeleteExpense(id) {
		_ = u.store.Save(u.trip)
		u.rebuild()
	}
}

// AddParticipant validates and adds a traveler, persists, and refreshes.
func (u *SplitTripUI) AddParticipant(name string) error {
	if err := u.trip.AddParticipant(name); err != nil {
		u.addMemberErr = err.Error()
		u.addMemberDraft = name
		u.rebuild()
		return err
	}
	u.addMemberErr = ""
	u.addMemberDraft = ""
	_ = u.store.Save(u.trip)
	u.rebuild()
	return nil
}

// RemoveParticipant removes a traveler who has no expenses, persists, and refreshes.
func (u *SplitTripUI) RemoveParticipant(name string) error {
	if err := u.trip.RemoveParticipant(name); err != nil {
		u.addMemberErr = err.Error()
		u.rebuild()
		return err
	}
	if u.payerFilter == name {
		u.payerFilter = filterAllPayers
	}
	u.addMemberErr = ""
	_ = u.store.Save(u.trip)
	u.rebuild()
	return nil
}

// ResetSample restores the seeded Kyoto Weekend sample trip and persists it.
func (u *SplitTripUI) ResetSample() {
	trip, _ := u.store.ResetSample()
	u.trip = trip
	u.categoryFilter = filterAllCategories
	u.payerFilter = filterAllPayers
	u.addMemberErr = ""
	u.addMemberDraft = ""
	u.copiedFeedback = false
	u.rebuild()
}

// CopySettlementSummary copies the plain-text settlement breakdown to the clipboard
// and shows temporary visual confirmation.
func (u *SplitTripUI) CopySettlementSummary() string {
	balances := ComputeBalances(u.trip)
	transfers := ComputeSettlement(balances)
	summary := FormatSettlementSummary(u.trip, balances, transfers)
	if cb := u.app.Clipboard(); cb != nil {
		cb.SetContent(summary)
	}
	u.copiedFeedback = true
	seq := u.copySeq.Add(1)
	u.rebuild()

	go func() {
		time.Sleep(2500 * time.Millisecond)
		if u.copySeq.Load() == seq {
			fyne.Do(func() {
				if u.copySeq.Load() == seq {
					u.copiedFeedback = false
					u.rebuild()
				}
			})
		}
	}()
	return summary
}

// FilteredExpenses returns expenses matching the active category and payer filters.
func (u *SplitTripUI) FilteredExpenses() []Expense {
	out := make([]Expense, 0, len(u.trip.Expenses))
	for _, e := range u.trip.Expenses {
		if u.categoryFilter != filterAllCategories && e.Category != u.categoryFilter {
			continue
		}
		if u.payerFilter != filterAllPayers && e.Payer != u.payerFilter {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (u *SplitTripUI) rebuild() {
	p := u.theme.Palette()
	balances := ComputeBalances(u.trip)
	transfers := ComputeSettlement(balances)

	bg := canvas.NewRectangle(p.WindowBg)

	header := u.buildHeader(p)
	leftCol := u.buildExpensesPanel(p)
	rightCol := u.buildRightColumn(p, balances, transfers)

	body := container.New(
		layout.NewCustomPaddedLayout(14, 14, 18, 18),
		container.New(&TwoColumnLayout{LeftRatio: 0.56, Gutter: 16}, leftCol, rightCol),
	)

	page := container.NewBorder(header, nil, nil, nil, body)

	u.root.Objects = []fyne.CanvasObject{bg, page}
	u.root.Refresh()
}

func (u *SplitTripUI) buildHeader(p Palette) fyne.CanvasObject {
	headerBg := canvas.NewRectangle(p.HeaderBg)

	// Brand mark
	logoMark := NewBadge("¥", p.Accent, lightPalette.Surface)
	logoMark.textSize = 15
	logoMark.padH = 9
	logoMark.padV = 4

	brand := newStyledText("splittrip", p.TextPrimary, 18, true, false)

	sepBar := canvas.NewRectangle(p.Border)
	sepBar.SetMinSize(fyne.NewSize(1, 22))

	tripTitle := newStyledText(u.trip.Name, p.TextPrimary, 14, true, false)
	tripMeta := newStyledText(
		fmt.Sprintf("%d travelers · %d expenses · %s total", len(u.trip.Participants), len(u.trip.Expenses), FormatJPY(u.trip.TotalSpend())),
		p.TextSecondary, 12, false, true,
	)

	tripInfo := container.New(layout.NewCustomPaddedVBoxLayout(1), tripTitle, tripMeta)

	left := container.New(layout.NewCustomPaddedHBoxLayout(10),
		container.NewCenter(logoMark),
		container.NewCenter(brand),
		container.NewCenter(sepBar),
		container.NewCenter(tripInfo),
	)

	u.addExpenseBtn = widget.NewButtonWithIcon("Add Expense", theme.ContentAddIcon(), func() {
		u.showExpenseDialog(nil)
	})
	u.addExpenseBtn.Importance = widget.HighImportance

	u.resetBtn = widget.NewButtonWithIcon("Reset Sample", theme.ViewRefreshIcon(), func() {
		u.ResetSample()
	})
	u.resetBtn.Importance = widget.MediumImportance

	themeLabel := "Dark"
	if u.theme.Dark {
		themeLabel = "Light"
	}
	u.themeBtn = widget.NewButtonWithIcon(themeLabel, theme.ColorChromaticIcon(), func() {
		u.ToggleTheme()
	})
	u.themeBtn.Importance = widget.MediumImportance

	right := container.New(layout.NewCustomPaddedHBoxLayout(8),
		u.themeBtn,
		u.resetBtn,
		u.addExpenseBtn,
	)

	row := container.New(
		layout.NewCustomPaddedLayout(12, 12, 18, 18),
		container.NewBorder(nil, nil, left, right),
	)

	return container.NewVBox(
		container.NewStack(headerBg, row),
		newHairline(p.Border),
	)
}

func (u *SplitTripUI) buildExpensesPanel(p Palette) fyne.CanvasObject {
	filtered := u.FilteredExpenses()
	var filteredSum int64
	for _, e := range filtered {
		filteredSum += e.Amount
	}

	title := newStyledText("Expenses", p.TextPrimary, 16, true, false)
	countText := fmt.Sprintf("%d shown · %s", len(filtered), FormatJPY(filteredSum))
	if len(filtered) == len(u.trip.Expenses) {
		countText = fmt.Sprintf("%d expenses · %s", len(filtered), FormatJPY(filteredSum))
	}
	subtitle := newStyledText(countText, p.TextSecondary, 12, false, true)

	// Filter controls
	catOptions := append([]string{filterAllCategories}, Categories...)
	u.categoryFilterSel = widget.NewSelect(catOptions, func(val string) {
		if val == "" || val == u.categoryFilter {
			return
		}
		u.categoryFilter = val
		u.rebuild()
	})
	u.categoryFilterSel.Selected = u.categoryFilter

	payerOptions := append([]string{filterAllPayers}, u.trip.Participants...)
	if !slices.Contains(payerOptions, u.payerFilter) {
		u.payerFilter = filterAllPayers
	}
	u.payerFilterSel = widget.NewSelect(payerOptions, func(val string) {
		if val == "" || val == u.payerFilter {
			return
		}
		u.payerFilter = val
		u.rebuild()
	})
	u.payerFilterSel.Selected = u.payerFilter

	filtersRow := container.New(layout.NewCustomPaddedHBoxLayout(8),
		newMinSizeWrap(fyne.NewSize(145, 0), u.categoryFilterSel),
		newMinSizeWrap(fyne.NewSize(130, 0), u.payerFilterSel),
	)

	panelHeader := container.New(layout.NewCustomPaddedVBoxLayout(10),
		container.NewBorder(nil, nil,
			container.New(layout.NewCustomPaddedVBoxLayout(2), title, subtitle),
			container.NewCenter(filtersRow),
		),
		newHairline(p.Divider),
	)

	// Scrollable list of expense rows
	listBox := container.New(layout.NewCustomPaddedVBoxLayout(8))
	if len(filtered) == 0 {
		emptyMsg := "No expenses recorded yet."
		if len(u.trip.Expenses) > 0 {
			emptyMsg = "No expenses match the current filter."
		}
		empty := container.NewCenter(
			container.New(layout.NewCustomPaddedLayout(36, 36, 12, 12),
				newStyledText(emptyMsg, p.TextMuted, 13, false, false),
			),
		)
		listBox.Add(empty)
	} else {
		for _, exp := range filtered {
			e := exp
			listBox.Add(u.buildExpenseRow(p, e))
		}
	}

	scroll := container.NewVScroll(container.New(layout.NewCustomPaddedLayout(4, 4, 0, 6), listBox))
	content := container.NewBorder(panelHeader, nil, nil, nil, scroll)
	return newCard(p, 14, content)
}

func (u *SplitTripUI) buildExpenseRow(p Palette, e Expense) fyne.CanvasObject {
	catBg, catFg := CategoryColors(e.Category, u.theme.Dark)
	catBadge := NewBadge(e.Category, catBg, catFg)

	desc := newStyledText(e.Description, p.TextPrimary, 13.5, true, false)
	metaParts := []string{
		"Paid by " + e.Payer,
		e.SplitSummaryLabel(len(u.trip.Participants)),
	}
	if e.Date != "" {
		metaParts = append(metaParts, e.Date)
	}
	meta := newStyledText(strings.Join(metaParts, " · "), p.TextSecondary, 11.5, false, false)

	info := container.New(layout.NewCustomPaddedVBoxLayout(3),
		desc,
		meta,
	)

	amt := newStyledText(FormatJPY(e.Amount), p.TextPrimary, 14.5, true, true)

	editBtn := widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), func() {
		expCopy := e
		u.showExpenseDialog(&expCopy)
	})
	editBtn.Importance = widget.LowImportance

	delBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
		u.DeleteExpense(e.ID)
	})
	delBtn.Importance = widget.LowImportance

	right := container.New(layout.NewCustomPaddedHBoxLayout(4),
		container.NewCenter(amt),
		container.New(layout.NewCustomPaddedLayout(0, 0, 6, 0), editBtn),
		delBtn,
	)

	left := container.NewBorder(nil, nil,
		newMinSizeWrap(fyne.NewSize(74, 0), container.NewCenter(catBadge)),
		nil,
		container.New(layout.NewCustomPaddedLayout(0, 0, 8, 8), info),
	)

	return newInsetRow(p, 10, 12, container.NewBorder(nil, nil, nil, right, left))
}

func (u *SplitTripUI) buildRightColumn(p Palette, balances []PersonBalance, transfers []Transfer) fyne.CanvasObject {
	balancesCard := u.buildBalancesCard(p, balances)
	settlementCard := u.buildSettlementCard(p, transfers)

	stack := container.New(layout.NewCustomPaddedVBoxLayout(12),
		balancesCard,
		settlementCard,
	)
	return container.NewVScroll(container.New(layout.NewCustomPaddedLayout(0, 2, 0, 2), stack))
}

func (u *SplitTripUI) buildBalancesCard(p Palette, balances []PersonBalance) fyne.CanvasObject {
	var maxAbs int64
	for _, b := range balances {
		a := int64(math.Abs(float64(b.Net)))
		if a > maxAbs {
			maxAbs = a
		}
	}

	title := newStyledText("Balances & Travelers", p.TextPrimary, 16, true, false)
	legend := container.New(layout.NewCustomPaddedHBoxLayout(10),
		newStyledText("← Owes", p.Negative, 11.5, true, false),
		newStyledText("Owed →", p.Positive, 11.5, true, false),
	)
	header := container.New(layout.NewCustomPaddedVBoxLayout(6),
		container.NewBorder(nil, nil, title, container.NewCenter(legend)),
		newHairline(p.Divider),
	)

	rows := container.New(layout.NewCustomPaddedVBoxLayout(8))
	for _, bal := range balances {
		b := bal
		rows.Add(u.buildBalanceRow(p, b, maxAbs))
	}

	// Add participant footer
	u.participantEntry = widget.NewEntry()
	u.participantEntry.SetPlaceHolder("Add traveler name...")
	if u.addMemberDraft != "" {
		u.participantEntry.SetText(u.addMemberDraft)
	}
	u.participantEntry.OnSubmitted = func(text string) {
		_ = u.AddParticipant(text)
	}

	u.addParticipantBtn = widget.NewButtonWithIcon("Add", theme.ContentAddIcon(), func() {
		_ = u.AddParticipant(u.participantEntry.Text)
	})
	u.addParticipantBtn.Importance = widget.MediumImportance

	addRow := container.NewBorder(nil, nil, nil, u.addParticipantBtn, u.participantEntry)
	footerItems := []fyne.CanvasObject{
		newHairline(p.Divider),
		addRow,
	}
	if u.addMemberErr != "" {
		errTxt := newStyledText(u.addMemberErr, p.Negative, 11.5, true, false)
		footerItems = append(footerItems, errTxt)
	}
	footer := container.New(layout.NewCustomPaddedVBoxLayout(6), footerItems...)

	content := container.New(layout.NewCustomPaddedVBoxLayout(10),
		header,
		rows,
		footer,
	)
	return newCard(p, 12, content)
}

func (u *SplitTripUI) buildBalanceRow(p Palette, b PersonBalance, maxAbs int64) fyne.CanvasObject {
	initial := "?"
	if runes := []rune(strings.TrimSpace(b.Name)); len(runes) > 0 {
		initial = strings.ToUpper(string(runes[0]))
	}

	var avBg, avFg, netCol color.NRGBA
	switch {
	case b.Net > 0:
		avBg, avFg, netCol = p.PositiveSoft, p.Positive, p.Positive
	case b.Net < 0:
		avBg, avFg, netCol = p.NegativeSoft, p.Negative, p.Negative
	default:
		avBg, avFg, netCol = p.SurfaceAlt, p.TextSecondary, p.TextMuted
	}

	avatar := NewAvatarBadge(initial, avBg, avFg)
	nameTxt := newStyledText(b.Name, p.TextPrimary, 13.5, true, false)
	detailTxt := newStyledText(
		fmt.Sprintf("Paid %s · Share %s", FormatJPY(b.Paid), FormatJPY(b.FairShare)),
		p.TextSecondary, 11.5, false, true,
	)

	netTxt := newStyledText(FormatSignedJPY(b.Net), netCol, 14, true, true)

	canRemove := u.trip.CanRemoveParticipant(b.Name)
	removeBtn := widget.NewButtonWithIcon("", theme.CancelIcon(), func() {
		_ = u.RemoveParticipant(b.Name)
	})
	removeBtn.Importance = widget.LowImportance
	if !canRemove {
		removeBtn.Disable()
	}

	left := container.New(layout.NewCustomPaddedHBoxLayout(8),
		container.NewCenter(avatar),
		container.New(layout.NewCustomPaddedVBoxLayout(1), nameTxt, detailTxt),
	)
	right := container.New(layout.NewCustomPaddedHBoxLayout(4),
		container.NewCenter(netTxt),
		removeBtn,
	)

	top := container.NewBorder(nil, nil, left, right)
	bar := NewBalanceBar(b.Net, maxAbs, u.theme)

	return container.New(layout.NewCustomPaddedVBoxLayout(4), top, bar)
}

func (u *SplitTripUI) buildSettlementCard(p Palette, transfers []Transfer) fyne.CanvasObject {
	title := newStyledText("Settlement Plan", p.TextPrimary, 16, true, false)

	var countBadge *Badge
	if len(transfers) == 0 {
		countBadge = NewBadge("All settled ✓", p.PositiveSoft, p.Positive)
	} else {
		label := fmt.Sprintf("%d transfers", len(transfers))
		if len(transfers) == 1 {
			label = "1 transfer"
		}
		countBadge = NewBadge(label, p.AccentSoft, p.Accent)
	}

	header := container.New(layout.NewCustomPaddedVBoxLayout(6),
		container.NewBorder(nil, nil, title, container.NewCenter(countBadge)),
		newHairline(p.Divider),
	)

	list := container.New(layout.NewCustomPaddedVBoxLayout(6))
	if len(transfers) == 0 {
		list.Add(newInsetRow(p, 10, 12,
			container.NewCenter(newStyledText("Everyone is even — no transfers needed.", p.Positive, 13, true, false)),
		))
	} else {
		for _, tr := range transfers {
			fromTxt := newStyledText(tr.From, p.TextPrimary, 13.5, true, false)
			arrowTxt := newStyledText("→", p.Accent, 14, true, false)
			toTxt := newStyledText(tr.To, p.TextPrimary, 13.5, true, false)
			amtTxt := newStyledText(FormatJPY(tr.Amount), p.TextPrimary, 14, true, true)

			left := container.New(layout.NewCustomPaddedHBoxLayout(8), fromTxt, arrowTxt, toTxt)
			row := newInsetRow(p, 7, 12, container.NewBorder(nil, nil, left, amtTxt))
			list.Add(row)
		}
	}

	btnLabel := "Copy Settlement Summary"
	btnIcon := theme.ContentCopyIcon()
	btnImp := widget.MediumImportance
	if u.copiedFeedback {
		btnLabel = "Copied to Clipboard ✓"
		btnIcon = theme.ConfirmIcon()
		btnImp = widget.SuccessImportance
	}
	u.copySummaryBtn = widget.NewButtonWithIcon(btnLabel, btnIcon, func() {
		u.CopySettlementSummary()
	})
	u.copySummaryBtn.Importance = btnImp

	content := container.New(layout.NewCustomPaddedVBoxLayout(10),
		header,
		list,
		u.copySummaryBtn,
	)
	return newCard(p, 12, content)
}
