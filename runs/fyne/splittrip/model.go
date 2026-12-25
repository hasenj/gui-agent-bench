package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const (
	SplitEqual  = "equal"
	SplitCustom = "custom"
)

var Categories = []string{"Food", "Transit", "Lodging", "Tickets", "Other"}

// Expense represents a single shared trip expense in whole currency units (JPY).
type Expense struct {
	ID           int              `json:"id"`
	Description  string           `json:"description"`
	Amount       int64            `json:"amount"`
	Category     string           `json:"category"`
	Payer        string           `json:"payer"`
	SplitMode    string           `json:"split_mode"`
	Participants []string         `json:"participants,omitempty"`
	CustomShares map[string]int64 `json:"custom_shares,omitempty"`
	Date         string           `json:"date,omitempty"`
}

// Trip holds the entire offline state for a group trip.
type Trip struct {
	Name          string    `json:"name"`
	Currency      string    `json:"currency"`
	Participants  []string  `json:"participants"`
	Expenses      []Expense `json:"expenses"`
	NextExpenseID int       `json:"next_expense_id"`
}

// SeedTrip creates the default "Kyoto Weekend" sample trip with 4 people and 6 expenses in JPY.
func SeedTrip() *Trip {
	all := []string{"Ken", "Yuki", "Maya", "Alex"}
	return &Trip{
		Name:         "Kyoto Weekend",
		Currency:     "JPY",
		Participants: slices.Clone(all),
		Expenses: []Expense{
			{
				ID:           1,
				Description:  "Machiya Ryokan (2 nights)",
				Amount:       48000,
				Category:     "Lodging",
				Payer:        "Ken",
				SplitMode:    SplitEqual,
				Participants: slices.Clone(all),
				Date:         "Sat",
			},
			{
				ID:           2,
				Description:  "Shinkansen & ICOCA Top-up",
				Amount:       18400,
				Category:     "Transit",
				Payer:        "Yuki",
				SplitMode:    SplitEqual,
				Participants: slices.Clone(all),
				Date:         "Sat",
			},
			{
				ID:           3,
				Description:  "Nishiki Market & Izakaya Dinner",
				Amount:       15600,
				Category:     "Food",
				Payer:        "Maya",
				SplitMode:    SplitEqual,
				Participants: slices.Clone(all),
				Date:         "Sat",
			},
			{
				ID:           4,
				Description:  "Kiyomizu-dera & Fushimi Inari Tickets",
				Amount:       4800,
				Category:     "Tickets",
				Payer:        "Alex",
				SplitMode:    SplitEqual,
				Participants: slices.Clone(all),
				Date:         "Sun",
			},
			{
				ID:          5,
				Description: "Arashiyama Matcha & Tofu Lunch",
				Amount:      9200,
				Category:    "Food",
				Payer:       "Yuki",
				SplitMode:   SplitCustom,
				CustomShares: map[string]int64{
					"Ken":  2400,
					"Yuki": 2600,
					"Maya": 2200,
					"Alex": 2000,
				},
				Date: "Sun",
			},
			{
				ID:           6,
				Description:  "Kyoto Station Taxi & Lockers",
				Amount:       3600,
				Category:     "Transit",
				Payer:        "Ken",
				SplitMode:    SplitEqual,
				Participants: []string{"Ken", "Yuki", "Alex"},
				Date:         "Sun",
			},
		},
		NextExpenseID: 7,
	}
}

// TotalSpend returns the sum of all expense amounts in the trip.
func (t *Trip) TotalSpend() int64 {
	var total int64
	for _, e := range t.Expenses {
		total += e.Amount
	}
	return total
}

// AddParticipant validates and adds a new participant to the trip.
func (t *Trip) AddParticipant(raw string) error {
	name := strings.TrimSpace(raw)
	if name == "" {
		return errors.New("enter a participant name")
	}
	if len([]rune(name)) > 32 {
		return errors.New("name must be 32 characters or fewer")
	}
	for _, existing := range t.Participants {
		if strings.EqualFold(existing, name) {
			return fmt.Errorf("%q is already in this trip", existing)
		}
	}
	t.Participants = append(t.Participants, name)
	return nil
}

