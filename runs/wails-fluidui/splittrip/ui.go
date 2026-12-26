package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const (
	filterAllCategories = "ALL"
	filterAllPayers     = "ALL"
	expenseDialogID     = "expense-dialog"
)

// ParticipantRow is the immutable row model for the Participants list.
type ParticipantRow struct {
	Name         string
	ExpenseCount int
	CanRemove    bool
}

// ExpenseRow is the immutable row model for the Expenses list.
type ExpenseRow struct {
	Expense      Expense
	SplitSummary string
	AmountText   string
}

// TransferRow is the immutable row model for the Settlement Plan list.
type TransferRow struct {
	Index      int
	From       string
	To         string
	AmountText string
}

// SplitMemberRow holds live per-member controls inside the Add/Edit Expense dialog.
type SplitMemberRow struct {
	Name        string
	IsCustom    bool
	Included    *fluidui.Property[bool]
	AmountText  *fluidui.Property[string]
	PreviewText *fluidui.Property[string]
}

// AppState owns the splittrip domain model and reactive FluidUI properties.
type AppState struct {
	store     *Store
	trip      Trip
	view      *window.View
	toasts    *fluidui.Toaster
	copyClip  func(string) bool
	light     fluidui.Theme
	dark      fluidui.Theme
	darkMode  bool
	editingID string

	// Header & KPI properties
	subtitleText     *fluidui.Property[string]
	themeButtonText  *fluidui.Property[string]
	totalSpendText   *fluidui.Property[string]
	averageSpendText *fluidui.Property[string]
	transferCountKPI *fluidui.Property[string]
	copyButtonText   *fluidui.Property[string]

	// Participant management
	newParticipantName  *fluidui.Property[string]
	participantErrText  *fluidui.Property[string]
	hasParticipantErr   *fluidui.Property[bool]
	participantRows     *fluidui.Property[[]ParticipantRow]
	participantCountTxt *fluidui.Property[string]

	// Expense filters & list
	filterCategory      *fluidui.Property[string]
	filterPayer         *fluidui.Property[string]
	payerFilterOptions  *fluidui.Property[[]fluidui.SelectOption]
	expenseRows         *fluidui.Property[[]ExpenseRow]
	expenseSummaryText  *fluidui.Property[string]
	hasActiveFilters    *fluidui.Property[bool]
	expensesEmpty       *fluidui.Property[bool]
	expensesHasRows     *fluidui.Property[bool]

	// Balances & settlement
	balanceRows      *fluidui.Property[[]PersonBalance]
	transferRows     *fluidui.Property[[]TransferRow]
	transferBadgeTxt *fluidui.Property[string]
	allSettled       *fluidui.Property[bool]
	hasTransfers     *fluidui.Property[bool]

	// Add/Edit Expense dialog state
	dialogOpen        *fluidui.Property[bool]
	dialogTitle       *fluidui.Property[string]
	dialogSaveLabel   *fluidui.Property[string]
	formDescription   *fluidui.Property[string]
	formAmount        *fluidui.Property[string]
	formCategory      *fluidui.Property[string]
	formPayer         *fluidui.Property[string]
	formPayerOptions  *fluidui.Property[[]fluidui.SelectOption]
	formSplitMode     *fluidui.Property[string]
	formError         *fluidui.Property[string]
	hasFormError      *fluidui.Property[bool]
	formRemainderText *fluidui.Property[string]
	formIsCustom      *fluidui.Property[bool]
	formSplitRows     *fluidui.Property[[]SplitMemberRow]
	splitMembers      []SplitMemberRow
}

// NewAppState loads persisted state (or seeds Kyoto Weekend) and initializes all reactive bindings.
func NewAppState(store *Store, copyClip func(string) bool) *AppState {
	trip, _ := store.Load()
	s := &AppState{
		store:    store,
		trip:     trip,
		copyClip: copyClip,
		light:    WarmLightTheme(),
		dark:     WarmDarkTheme(),

		subtitleText:        fluidui.NewProperty(""),
		themeButtonText:     fluidui.NewProperty("Dark Mode"),
		totalSpendText:      fluidui.NewProperty(""),
		averageSpendText:    fluidui.NewProperty(""),
		transferCountKPI:    fluidui.NewProperty(""),
		copyButtonText:      fluidui.NewProperty("Copy Summary"),
		newParticipantName:  fluidui.NewProperty(""),
		participantErrText:  fluidui.NewProperty(""),
		hasParticipantErr:   fluidui.NewProperty(false),
		participantRows:     fluidui.NewProperty([]ParticipantRow{}),
		participantCountTxt: fluidui.NewProperty(""),
		filterCategory:      fluidui.NewProperty(filterAllCategories),
		filterPayer:         fluidui.NewProperty(filterAllPayers),
		payerFilterOptions:  fluidui.NewProperty([]fluidui.SelectOption{}),
		expenseRows:         fluidui.NewProperty([]ExpenseRow{}),
		expenseSummaryText:  fluidui.NewProperty(""),
		hasActiveFilters:    fluidui.NewProperty(false),
		expensesEmpty:       fluidui.NewProperty(false),
		expensesHasRows:     fluidui.NewProperty(true),
		balanceRows:         fluidui.NewProperty([]PersonBalance{}),
		transferRows:        fluidui.NewProperty([]TransferRow{}),
		transferBadgeTxt:    fluidui.NewProperty(""),
		allSettled:          fluidui.NewProperty(false),
		hasTransfers:        fluidui.NewProperty(true),

		dialogOpen:        fluidui.NewProperty(false),
		dialogTitle:       fluidui.NewProperty("Add Expense"),
		dialogSaveLabel:   fluidui.NewProperty("Add Expense"),
		formDescription:   fluidui.NewProperty(""),
		formAmount:        fluidui.NewProperty(""),
		formCategory:      fluidui.NewProperty(string(CategoryFood)),
		formPayer:         fluidui.NewProperty(""),
		formPayerOptions:  fluidui.NewProperty([]fluidui.SelectOption{}),
		formSplitMode:     fluidui.NewProperty(string(SplitEqual)),
		formError:         fluidui.NewProperty(""),
		hasFormError:      fluidui.NewProperty(false),
		formRemainderText: fluidui.NewProperty(""),
		formIsCustom:      fluidui.NewProperty(false),
		formSplitRows:     fluidui.NewProperty([]SplitMemberRow{}),
	}

	s.filterCategory.Watch(func(string) { s.refreshExpenseList() })
	s.filterPayer.Watch(func(string) { s.refreshExpenseList() })
	s.participantErrText.Watch(func(msg string) { s.hasParticipantErr.Set(msg != "") })
	s.formError.Watch(func(msg string) { s.hasFormError.Set(msg != "") })
	s.formAmount.Watch(func(string) { s.recomputeSplitPreview() })
	s.formSplitMode.Watch(func(mode string) {
		isCustom := mode == string(SplitCustom)
		s.formIsCustom.Set(isCustom)
		s.rebuildSplitRows(isCustom)
		s.recomputeSplitPreview()
	})

	s.refreshAll()
	return s
}

