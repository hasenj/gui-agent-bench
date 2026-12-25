package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

type AppState struct {
	Trip     Trip
	DataPath string
	DarkMode bool

	// Filters
	FilterCategory Category // "" means all categories
	FilterPayer    string   // "" means all payers

	// Add participant inline input
	NewParticipantName string
	ParticipantError   string

	// Expense Add / Edit modal
	ModalOpen         bool
	EditingID         string
	FormDesc          string
	FormAmount        string
	FormCategory      Category
	FormPayer         string
	FormSplitMode     SplitMode
	FormEqualSelected map[string]bool
	FormCustomAmounts map[string]*string
	FormError         string

	// Reset confirmation dialog
	ConfirmResetOpen bool

	// Clipboard copy feedback
	CopiedUntil    time.Time
	LastCopiedText string

	// Persistence warning
	PersistError string
}

func NewAppState(dataPath string, dark bool) *AppState {
	trip, err := LoadOrSeedTrip(dataPath)
	st := &AppState{
		Trip:              trip,
		DataPath:          dataPath,
		DarkMode:          dark,
		FormEqualSelected: make(map[string]bool),
		FormCustomAmounts: make(map[string]*string),
	}
	if err != nil {
		st.PersistError = err.Error()
	}
	st.applyTheme()
	return st
}

func (s *AppState) applyTheme() {
	SetLightColorScheme(WarmColorScheme())
	SetDarkColorScheme(WarmDarkColorScheme())
	SetDarkMode(s.DarkMode)
}

func (s *AppState) SetDarkModeState(dark bool) {
	s.DarkMode = dark
	s.applyTheme()
}

func (s *AppState) ToggleDarkMode() {
	s.SetDarkModeState(!s.DarkMode)
}

func (s *AppState) persist() {
	if s.DataPath == "" {
		return
	}
	if err := SaveTrip(s.DataPath, s.Trip); err != nil {
		s.PersistError = err.Error()
	} else {
		s.PersistError = ""
	}
}

func (s *AppState) ensureCustomBuf(name string) *string {
	if s.FormCustomAmounts == nil {
		s.FormCustomAmounts = make(map[string]*string)
	}
	if ptr, ok := s.FormCustomAmounts[name]; ok {
		return ptr
	}
	val := ""
	s.FormCustomAmounts[name] = &val
	return &val
}

func (s *AppState) OpenAddExpense() {
	s.ModalOpen = true
	s.EditingID = ""
	s.FormDesc = ""
	s.FormAmount = ""
	s.FormCategory = CategoryFood
	s.FormPayer = ""
	if len(s.Trip.Participants) > 0 {
		s.FormPayer = s.Trip.Participants[0]
	}
	s.FormSplitMode = SplitEqual
	s.FormEqualSelected = make(map[string]bool, len(s.Trip.Participants))
	s.FormCustomAmounts = make(map[string]*string, len(s.Trip.Participants))
	for _, p := range s.Trip.Participants {
		s.FormEqualSelected[p] = true
		zero := ""
		s.FormCustomAmounts[p] = &zero
	}
	s.FormError = ""
}

func (s *AppState) OpenEditExpense(id string) {
	var found *Expense
	for i := range s.Trip.Expenses {
		if s.Trip.Expenses[i].ID == id {
			found = &s.Trip.Expenses[i]
			break
		}
	}
	if found == nil {
		return
	}

	s.ModalOpen = true
	s.EditingID = found.ID
	s.FormDesc = found.Description
	s.FormAmount = strconv.FormatInt(found.Amount, 10)
	s.FormCategory = found.Category
	s.FormPayer = found.Payer
	s.FormSplitMode = found.SplitMode
	s.FormEqualSelected = make(map[string]bool, len(s.Trip.Participants))
	s.FormCustomAmounts = make(map[string]*string, len(s.Trip.Participants))

	shares := ExpenseShares(*found)
	selectedSet := make(map[string]bool, len(found.Participants))
	for _, p := range found.Participants {
		selectedSet[p] = true
	}
	for _, p := range s.Trip.Participants {
		if found.SplitMode == SplitEqual {
			s.FormEqualSelected[p] = selectedSet[p]
		} else {
			s.FormEqualSelected[p] = shares[p] > 0
		}
		v := ""
		if sh := shares[p]; sh > 0 {
			v = strconv.FormatInt(sh, 10)
		}
		s.FormCustomAmounts[p] = &v
	}
	s.FormError = ""
}