// ParticipantExpenseCount returns how many expenses reference the given participant
// as payer or as a participant with a non-zero share.
func (t *Trip) ParticipantExpenseCount(name string) int {
	count := 0
	for _, e := range t.Expenses {
		if e.Payer == name {
			count++
			continue
		}
		if e.SplitMode == SplitCustom {
			if amt, ok := e.CustomShares[name]; ok && amt > 0 {
				count++
			}
			continue
		}
		if slices.Contains(e.Participants, name) {
			count++
		}
	}
	return count
}

// CanRemoveParticipant reports whether a participant has no expenses and can be removed.
func (t *Trip) CanRemoveParticipant(name string) bool {
	return t.ParticipantExpenseCount(name) == 0
}

// RemoveParticipant removes a participant only if they have no associated expenses.
func (t *Trip) RemoveParticipant(name string) error {
	idx := slices.Index(t.Participants, name)
	if idx < 0 {
		return fmt.Errorf("participant %q not found", name)
	}
	if !t.CanRemoveParticipant(name) {
		return fmt.Errorf("%s has linked expenses and cannot be removed", name)
	}
	t.Participants = slices.Delete(t.Participants, idx, idx+1)
	return nil
}

// ValidateExpense validates an expense against the trip's current participants.
func (t *Trip) ValidateExpense(e Expense) error {
	if strings.TrimSpace(e.Description) == "" {
		return errors.New("description is required")
	}
	if e.Amount <= 0 {
		return errors.New("amount must be greater than ¥0")
	}
	if !slices.Contains(Categories, e.Category) {
		return fmt.Errorf("invalid category %q", e.Category)
	}
	if !slices.Contains(t.Participants, e.Payer) {
		return fmt.Errorf("payer %q is not a trip participant", e.Payer)
	}
	switch e.SplitMode {
	case SplitEqual:
		if len(e.Participants) == 0 {
			return errors.New("select at least one participant to split with")
		}
		seen := make(map[string]bool, len(e.Participants))
		for _, p := range e.Participants {
			if !slices.Contains(t.Participants, p) {
				return fmt.Errorf("unknown participant %q in split", p)
			}
			if seen[p] {
				return fmt.Errorf("duplicate participant %q in split", p)
			}
			seen[p] = true
		}
	case SplitCustom:
		var sum int64
		for p, share := range e.CustomShares {
			if share < 0 {
				return fmt.Errorf("share for %s cannot be negative", p)
			}
			if share > 0 && !slices.Contains(t.Participants, p) {
				return fmt.Errorf("unknown participant %q in custom shares", p)
			}
			sum += share
		}
		if sum != e.Amount {
			diff := e.Amount - sum
			if diff > 0 {
				return fmt.Errorf("custom shares are short by %s", FormatJPY(diff))
			}
			return fmt.Errorf("custom shares exceed total by %s", FormatJPY(-diff))
		}
	default:
		return fmt.Errorf("invalid split mode %q", e.SplitMode)
	}
	return nil
}

// AddExpense validates and appends a new expense, assigning it a fresh ID.
func (t *Trip) AddExpense(e Expense) (Expense, error) {
	e = t.normalizeExpense(e)
	if err := t.ValidateExpense(e); err != nil {
		return Expense{}, err
	}
	if t.NextExpenseID <= 0 {
		t.NextExpenseID = 1
		for _, existing := range t.Expenses {
			if existing.ID >= t.NextExpenseID {
				t.NextExpenseID = existing.ID + 1
			}
		}
	}
	e.ID = t.NextExpenseID
	t.NextExpenseID++
	t.Expenses = append(t.Expenses, e)
	return e, nil
}