// AttachView binds the FluidUI window View so live light/dark switching works seamlessly.
func (s *AppState) AttachView(v *window.View) {
	s.view = v
	v.Theme = s.currentTheme()
	// Manage light/dark explicitly via our header toggle rather than overwriting on OS ticks.
	v.OnSystemPreferences = func(fluidui.SystemPreferences) {}
}

func (s *AppState) currentTheme() fluidui.Theme {
	if s.darkMode {
		return s.dark
	}
	return s.light
}

// ToggleTheme switches between the warm light and warm dark themes.
func (s *AppState) ToggleTheme() {
	s.darkMode = !s.darkMode
	if s.darkMode {
		s.themeButtonText.Set("Light Mode")
	} else {
		s.themeButtonText.Set("Dark Mode")
	}
	if s.view != nil {
		s.view.ShowTheme(s.currentTheme())
	}
}

// SetDarkMode explicitly selects dark or light mode.
func (s *AppState) SetDarkMode(dark bool) {
	s.darkMode = dark
	if s.darkMode {
		s.themeButtonText.Set("Light Mode")
	} else {
		s.themeButtonText.Set("Dark Mode")
	}
	if s.view != nil {
		s.view.ShowTheme(s.currentTheme())
	}
}

func (s *AppState) persistAndRefresh() {
	if err := s.store.Save(s.trip); err != nil {
		s.toast("Could not save trip", err.Error(), fluidui.Destructive)
	}
	s.refreshAll()
}

func (s *AppState) toast(title, desc string, variant fluidui.Variant) {
	if s.toasts == nil {
		return
	}
	_, _ = s.toasts.Add(fluidui.ToastOptions{
		Title:       title,
		Description: desc,
		Variant:     variant,
		Duration:    2600 * time.Millisecond,
	})
}

func (s *AppState) refreshAll() {
	balances := ComputeBalances(s.trip)
	transfers := ComputeSettlement(balances)

	s.subtitleText.Set(fmt.Sprintf("%s  ·  %d people  ·  %d expenses  ·  %s",
		s.trip.Name, len(s.trip.Participants), len(s.trip.Expenses), s.trip.Currency))
	s.totalSpendText.Set(FormatJPY(s.trip.TotalSpend()))
	s.averageSpendText.Set(FormatJPY(AveragePerPerson(s.trip)))

	if len(transfers) == 1 {
		s.transferCountKPI.Set("1 transfer")
		s.transferBadgeTxt.Set("1 transfer")
	} else {
		txt := fmt.Sprintf("%d transfers", len(transfers))
		s.transferCountKPI.Set(txt)
		s.transferBadgeTxt.Set(txt)
	}

	// Participants rows
	pRows := make([]ParticipantRow, len(s.trip.Participants))
	payerFilterOpts := make([]fluidui.SelectOption, 0, len(s.trip.Participants)+1)
	payerFilterOpts = append(payerFilterOpts, fluidui.SelectOption{Value: filterAllPayers, Label: "All Payers"})
	formPayerOpts := make([]fluidui.SelectOption, 0, len(s.trip.Participants))

	for i, name := range s.trip.Participants {
		cnt := ParticipantExpenseCount(s.trip, name)
		pRows[i] = ParticipantRow{
			Name:         name,
			ExpenseCount: cnt,
			CanRemove:    cnt == 0,
		}
		payerFilterOpts = append(payerFilterOpts, fluidui.SelectOption{Value: name, Label: name})
		formPayerOpts = append(formPayerOpts, fluidui.SelectOption{Value: name, Label: name})
	}
	s.participantRows.Set(pRows)
	s.participantCountTxt.Set(fmt.Sprintf("%d members", len(s.trip.Participants)))
	s.payerFilterOptions.Set(payerFilterOpts)
	s.formPayerOptions.Set(formPayerOpts)

	// Reset payer filter if the selected person was removed
	if fp := s.filterPayer.Get(); fp != filterAllPayers && !slices.Contains(s.trip.Participants, fp) {
		s.filterPayer.Set(filterAllPayers)
	}

	// Balances
	s.balanceRows.Set(balances)

	// Settlement transfers
	tRows := make([]TransferRow, len(transfers))
	for i, tr := range transfers {
		tRows[i] = TransferRow{
			Index:      i + 1,
			From:       tr.From,
			To:         tr.To,
			AmountText: FormatJPY(tr.Amount),
		}
	}
	s.transferRows.Set(tRows)
	s.allSettled.Set(len(transfers) == 0)
	s.hasTransfers.Set(len(transfers) > 0)

	s.refreshExpenseList()
}