func (s *AppState) CloseModal() {
	s.ModalOpen = false
	s.FormError = ""
}

func parsePositiveJPY(raw string) (int64, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.TrimPrefix(cleaned, "¥")
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return 0, fmt.Errorf("Enter an amount in JPY.")
	}
	val, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("Amount must be a positive whole number.")
	}
	return val, nil
}

func parseNonNegativeJPY(raw string) (int64, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.TrimPrefix(cleaned, "¥")
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return 0, nil
	}
	val, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil || val < 0 {
		return 0, fmt.Errorf("Custom shares must be whole numbers ≥ 0.")
	}
	return val, nil
}

// FillCustomEvenly distributes the parsed FormAmount evenly across all participants.
func (s *AppState) FillCustomEvenly() {
	amt, err := parsePositiveJPY(s.FormAmount)
	if err != nil || len(s.Trip.Participants) == 0 {
		return
	}
	n := int64(len(s.Trip.Participants))
	base := amt / n
	rem := amt % n
	for i, p := range s.Trip.Participants {
		share := base
		if int64(i) < rem {
			share++
		}
		buf := s.ensureCustomBuf(p)
		*buf = strconv.FormatInt(share, 10)
	}
}

// CustomSplitStatus returns (totalAmount, assignedSum, remaining, validNumbers).
func (s *AppState) CustomSplitStatus() (int64, int64, int64, bool) {
	total, err := parsePositiveJPY(s.FormAmount)
	if err != nil {
		return 0, 0, 0, false
	}
	var assigned int64
	for _, p := range s.Trip.Participants {
		buf := s.ensureCustomBuf(p)
		v, perr := parseNonNegativeJPY(*buf)
		if perr != nil {
			return total, assigned, total - assigned, false
		}
		assigned += v
	}
	return total, assigned, total - assigned, true
}

func (s *AppState) SubmitExpenseForm() bool {
	desc := strings.TrimSpace(s.FormDesc)
	if desc == "" {
		s.FormError = "Please enter a description for this expense."
		return false
	}
	amt, err := parsePositiveJPY(s.FormAmount)
	if err != nil {
		s.FormError = err.Error()
		return false
	}
	if s.FormPayer == "" {
		s.FormError = "Please choose who paid."
		return false
	}
	cat := s.FormCategory
	if cat == "" {
		cat = CategoryOther
	}

	exp := Expense{
		ID:          s.EditingID,
		Description: desc,
		Amount:      amt,
		Category:    cat,
		Payer:       s.FormPayer,
		SplitMode:   s.FormSplitMode,
	}

	if s.FormSplitMode == SplitEqual {
		var selected []string
		for _, p := range s.Trip.Participants {
			if s.FormEqualSelected[p] {
				selected = append(selected, p)
			}
		}
		if len(selected) == 0 {
			s.FormError = "Select at least one participant to split with."
			return false
		}
		exp.Participants = selected
	} else {
		shares := make(map[string]int64)
		var sum int64
		for _, p := range s.Trip.Participants {
			buf := s.ensureCustomBuf(p)
			v, perr := parseNonNegativeJPY(*buf)
			if perr != nil {
				s.FormError = fmt.Sprintf("Invalid share for %s: use a whole number ≥ 0.", p)
				return false
			}
			if v > 0 {
				shares[p] = v
				sum += v
			}
		}
		if sum != amt {
			diff := amt - sum
			if diff > 0 {
				s.FormError = fmt.Sprintf("Custom shares are short by %s (total must equal %s).", FormatJPY(diff), FormatJPY(amt))
			} else {
				s.FormError = fmt.Sprintf("Custom shares exceed total by %s (total must equal %s).", FormatJPY(-diff), FormatJPY(amt))
			}
			return false
		}
		exp.CustomShares = shares
	}

	if s.EditingID == "" {
		if s.Trip.NextID <= 0 {
			s.Trip.NextID = len(s.Trip.Expenses) + 1
		}
		exp.ID = fmt.Sprintf("exp-%d", s.Trip.NextID)
		s.Trip.NextID++
		// Prepend newest expense so users immediately see it at the top.
		s.Trip.Expenses = append([]Expense{exp}, s.Trip.Expenses...)
	} else {
		for i := range s.Trip.Expenses {
			if s.Trip.Expenses[i].ID == s.EditingID {
				s.Trip.Expenses[i] = exp
				break
			}
		}
	}

	s.ModalOpen = false
	s.FormError = ""
	s.persist()
	return true
}