// UpdateExpense validates and replaces an existing expense by ID.
func (t *Trip) UpdateExpense(e Expense) error {
	e = t.normalizeExpense(e)
	if err := t.ValidateExpense(e); err != nil {
		return err
	}
	for i := range t.Expenses {
		if t.Expenses[i].ID == e.ID {
			if e.Date == "" {
				e.Date = t.Expenses[i].Date
			}
			t.Expenses[i] = e
			return nil
		}
	}
	return fmt.Errorf("expense #%d not found", e.ID)
}

// DeleteExpense removes an expense by ID.
func (t *Trip) DeleteExpense(id int) bool {
	for i := range t.Expenses {
		if t.Expenses[i].ID == id {
			t.Expenses = slices.Delete(t.Expenses, i, i+1)
			return true
		}
	}
	return false
}

func (t *Trip) normalizeExpense(e Expense) Expense {
	e.Description = strings.TrimSpace(e.Description)
	if e.Date == "" {
		e.Date = "Trip"
	}
	if e.SplitMode == SplitEqual {
		ordered := make([]string, 0, len(e.Participants))
		for _, p := range t.Participants {
			if slices.Contains(e.Participants, p) {
				ordered = append(ordered, p)
			}
		}
		e.Participants = ordered
		e.CustomShares = nil
	} else if e.SplitMode == SplitCustom {
		cleaned := make(map[string]int64, len(e.CustomShares))
		for p, v := range e.CustomShares {
			if v != 0 {
				cleaned[p] = v
			}
		}
		e.CustomShares = cleaned
		e.Participants = nil
	}
	return e
}

// ExpenseShares returns the exact integer share each participant owes for an expense.
// For equal splits, any remainder yen is distributed deterministically 1 yen each
// across the first members in trip participant order so sum(shares) == e.Amount.
func ExpenseShares(e Expense, participantOrder []string) map[string]int64 {
	shares := make(map[string]int64)
	if e.SplitMode == SplitCustom {
		for p, v := range e.CustomShares {
			if v > 0 {
				shares[p] = v
			}
		}
		return shares
	}

	members := make([]string, 0, len(e.Participants))
	for _, p := range participantOrder {
		if slices.Contains(e.Participants, p) {
			members = append(members, p)
		}
	}
	for _, p := range e.Participants {
		if !slices.Contains(members, p) {
			members = append(members, p)
		}
	}
	if len(members) == 0 {
		return shares
	}

	n := int64(len(members))
	base := e.Amount / n
	rem := e.Amount % n
	for i, p := range members {
		share := base
		if int64(i) < rem {
			share++
		}
		shares[p] = share
	}
	return shares
}

// SplitSummaryLabel returns a concise human-readable description of how an expense is split.
func (e Expense) SplitSummaryLabel(totalParticipants int) string {
	if e.SplitMode == SplitCustom {
		active := 0
		for _, v := range e.CustomShares {
			if v > 0 {
				active++
			}
		}
		return fmt.Sprintf("Custom (%d)", active)
	}
	if len(e.Participants) == totalParticipants && totalParticipants > 0 {
		return fmt.Sprintf("Equal (all %d)", len(e.Participants))
	}
	return fmt.Sprintf("Equal (%d)", len(e.Participants))
}

// FormatJPY formats an integer JPY amount with thousands separators (e.g. ¥48,000).
func FormatJPY(amount int64) string {
	neg := amount < 0
	absVal := amount
	if neg {
		if amount == math.MinInt64 {
			return "-¥9,223,372,036,854,775,808"
		}
		absVal = -amount
	}
	s := strconv.FormatInt(absVal, 10)
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	b.WriteString("¥")
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if len(s) > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// FormatSignedJPY formats a net balance with an explicit + or - sign (e.g. +¥26,300, -¥20,100, ¥0).
func FormatSignedJPY(amount int64) string {
	if amount > 0 {
		return "+" + FormatJPY(amount)
	}
	return FormatJPY(amount)
}

// ParseJPY parses a user-entered whole yen amount, allowing optional commas, spaces, or leading ¥.
func ParseJPY(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "¥")
	s = strings.TrimPrefix(s, "￥")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "_", "")
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, errors.New("enter an amount")
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, errors.New("amount must be a whole number")
	}
	return v, nil
}