func (s *AppState) refreshExpenseList() {
	cat := s.filterCategory.Get()
	payer := s.filterPayer.Get()
	activeFilter := cat != filterAllCategories || payer != filterAllPayers
	s.hasActiveFilters.Set(activeFilter)

	var rows []ExpenseRow
	var filteredTotal int64
	for _, e := range s.trip.Expenses {
		if cat != filterAllCategories && string(e.Category) != cat {
			continue
		}
		if payer != filterAllPayers && e.Payer != payer {
			continue
		}
		filteredTotal += e.Amount
		rows = append(rows, ExpenseRow{
			Expense:      e,
			SplitSummary: SplitSummary(e, len(s.trip.Participants)),
			AmountText:   FormatJPY(e.Amount),
		})
	}

	s.expenseRows.Set(rows)
	s.expensesEmpty.Set(len(rows) == 0)
	s.expensesHasRows.Set(len(rows) > 0)

	if activeFilter {
		s.expenseSummaryText.Set(fmt.Sprintf("Showing %d of %d  ·  %s",
			len(rows), len(s.trip.Expenses), FormatJPY(filteredTotal)))
	} else {
		s.expenseSummaryText.Set(fmt.Sprintf("%d expenses  ·  %s",
			len(rows), FormatJPY(filteredTotal)))
	}
}

// AddParticipant validates and adds a new participant to the trip.
func (s *AppState) AddParticipant() {
	raw := strings.TrimSpace(s.newParticipantName.Get())
	if err := ValidateParticipantName(raw, s.trip.Participants); err != nil {
		s.participantErrText.Set(err.Error())
		return
	}
	s.participantErrText.Set("")
	s.trip.Participants = append(s.trip.Participants, raw)
	s.newParticipantName.Set("")
	s.persistAndRefresh()
	s.toast("Participant added", fmt.Sprintf("%s joined %s", raw, s.trip.Name), fluidui.Default)
}

// RemoveParticipant deletes a participant if they have no expenses.
func (s *AppState) RemoveParticipant(name string) {
	if !CanRemoveParticipant(s.trip, name) {
		s.participantErrText.Set(fmt.Sprintf("Cannot remove %s while referenced by expenses", name))
		return
	}
	s.participantErrText.Set("")
	s.trip.Participants = slices.DeleteFunc(s.trip.Participants, func(p string) bool {
		return p == name
	})
	s.persistAndRefresh()
	s.toast("Participant removed", fmt.Sprintf("%s left the trip", name), fluidui.Secondary)
}

// ResetSample restores the Kyoto Weekend seeded trip and saves it.
func (s *AppState) ResetSample() {
	s.trip = SampleTrip()
	s.filterCategory.Set(filterAllCategories)
	s.filterPayer.Set(filterAllPayers)
	s.participantErrText.Set("")
	s.persistAndRefresh()
	s.toast("Sample trip restored", "Reset to Kyoto Weekend (4 people, 6 expenses)", fluidui.Default)
}

// ClearFilters resets the category and payer expense filters.
func (s *AppState) ClearFilters() {
	s.filterCategory.Set(filterAllCategories)
	s.filterPayer.Set(filterAllPayers)
}

// CopySettlementSummary copies the plain-text settlement breakdown to the system clipboard.
func (s *AppState) CopySettlementSummary() {
	summary := FormatSettlementSummary(s.trip)
	ok := true
	if s.copyClip != nil {
		ok = s.copyClip(summary)
	}
	if ok {
		s.copyButtonText.Set("Copied!")
		s.toast("Settlement copied", "Plain-text summary copied to clipboard", fluidui.Default)
		go func() {
			time.Sleep(1800 * time.Millisecond)
			s.copyButtonText.Set("Copy Summary")
		}()
	} else {
		s.toast("Clipboard unavailable", "Could not write to system clipboard", fluidui.Destructive)
	}
}

// OpenAddExpenseModal prepares and opens the dialog for a new expense.
func (s *AppState) OpenAddExpenseModal() {
	if len(s.trip.Participants) == 0 {
		s.toast("Add a participant first", "At least one traveler is needed to record an expense", fluidui.Destructive)
		return
	}
	s.editingID = ""
	s.dialogTitle.Set("Add Expense")
	s.dialogSaveLabel.Set("Add Expense")
	s.formDescription.Set("")
	s.formAmount.Set("")
	s.formCategory.Set(string(CategoryFood))
	s.formPayer.Set(s.trip.Participants[0])
	s.formError.Set("")

	s.initSplitMembers(SplitEqual, s.trip.Participants, nil)
	s.formSplitMode.Set(string(SplitEqual))
	s.formIsCustom.Set(false)
	s.recomputeSplitPreview()
	s.dialogOpen.Set(true)
}