func (s *AppState) DeleteExpense(id string) {
	out := s.Trip.Expenses[:0]
	for _, e := range s.Trip.Expenses {
		if e.ID != id {
			out = append(out, e)
		}
	}
	s.Trip.Expenses = out
	s.persist()
}

func (s *AppState) AddParticipant() bool {
	name := strings.TrimSpace(s.NewParticipantName)
	if name == "" {
		s.ParticipantError = "Enter a participant name."
		return false
	}
	for _, existing := range s.Trip.Participants {
		if strings.EqualFold(existing, name) {
			s.ParticipantError = fmt.Sprintf("%q is already in this trip.", existing)
			return false
		}
	}
	s.Trip.Participants = append(s.Trip.Participants, name)
	s.NewParticipantName = ""
	s.ParticipantError = ""
	s.persist()
	return true
}

func (s *AppState) CanRemoveParticipant(name string, balances []PersonBalance) bool {
	if len(s.Trip.Participants) <= 1 {
		return false
	}
	for _, b := range balances {
		if b.Name == name {
			return b.ExpenseCount == 0
		}
	}
	return false
}

func (s *AppState) RemoveParticipant(name string) bool {
	balances := ComputeBalances(s.Trip)
	if !s.CanRemoveParticipant(name, balances) {
		s.ParticipantError = fmt.Sprintf("Cannot remove %s while they have expenses.", name)
		return false
	}
	out := s.Trip.Participants[:0]
	for _, p := range s.Trip.Participants {
		if p != name {
			out = append(out, p)
		}
	}
	s.Trip.Participants = out
	if s.FilterPayer == name {
		s.FilterPayer = ""
	}
	s.ParticipantError = ""
	s.persist()
	return true
}

func (s *AppState) ResetSample() {
	s.Trip = SeededKyotoTrip()
	s.FilterCategory = ""
	s.FilterPayer = ""
	s.NewParticipantName = ""
	s.ParticipantError = ""
	s.ModalOpen = false
	s.ConfirmResetOpen = false
	s.persist()
	if !GetHost().HeadlessRender {
		Toast(IcoRotateCcw, "Sample Reset", "Restored Kyoto Weekend sample trip.")
	}
}

func (s *AppState) CopySettlementSummary() string {
	balances := ComputeBalances(s.Trip)
	transfers := ComputeSettlement(balances)
	summary := FormatSettlementSummary(s.Trip, balances, transfers)
	s.LastCopiedText = summary
	s.CopiedUntil = time.Now().Add(2500 * time.Millisecond)
	RequestTextCopy(summary)
	if !GetHost().HeadlessRender {
		Toast(IcoCheck, "Copied to Clipboard", "Settlement summary is ready to paste.")
	}
	return summary
}

func (s *AppState) FilteredExpenses() []Expense {
	var out []Expense
	for _, e := range s.Trip.Expenses {
		if s.FilterCategory != "" && e.Category != s.FilterCategory {
			continue
		}
		if s.FilterPayer != "" && e.Payer != s.FilterPayer {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (s *AppState) FilteredTotal(list []Expense) int64 {
	var sum int64
	for _, e := range list {
		sum += e.Amount
	}
	return sum
}