// OpenEditExpenseModal pre-populates and opens the dialog to edit an existing expense.
func (s *AppState) OpenEditExpenseModal(exp Expense) {
	s.editingID = exp.ID
	s.dialogTitle.Set("Edit Expense")
	s.dialogSaveLabel.Set("Save Changes")
	s.formDescription.Set(exp.Description)
	s.formAmount.Set(strconv.FormatInt(exp.Amount, 10))
	s.formCategory.Set(string(exp.Category))
	s.formPayer.Set(exp.Payer)
	s.formError.Set("")

	s.initSplitMembers(exp.SplitMode, exp.SplitAmong, exp.CustomShares)
	s.formSplitMode.Set(string(exp.SplitMode))
	s.formIsCustom.Set(exp.SplitMode == SplitCustom)
	s.recomputeSplitPreview()
	s.dialogOpen.Set(true)
}

func (s *AppState) initSplitMembers(mode SplitMode, equalMembers []string, custom map[string]int64) {
	isCustom := mode == SplitCustom
	rows := make([]SplitMemberRow, len(s.trip.Participants))
	for i, name := range s.trip.Participants {
		inc := true
		if len(equalMembers) > 0 {
			inc = slices.Contains(equalMembers, name)
		}
		amtStr := ""
		if custom != nil {
			if v, ok := custom[name]; ok && v > 0 {
				amtStr = strconv.FormatInt(v, 10)
			}
		}
		row := SplitMemberRow{
			Name:        name,
			IsCustom:    isCustom,
			Included:    fluidui.NewProperty(inc),
			AmountText:  fluidui.NewProperty(amtStr),
			PreviewText: fluidui.NewProperty("¥0"),
		}
		row.Included.Watch(func(bool) { s.recomputeSplitPreview() })
		row.AmountText.Watch(func(string) { s.recomputeSplitPreview() })
		rows[i] = row
	}
	s.splitMembers = rows
	s.formSplitRows.Set(slices.Clone(rows))
}

func (s *AppState) rebuildSplitRows(isCustom bool) {
	if len(s.splitMembers) == 0 {
		return
	}
	updated := make([]SplitMemberRow, len(s.splitMembers))
	for i, m := range s.splitMembers {
		m.IsCustom = isCustom
		updated[i] = m
	}
	s.splitMembers = updated
	s.formSplitRows.Set(updated)
}

// AutoFillEvenCustom fills the custom share inputs evenly from the current total amount.
func (s *AppState) AutoFillEvenCustom() {
	amt, err := ParseAmount(s.formAmount.Get())
	if err != nil {
		s.formError.Set("Enter a valid total amount before auto-filling")
		return
	}
	s.formError.Set("")
	names := make([]string, len(s.splitMembers))
	for i, m := range s.splitMembers {
		names[i] = m.Name
	}
	shares := EqualShares(amt, names)
	for _, m := range s.splitMembers {
		m.AmountText.Set(strconv.FormatInt(shares[m.Name], 10))
	}
	s.recomputeSplitPreview()
}

func (s *AppState) recomputeSplitPreview() {
	amt, amtErr := ParseAmount(s.formAmount.Get())
	mode := SplitMode(s.formSplitMode.Get())

	if mode == SplitCustom {
		var assigned int64
		hasInvalid := false
		for _, m := range s.splitMembers {
			v, err := ParseNonNegativeAmount(m.AmountText.Get())
			if err != nil {
				hasInvalid = true
			} else {
				assigned += v
			}
		}
		if hasInvalid {
			s.formRemainderText.Set("Enter whole non-negative yen values for each share")
			return
		}
		if amtErr != nil {
			s.formRemainderText.Set(fmt.Sprintf("Assigned %s  ·  enter a total amount above", FormatJPY(assigned)))
			return
		}
		rem := amt - assigned
		switch {
		case rem == 0:
			s.formRemainderText.Set(fmt.Sprintf("Exact match  ·  %s assigned of %s", FormatJPY(assigned), FormatJPY(amt)))
		case rem > 0:
			s.formRemainderText.Set(fmt.Sprintf("Assigned %s of %s  ·  %s remaining", FormatJPY(assigned), FormatJPY(amt), FormatJPY(rem)))
		default:
			s.formRemainderText.Set(fmt.Sprintf("Assigned %s of %s  ·  %s over total", FormatJPY(assigned), FormatJPY(amt), FormatJPY(-rem)))
		}
		return
	}

	// Equal split mode
	var selected []string
	for _, m := range s.splitMembers {
		if m.Included.Get() {
			selected = append(selected, m.Name)
		}
	}
	if len(selected) == 0 {
		for _, m := range s.splitMembers {
			m.PreviewText.Set("—")
		}
		s.formRemainderText.Set("Select at least one participant")
		return
	}
	if amtErr != nil {
		for _, m := range s.splitMembers {
			if m.Included.Get() {
				m.PreviewText.Set("¥0")
			} else {
				m.PreviewText.Set("—")
			}
		}
		s.formRemainderText.Set(fmt.Sprintf("Equal split across %d selected", len(selected)))
		return
	}

	shares := EqualShares(amt, selected)
	for _, m := range s.splitMembers {
		if v, ok := shares[m.Name]; ok {
			m.PreviewText.Set(FormatJPY(v))
		} else {
			m.PreviewText.Set("—")
		}
	}
	perPerson := amt / int64(len(selected))
	if amt%int64(len(selected)) == 0 {
		s.formRemainderText.Set(fmt.Sprintf("%d selected  ·  %s / person", len(selected), FormatJPY(perPerson)))
	} else {
		s.formRemainderText.Set(fmt.Sprintf("%d selected  ·  ~%s / person (exact yen balanced)", len(selected), FormatJPY(perPerson)))
	}
}

// SaveExpenseFromForm validates the modal fields and inserts or updates the expense.
func (s *AppState) SaveExpenseFromForm() error {
	desc := strings.TrimSpace(s.formDescription.Get())
	amt, err := ParseAmount(s.formAmount.Get())
	if err != nil {
		s.formError.Set(err.Error())
		return err
	}
	mode := SplitMode(s.formSplitMode.Get())
	exp := Expense{
		ID:          s.editingID,
		Description: desc,
		Amount:      amt,
		Category:    Category(s.formCategory.Get()),
		Payer:       s.formPayer.Get(),
		SplitMode:   mode,
	}

	if mode == SplitCustom {
		exp.CustomShares = make(map[string]int64, len(s.splitMembers))
		for _, m := range s.splitMembers {
			v, perr := ParseNonNegativeAmount(m.AmountText.Get())
			if perr != nil {
				msg := fmt.Sprintf("%s: %s", m.Name, perr.Error())
				s.formError.Set(msg)
				return fmt.Errorf("%s", msg)
			}
			if v > 0 {
				exp.CustomShares[m.Name] = v
			}
		}
	} else {
		for _, m := range s.splitMembers {
			if m.Included.Get() {
				exp.SplitAmong = append(exp.SplitAmong, m.Name)
			}
		}
	}

	if err := ValidateExpense(s.trip, exp); err != nil {
		s.formError.Set(err.Error())
		return err
	}

	s.formError.Set("")
	if s.editingID == "" {
		exp.ID = fmt.Sprintf("exp-%d", s.trip.NextID)
		s.trip.NextID++
		s.trip.Expenses = append([]Expense{exp}, s.trip.Expenses...)
		s.toast("Expense added", fmt.Sprintf("%s (%s)", exp.Description, FormatJPY(exp.Amount)), fluidui.Default)
	} else {
		for i := range s.trip.Expenses {
			if s.trip.Expenses[i].ID == s.editingID {
				s.trip.Expenses[i] = exp
				break
			}
		}
		s.toast("Expense updated", fmt.Sprintf("%s (%s)", exp.Description, FormatJPY(exp.Amount)), fluidui.Default)
	}

	s.dialogOpen.Set(false)
	s.persistAndRefresh()
	return nil
}

// DeleteExpense removes an expense by ID and recalculates balances and settlements.
func (s *AppState) DeleteExpense(id string) {
	var removed string
	s.trip.Expenses = slices.DeleteFunc(s.trip.Expenses, func(e Expense) bool {
		if e.ID == id {
			removed = e.Description
			return true
		}
		return false
	})
	s.persistAndRefresh()
	if removed != "" {
		s.toast("Expense deleted", removed, fluidui.Secondary)
	}
}

// sectionCard renders a crisp, elevated card with an explicit flex header and
// growable body so dynamic Lists fill the available space reliably.
func sectionCard(title, subtitle string, rightActions []fluidui.Element, body ...fluidui.Element) fluidui.Element {
	titleCol := fluidui.FlexColumn(
		fluidui.Text(title).FontSize(16).Weight(700).Truncate(),
		fluidui.Text(subtitle).FontSize(12).Muted().Truncate(),
	).Gap(2).Grow(1)

	headerChildren := []fluidui.Element{titleCol}
	if len(rightActions) > 0 {
		headerChildren = append(headerChildren,
			fluidui.FlexRow(rightActions...).Align(fluidui.AlignCenter).Gap(8).NoShrink(),
		)
	}

	cardHeader := fluidui.FlexRow(headerChildren...).
		Align(fluidui.AlignCenter).
		Justify(fluidui.SpaceBetween).
		Gap(12).
		Padding(14, 16, 10, 16).
		NoShrink().
		Fluid()

	bodyCol := fluidui.FlexColumn(body...).
		Gap(10).
		Padding(12, 16, 14, 16).
		Grow(1).
		Fluid()

	return fluidui.FlexColumn(
		cardHeader,
		fluidui.NewSeparator().Fluid(),
		bodyCol,
	).Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Radius(12).
		Fluid()
}

// BuildRoot constructs the complete FluidUI element tree for splittrip.
func BuildRoot(s *AppState) fluidui.Element {
	catFilterOptions := make([]fluidui.SelectOption, 0, len(AllCategories)+1)
	catFilterOptions = append(catFilterOptions, fluidui.SelectOption{Value: filterAllCategories, Label: "All Categories"})
	catFormOptions := make([]fluidui.SelectOption, 0, len(AllCategories))
	for _, c := range AllCategories {
		catFilterOptions = append(catFilterOptions, fluidui.SelectOption{Value: string(c), Label: string(c)})
		catFormOptions = append(catFormOptions, fluidui.SelectOption{Value: string(c), Label: string(c)})
	}

	// Header bar
	header := fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Text("splittrip").FontSize(24).Weight(700).NoShrink(),
				fluidui.NewBadge("Offline JSON", fluidui.Secondary).Tone(fluidui.ToneWarning).NoShrink(),
			).Align(fluidui.AlignCenter).Gap(10),
			fluidui.Text(s.subtitleText.Get()).BindText(s.subtitleText).FontSize(13).Muted().Truncate(),
		).Gap(4).Grow(1),
		fluidui.FlexRow(
			fluidui.Button("+ Add Expense").ID("btn-add-expense").Variant(fluidui.Default).OnClick(func() {
				s.OpenAddExpenseModal()
			}).NoShrink(),
			fluidui.Button("Reset Sample").ID("btn-reset-sample").Variant(fluidui.Outline).OnClick(func() {
				s.ResetSample()
			}).NoShrink(),
			fluidui.Button(s.themeButtonText.Get()).ID("btn-toggle-theme").Variant(fluidui.Secondary).BindText(s.themeButtonText).OnClick(func() {
				s.ToggleTheme()
			}).NoShrink(),
		).Align(fluidui.AlignCenter).Gap(8).NoShrink(),
	).Align(fluidui.AlignCenter).Justify(fluidui.SpaceBetween).Gap(16).NoShrink().Fluid()

	// KPI Strip
	kpiCard := func(label string, valRef fluidui.Ref[string], accent bool) fluidui.Element {
		valEl := fluidui.Text(valRef.Get()).
			BindText(valRef).
			FontSize(22).
			Weight(700).
			WithFontFamily(fluidui.MonospaceFont).
			NoShrink()
		if accent {
			valEl = valEl.Tone(fluidui.ToneSuccess)
		}
		return fluidui.FlexColumn(
			fluidui.Text(label).FontSize(12).Weight(500).Muted().NoShrink(),
			valEl,
		).Gap(4).Padding(10, 16).
			Background(fluidui.Solid(fluidui.ColorCard)).
			Border(1, fluidui.Solid(fluidui.ColorBorder)).
			Radius(10).
			NoShrink().
			Grow(1)
	}

	kpiStrip := fluidui.FlexRow(
		kpiCard("Total Trip Spend", s.totalSpendText, false),
		kpiCard("Average Per Person", s.averageSpendText, false),
		kpiCard("Minimum Transfers", s.transferCountKPI, true),
	).Gap(12).NoShrink().Fluid()

	// Participants Card (Left Top)
	participantsCard := sectionCard(
		"Participants",
		"Add travelers or remove anyone with no recorded expenses.",
		[]fluidui.Element{
			fluidui.NewBadge(s.participantCountTxt.Get(), fluidui.Secondary).BindText(s.participantCountTxt).NoShrink(),
		},
		fluidui.FlexRow(
			fluidui.Input().
				ID("input-new-participant").
				Placeholder("Add traveler name (e.g. Hana)...").
				BindValue(s.newParticipantName).
				OnCommit(func(string) { s.AddParticipant() }).
				Grow(1),
			fluidui.Button("Add").
				ID("btn-add-participant").
				Variant(fluidui.Secondary).
				OnClick(func() { s.AddParticipant() }).
				NoShrink(),
		).Gap(8).Align(fluidui.AlignCenter).NoShrink().Fluid(),
		fluidui.Text(s.participantErrText.Get()).
			BindText(s.participantErrText).
			BindVisible(s.hasParticipantErr).
			FontSize(12).
			Tone(fluidui.ToneDestructive).
			NoShrink(),
		fluidui.List(s.participantRows, func(p ParticipantRow) fluidui.Element {
			meta := "No expenses"
			if p.ExpenseCount == 1 {
				meta = "1 expense"
			} else if p.ExpenseCount > 1 {
				meta = fmt.Sprintf("%d expenses", p.ExpenseCount)
			}
			removeBtn := fluidui.Button("Remove").
				Variant(fluidui.Ghost).
				Small().
				Disabled(!p.CanRemove).
				OnClick(func() { s.RemoveParticipant(p.Name) }).
				NoShrink()
			return fluidui.FlexColumn(
				fluidui.FlexRow(
					fluidui.Text(p.Name).FontSize(13).Weight(600).Truncate().Grow(1),
					fluidui.NewBadge(meta, fluidui.Outline).Tone(fluidui.ToneMuted).NoShrink(),
					removeBtn,
				).Align(fluidui.AlignCenter).Gap(8).Padding(2, 10).
					Background(fluidui.Solid(fluidui.ColorMuted)).
					Radius(7).
					Fluid(),
			).Padding(2, 0).Fluid()
		}).Key(func(p ParticipantRow) string { return p.Name }).
			Height(fluidui.Px(164)).
			Fluid(),
	).NoShrink()

	// Expenses Card (Left Bottom)
	expensesCard := sectionCard(
		"Expenses",
		"Filter by category or payer, edit details, or remove items.",
		[]fluidui.Element{
			fluidui.Text(s.expenseSummaryText.Get()).
				BindText(s.expenseSummaryText).
				FontSize(12).
				Weight(500).
				Muted().
				WithFontFamily(fluidui.MonospaceFont).
				NoShrink(),
		},
		fluidui.FlexRow(
			fluidui.Select().
				ID("filter-category").
				Options(catFilterOptions).
				BindValue(s.filterCategory).
				Width(fluidui.Px(170)),
			fluidui.Select().
				ID("filter-payer").
				BindOptions(s.payerFilterOptions).
				BindValue(s.filterPayer).
				Width(fluidui.Px(155)),
			fluidui.Button("Clear").
				ID("btn-clear-filters").
				Variant(fluidui.Ghost).
				Small().
				BindVisible(s.hasActiveFilters).
				OnClick(func() { s.ClearFilters() }),
		).Align(fluidui.AlignCenter).Gap(8).NoShrink().Fluid(),
		fluidui.List(s.expenseRows, func(row ExpenseRow) fluidui.Element {
			exp := row.Expense
			return fluidui.FlexColumn(
				fluidui.FlexRow(
					fluidui.FlexColumn(
						fluidui.FlexRow(
							fluidui.NewBadge(string(exp.Category), fluidui.Secondary).Tone(CategoryTone(exp.Category)).NoShrink(),
							fluidui.Text(exp.Description).FontSize(14).Weight(600).Truncate().Grow(1),
						).Align(fluidui.AlignCenter).Gap(8).Fluid(),
						fluidui.Text(fmt.Sprintf("Paid by %s  ·  %s", exp.Payer, row.SplitSummary)).
							FontSize(12).Muted().Truncate(),
					).Gap(4).Grow(1),
					fluidui.FlexRow(
						fluidui.Text(row.AmountText).
							FontSize(14).Weight(700).
							WithFontFamily(fluidui.MonospaceFont).
							TextAlign(fluidui.TextAlignEnd).
							Width(fluidui.Px(84)).
							NoShrink(),
						fluidui.Button("Edit").
							Variant(fluidui.Outline).
							Small().
							OnClick(func() { s.OpenEditExpenseModal(exp) }).
							NoShrink(),
						fluidui.Button("Delete").
							Variant(fluidui.Ghost).
							Small().
							Tone(fluidui.ToneDestructive).
							OnClick(func() { s.DeleteExpense(exp.ID) }).
							NoShrink(),
					).Align(fluidui.AlignCenter).Gap(6).NoShrink(),
				).Align(fluidui.AlignCenter).Justify(fluidui.SpaceBetween).Gap(8).
					Padding(6, 10).
					Background(fluidui.Solid(fluidui.ColorBackground)).
					Border(1, fluidui.Solid(fluidui.ColorBorder)).
					Radius(8).
					Fluid(),
			).Padding(2, 0).Fluid()
		}).Key(func(r ExpenseRow) string { return r.Expense.ID }).
			BindVisible(s.expensesHasRows).
			Grow(1).
			Fluid(),
		fluidui.Empty("No matching expenses").
			Description("Try clearing your filters or add a new expense.").
			BindVisible(s.expensesEmpty).
			Grow(1).
			Fluid(),
	).Grow(1)

	// Balances Card (Right Top)
	balancesCard := sectionCard(
		"Balances",
		"Green extends right when owed; red extends left when owing.",
		nil,
		fluidui.List(s.balanceRows, func(pb PersonBalance) fluidui.Element {
			netText := FormatSignedJPY(pb.Net)
			subText := fmt.Sprintf("Paid %s  ·  Fair share %s", FormatJPY(pb.Paid), FormatJPY(pb.Share))
			return fluidui.FlexColumn(
				fluidui.FlexColumn(
					fluidui.FlexRow(
						fluidui.Text(pb.Name).FontSize(14).Weight(600).Truncate().Grow(1),
						fluidui.Text(netText).
							FontSize(14).Weight(700).
							Tone(BalanceTone(pb.Net)).
							WithFontFamily(fluidui.MonospaceFont).
							TextAlign(fluidui.TextAlignEnd).
							NoShrink(),
					).Align(fluidui.AlignCenter).Justify(fluidui.SpaceBetween).Fluid(),
					fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
						PaintBalanceBar(r, bounds, pb.Net, pb.MaxAbsNet)
					}).Height(fluidui.Px(12)).Fluid(),
					fluidui.Text(subText).
						FontSize(11).Muted().
						WithFontFamily(fluidui.MonospaceFont).
						Truncate(),
				).Gap(3).Padding(6, 10).
					Background(fluidui.Solid(fluidui.ColorBackground)).
					Border(1, fluidui.Solid(fluidui.ColorBorder)).
					Radius(8).
					Fluid(),
			).Padding(2, 0).Fluid()
		}).Key(func(pb PersonBalance) string { return pb.Name }).
			Grow(1).
			Fluid(),
	).Grow(1.65)

	// Settlement Plan Card (Right Bottom)
	settlementCard := sectionCard(
		"Settlement Plan",
		"Minimum bank transfers required to settle all debts.",
		[]fluidui.Element{
			fluidui.NewBadge(s.transferBadgeTxt.Get(), fluidui.Secondary).
				BindText(s.transferBadgeTxt).
				Tone(fluidui.ToneSuccess).
				NoShrink(),
			fluidui.Button(s.copyButtonText.Get()).
				ID("btn-copy-summary").
				Variant(fluidui.Outline).
				Small().
				BindText(s.copyButtonText).
				OnClick(func() { s.CopySettlementSummary() }).
				NoShrink(),
		},
		fluidui.List(s.transferRows, func(tr TransferRow) fluidui.Element {
			return fluidui.FlexColumn(
				fluidui.FlexRow(
					fluidui.NewBadge(fmt.Sprintf("#%d", tr.Index), fluidui.Secondary).NoShrink(),
					fluidui.FlexRow(
						fluidui.Text(tr.From).FontSize(14).Weight(600).NoShrink(),
						fluidui.Text("→").FontSize(14).Muted().NoShrink(),
						fluidui.Text(tr.To).FontSize(14).Weight(600).NoShrink(),
					).Align(fluidui.AlignCenter).Gap(6).Grow(1),
					fluidui.Text(tr.AmountText).
						FontSize(14).Weight(700).
						Tone(fluidui.ToneSuccess).
						WithFontFamily(fluidui.MonospaceFont).
						NoShrink(),
				).Align(fluidui.AlignCenter).Gap(10).Padding(7, 10).
					Background(fluidui.Solid(fluidui.ColorBackground)).
					Border(1, fluidui.Solid(fluidui.ColorBorder)).
					Radius(8).
					Fluid(),
			).Padding(2, 0).Fluid()
		}).Key(func(tr TransferRow) string { return fmt.Sprintf("%d-%s-%s", tr.Index, tr.From, tr.To) }).
			BindVisible(s.hasTransfers).
			Grow(1).
			Fluid(),
		fluidui.Empty("Everyone is settled up!").
			Description("All trip balances are zero — no transfers needed.").
			BindVisible(s.allSettled).
			Grow(1).
			Fluid(),
	).Grow(0.9)

	// Add / Edit Expense Modal Dialog
	expenseDialog := fluidui.Dialog(
		fluidui.FlexColumn(
			fluidui.Field(
				fluidui.Input().
					ID("form-description").
					Placeholder("e.g. Ramen dinner in Gion").
					BindValue(s.formDescription).
					Fluid(),
			).Label("Description").Required().Fluid(),
			fluidui.FlexRow(
				fluidui.Field(
					fluidui.Input().
						ID("form-amount").
						Placeholder("e.g. 6400").
						BindValue(s.formAmount).
						WithFontFamily(fluidui.MonospaceFont).
						Fluid(),
				).Label("Amount (JPY ¥)").Required().Grow(1),
				fluidui.Field(
					fluidui.Select().
						ID("form-category").
						Options(catFormOptions).
						BindValue(s.formCategory).
						Fluid(),
				).Label("Category").Grow(1),
				fluidui.Field(
					fluidui.Select().
						ID("form-payer").
						BindOptions(s.formPayerOptions).
						BindValue(s.formPayer).
						Fluid(),
				).Label("Paid By").Grow(1),
			).Gap(10).Fluid(),
			fluidui.FlexRow(
				fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
					Variant: fluidui.Outline,
					Options: []fluidui.Choice{
						{Value: string(SplitEqual), Text: "Equal Split"},
						{Value: string(SplitCustom), Text: "Custom Amounts"},
					},
				}).ID("form-split-mode").BindValue(s.formSplitMode),
				fluidui.Button("Auto-fill Even").
					ID("btn-autofill-even").
					Variant(fluidui.Ghost).
					Small().
					BindVisible(s.formIsCustom).
					OnClick(func() { s.AutoFillEvenCustom() }),
			).Align(fluidui.AlignCenter).Justify(fluidui.SpaceBetween).Gap(8).Fluid(),
			fluidui.List(s.formSplitRows, func(m SplitMemberRow) fluidui.Element {
				if m.IsCustom {
					return fluidui.FlexRow(
						fluidui.Text(m.Name).FontSize(13).Weight(500).Grow(1),
						fluidui.Input().
							Placeholder("0").
							BindValue(m.AmountText).
							WithFontFamily(fluidui.MonospaceFont).
							Width(fluidui.Px(130)),
					).Align(fluidui.AlignCenter).Gap(8).Padding(4, 6).Fluid()
				}
				return fluidui.FlexRow(
					fluidui.Checkbox().BindChecked(m.Included),
					fluidui.Text(m.Name).FontSize(13).Weight(500).Grow(1),
					fluidui.Text(m.PreviewText.Get()).
						BindText(m.PreviewText).
						FontSize(13).Muted().
						WithFontFamily(fluidui.MonospaceFont),
				).Align(fluidui.AlignCenter).Gap(10).Padding(4, 6).Fluid()
			}).Key(func(m SplitMemberRow) string {
				if m.IsCustom {
					return "c-" + m.Name
				}
				return "e-" + m.Name
			}).Height(fluidui.Px(156)).Fluid(),
			fluidui.FlexRow(
				fluidui.Text(s.formRemainderText.Get()).
					BindText(s.formRemainderText).
					FontSize(12).Weight(500).
					WithFontFamily(fluidui.MonospaceFont),
			).Padding(8, 10).
				Background(fluidui.Solid(fluidui.ColorMuted)).
				Radius(6).
				Fluid(),
			fluidui.Text(s.formError.Get()).
				BindText(s.formError).
				BindVisible(s.hasFormError).
				FontSize(12).
				Tone(fluidui.ToneDestructive),
		).Gap(10).Fluid(),
		fluidui.FlexRow(
			fluidui.Button("Cancel").
				ID("btn-dialog-cancel").
				Variant(fluidui.Outline).
				CloseTarget(expenseDialogID),
			fluidui.Button(s.dialogSaveLabel.Get()).
				ID("btn-dialog-save").
				Variant(fluidui.Default).
				BindText(s.dialogSaveLabel).
				OnClick(func() { _ = s.SaveExpenseFromForm() }),
		).Justify(fluidui.JustifyEnd).Gap(8).Fluid(),
	).ID(expenseDialogID).
		Title(s.dialogTitle.Get()).
		BindTitle(s.dialogTitle).
		Description("Record a shared cost and choose how to split it across travelers.").
		BindOpen(s.dialogOpen)

	// Main two-column workspace
	workspace := fluidui.FlexRow(
		fluidui.FlexColumn(
			participantsCard,
			expensesCard,
		).Gap(12).Grow(1.38),
		fluidui.FlexColumn(
			balancesCard,
			settlementCard,
		).Gap(12).Grow(1.0),
	).Gap(16).Grow(1).Fluid()

	return fluidui.FlexColumn(
		header,
		kpiStrip,
		workspace,
		expenseDialog,
		fluidui.NewToaster(fluidui.ToasterOptions{
			Position: fluidui.ToastBottomRight,
		}).Into(&s.toasts),
	).Padding(18, 22).
		Gap(14).
		Background(fluidui.Solid(fluidui.ColorBackground)).
		Fill()
}
