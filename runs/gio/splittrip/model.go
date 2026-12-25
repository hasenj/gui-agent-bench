package main

import (
	"errors"
	"fmt"
	"math/bits"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Category string

const (
	CategoryFood    Category = "Food"
	CategoryTransit Category = "Transit"
	CategoryLodging Category = "Lodging"
	CategoryTickets Category = "Tickets"
	CategoryOther   Category = "Other"
)

var AllCategories = []Category{
	CategoryFood,
	CategoryTransit,
	CategoryLodging,
	CategoryTickets,
	CategoryOther,
}

type SplitMode string

const (
	SplitEqual  SplitMode = "equal"
	SplitCustom SplitMode = "custom"
)

type Expense struct {
	ID           string           `json:"id"`
	Description  string           `json:"description"`
	Amount       int64            `json:"amount"`
	Category     Category         `json:"category"`
	Payer        string           `json:"payer"`
	SplitMode    SplitMode        `json:"split_mode"`
	Participants []string         `json:"participants,omitempty"`
	CustomShares map[string]int64 `json:"custom_shares,omitempty"`
	CreatedAt    string           `json:"created_at"`
}

type Trip struct {
	Name         string    `json:"name"`
	Currency     string    `json:"currency"`
	DarkMode     bool      `json:"dark_mode"`
	Participants []string  `json:"participants"`
	Expenses     []Expense `json:"expenses"`
	NextID       int       `json:"next_id"`
}

type PersonBalance struct {
	Name         string
	Paid         int64
	FairShare    int64
	Net          int64
	ExpenseCount int
}

type Transfer struct {
	From   string
	To     string
	Amount int64
}

func SeedTrip() Trip {
	return Trip{
		Name:         "Kyoto Weekend",
		Currency:     "JPY",
		DarkMode:     false,
		Participants: []string{"Ken", "Yuki", "Maya", "Alex"},
		NextID:       7,
		Expenses: []Expense{
			{
				ID:           "exp-1",
				Description:  "Boutique Machiya Stay (2 nights)",
				Amount:       48000,
				Category:     CategoryLodging,
				Payer:        "Ken",
				SplitMode:    SplitEqual,
				Participants: []string{"Ken", "Yuki", "Maya", "Alex"},
				CreatedAt:    "2026-10-16T15:30:00+09:00",
			},
			{
				ID:           "exp-2",
				Description:  "Shinkansen & ICOCA Passes",
				Amount:       24800,
				Category:     CategoryTransit,
				Payer:        "Yuki",
				SplitMode:    SplitEqual,
				Participants: []string{"Ken", "Yuki", "Maya", "Alex"},
				CreatedAt:    "2026-10-16T11:20:00+09:00",
			},
			{
				ID:           "exp-3",
				Description:  "Pontocho Kaiseki Dinner",
				Amount:       26400,
				Category:     CategoryFood,
				Payer:        "Ken",
				SplitMode:    SplitEqual,
				Participants: []string{"Ken", "Yuki", "Maya", "Alex"},
				CreatedAt:    "2026-10-16T19:45:00+09:00",
			},
			{
				ID:           "exp-4",
				Description:  "Kiyomizu-dera & Fushimi Inari Tickets",
				Amount:       7200,
				Category:     CategoryTickets,
				Payer:        "Maya",
				SplitMode:    SplitEqual,
				Participants: []string{"Ken", "Yuki", "Maya", "Alex"},
				CreatedAt:    "2026-10-17T09:15:00+09:00",
			},
			{
				ID:          "exp-5",
				Description: "Nishiki Market Matcha & Sake Tasting",
				Amount:      9000,
				Category:    CategoryFood,
				Payer:       "Alex",
				SplitMode:   SplitCustom,
				CustomShares: map[string]int64{
					"Ken":  2500,
					"Yuki": 2000,
					"Maya": 2500,
					"Alex": 2000,
				},
				CreatedAt: "2026-10-17T13:10:00+09:00",
			},
			{
				ID:           "exp-6",
				Description:  "Arashiyama River Boat & Tea House",
				Amount:       9600,
				Category:     CategoryOther,
				Payer:        "Yuki",
				SplitMode:    SplitEqual,
				Participants: []string{"Ken", "Yuki", "Maya"},
				CreatedAt:    "2026-10-18T10:40:00+09:00",
			},
		},
	}
}

func IsValidCategory(c Category) bool {
	for _, cat := range AllCategories {
		if cat == c {
			return true
		}
	}
	return false
}

func (t *Trip) HasParticipant(name string) bool {
	for _, p := range t.Participants {
		if p == name {
			return true
		}
	}
	return false
}

func (t *Trip) AddParticipant(raw string) error {
	name := strings.TrimSpace(raw)
	if name == "" {
		return errors.New("Enter a participant name.")
	}
	if len([]rune(name)) > 24 {
		return errors.New("Name must be 24 characters or fewer.")
	}
	for _, p := range t.Participants {
		if strings.EqualFold(p, name) {
			return fmt.Errorf("%q is already in this trip.", p)
		}
	}
	t.Participants = append(t.Participants, name)
	return nil
}

func (t *Trip) ParticipantExpenseCount(name string) int {
	count := 0
	for _, e := range t.Expenses {
		if expenseInvolves(e, name) {
			count++
		}
	}
	return count
}

func expenseInvolves(e Expense, name string) bool {
	if e.Payer == name {
		return true
	}
	if e.SplitMode == SplitCustom {
		if v, ok := e.CustomShares[name]; ok && v > 0 {
			return true
		}
		return false
	}
	for _, p := range e.Participants {
		if p == name {
			return true
		}
	}
	return false
}

func (t *Trip) CanRemoveParticipant(name string) bool {
	return t.HasParticipant(name) && t.ParticipantExpenseCount(name) == 0
}

func (t *Trip) RemoveParticipant(name string) error {
	if !t.HasParticipant(name) {
		return fmt.Errorf("Participant %q not found.", name)
	}
	if cnt := t.ParticipantExpenseCount(name); cnt > 0 {
		return fmt.Errorf("Cannot remove %s: linked to %d expense(s).", name, cnt)
	}
	next := make([]string, 0, len(t.Participants)-1)
	for _, p := range t.Participants {
		if p != name {
			next = append(next, p)
		}
	}
	t.Participants = next
	return nil
}

func (t *Trip) ValidateExpense(e Expense) error {
	if strings.TrimSpace(e.Description) == "" {
		return errors.New("Description is required.")
	}
	if e.Amount <= 0 {
		return errors.New("Amount must be greater than ¥0.")
	}
	if !IsValidCategory(e.Category) {
		return errors.New("Choose a valid category.")
	}
	if !t.HasParticipant(e.Payer) {
		return errors.New("Choose a valid payer.")
	}
	switch e.SplitMode {
	case SplitEqual:
		if len(e.Participants) == 0 {
			return errors.New("Select at least one person to split with.")
		}
		seen := make(map[string]bool, len(e.Participants))
		for _, p := range e.Participants {
			if !t.HasParticipant(p) {
				return fmt.Errorf("Unknown participant %q.", p)
			}
			if seen[p] {
				return fmt.Errorf("Duplicate participant %q.", p)
			}
			seen[p] = true
		}
	case SplitCustom:
		var sum int64
		nonZero := 0
		for p, v := range e.CustomShares {
			if !t.HasParticipant(p) {
				return fmt.Errorf("Unknown participant %q.", p)
			}
			if v < 0 {
				return fmt.Errorf("Share for %s cannot be negative.", p)
			}
			sum += v
			if v > 0 {
				nonZero++
			}
		}
		if nonZero == 0 {
			return errors.New("Assign a positive share to at least one person.")
		}
		if sum != e.Amount {
			diff := e.Amount - sum
			if diff > 0 {
				return fmt.Errorf("Custom shares are short by %s.", FormatJPY(diff))
			}
			return fmt.Errorf("Custom shares exceed total by %s.", FormatJPY(-diff))
		}
	default:
		return errors.New("Invalid split mode.")
	}
	return nil
}

func (t *Trip) AddExpense(e Expense) (Expense, error) {
	e.Description = strings.TrimSpace(e.Description)
	if err := t.ValidateExpense(e); err != nil {
		return Expense{}, err
	}
	if t.NextID <= 0 {
		t.NextID = len(t.Expenses) + 1
	}
	e.ID = fmt.Sprintf("exp-%d", t.NextID)
	t.NextID++
	if e.CreatedAt == "" {
		e.CreatedAt = time.Now().Format(time.RFC3339)
	}
	e = cloneExpense(e)
	t.Expenses = append([]Expense{e}, t.Expenses...)
	return e, nil
}

func (t *Trip) UpdateExpense(e Expense) error {
	e.Description = strings.TrimSpace(e.Description)
	if err := t.ValidateExpense(e); err != nil {
		return err
	}
	for i := range t.Expenses {
		if t.Expenses[i].ID == e.ID {
			if e.CreatedAt == "" {
				e.CreatedAt = t.Expenses[i].CreatedAt
			}
			t.Expenses[i] = cloneExpense(e)
			return nil
		}
	}
	return errors.New("Expense not found.")
}

func (t *Trip) DeleteExpense(id string) bool {
	for i, e := range t.Expenses {
		if e.ID == id {
			t.Expenses = append(t.Expenses[:i], t.Expenses[i+1:]...)
			return true
		}
	}
	return false
}

func cloneExpense(e Expense) Expense {
	cp := e
	if len(e.Participants) > 0 {
		cp.Participants = append([]string(nil), e.Participants...)
	} else {
		cp.Participants = nil
	}
	if len(e.CustomShares) > 0 {
		cp.CustomShares = make(map[string]int64, len(e.CustomShares))
		for k, v := range e.CustomShares {
			if v > 0 {
				cp.CustomShares[k] = v
			}
		}
	} else {
		cp.CustomShares = nil
	}
	return cp
}

// ExpenseShares returns the integer JPY share owed by each participant for an expense.
func ExpenseShares(e Expense) map[string]int64 {
	shares := make(map[string]int64)
	if e.SplitMode == SplitCustom {
		for p, v := range e.CustomShares {
			if v > 0 {
				shares[p] = v
			}
		}
		return shares
	}
	n := int64(len(e.Participants))
	if n == 0 {
		return shares
	}
	base := e.Amount / n
	rem := e.Amount % n
	for i, p := range e.Participants {
		amt := base
		if int64(i) < rem {
			amt++
		}
		shares[p] = amt
	}
	return shares
}

func (t *Trip) TotalSpend() int64 {
	var total int64
	for _, e := range t.Expenses {
		total += e.Amount
	}
	return total
}

func (t *Trip) FilteredExpenses(cat Category, payer string) []Expense {
	out := make([]Expense, 0, len(t.Expenses))
	for _, e := range t.Expenses {
		if cat != "" && e.Category != cat {
			continue
		}
		if payer != "" && e.Payer != payer {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (t *Trip) ComputeBalances() []PersonBalance {
	idx := make(map[string]int, len(t.Participants))
	balances := make([]PersonBalance, len(t.Participants))
	for i, p := range t.Participants {
		idx[p] = i
		balances[i] = PersonBalance{Name: p}
	}
	for _, e := range t.Expenses {
		if i, ok := idx[e.Payer]; ok {
			balances[i].Paid += e.Amount
		}
		shares := ExpenseShares(e)
		for p, amt := range shares {
			if i, ok := idx[p]; ok {
				balances[i].FairShare += amt
			}
		}
		for i, p := range t.Participants {
			if expenseInvolves(e, p) {
				balances[i].ExpenseCount++
			}
		}
	}
	for i := range balances {
		balances[i].Net = balances[i].Paid - balances[i].FairShare
	}
	return balances
}

// ComputeSettlements calculates the minimum number of transfers required to settle all balances.
// For <= 16 non-zero participants it finds the exact optimum via subset-sum DP partitioning;
// for larger groups it uses largest-debtor/largest-creditor greedy matching.
func ComputeSettlements(balances []PersonBalance) []Transfer {
	type node struct {
		name string
		net  int64
	}
	var active []node
	for _, b := range balances {
		if b.Net != 0 {
			active = append(active, node{name: b.Name, net: b.Net})
		}
	}
	n := len(active)
	if n == 0 {
		return nil
	}

	if n <= 16 {
		totalMasks := 1 << n
		sums := make([]int64, totalMasks)
		for mask := 1; mask < totalMasks; mask++ {
			lsb := mask & -mask
			bit := bits.TrailingZeros(uint(lsb))
			sums[mask] = sums[mask^lsb] + active[bit].net
		}
		// dp[mask] = maximum number of non-empty zero-sum subsets partitioning mask (-1 if impossible).
		dp := make([]int, totalMasks)
		parent := make([]int, totalMasks)
		for i := 1; i < totalMasks; i++ {
			dp[i] = -1
		}
		for mask := 1; mask < totalMasks; mask++ {
			if sums[mask] != 0 {
				continue
			}
			// Base case: mask itself is 1 zero-sum subset.
			dp[mask] = 1
			parent[mask] = mask
			// Try splitting off a smaller zero-sum submask that contains the lowest set bit.
			lsb := mask & -mask
			for sub := (mask - 1) & mask; sub > 0; sub = (sub - 1) & mask {
				if sub&lsb == 0 {
					continue
				}
				if sums[sub] == 0 && dp[sub] > 0 && dp[mask^sub] > 0 {
					if cand := dp[sub] + dp[mask^sub]; cand > dp[mask] {
						dp[mask] = cand
						parent[mask] = sub
					}
				}
			}
		}
		full := totalMasks - 1
		if dp[full] > 0 {
			var transfers []Transfer
			var collect func(mask int)
			collect = func(mask int) {
				if mask == 0 {
					return
				}
				p := parent[mask]
				if p == mask {
					var group []PersonBalance
					for i := 0; i < n; i++ {
						if mask&(1<<i) != 0 {
							group = append(group, PersonBalance{Name: active[i].name, Net: active[i].net})
						}
					}
					transfers = append(transfers, settleGreedy(group)...)
					return
				}
				collect(p)
				collect(mask ^ p)
			}
			collect(full)
			sortTransfers(transfers)
			return transfers
		}
	}

	transfers := settleGreedy(balances)
	sortTransfers(transfers)
	return transfers
}

func settleGreedy(balances []PersonBalance) []Transfer {
	type entry struct {
		name   string
		amount int64
	}
	var debtors, creditors []entry
	for _, b := range balances {
		if b.Net < 0 {
			debtors = append(debtors, entry{name: b.Name, amount: -b.Net})
		} else if b.Net > 0 {
			creditors = append(creditors, entry{name: b.Name, amount: b.Net})
		}
	}
	sort.Slice(debtors, func(i, j int) bool {
		if debtors[i].amount != debtors[j].amount {
			return debtors[i].amount > debtors[j].amount
		}
		return debtors[i].name < debtors[j].name
	})
	sort.Slice(creditors, func(i, j int) bool {
		if creditors[i].amount != creditors[j].amount {
			return creditors[i].amount > creditors[j].amount
		}
		return creditors[i].name < creditors[j].name
	})

	var transfers []Transfer
	i, j := 0, 0
	for i < len(debtors) && j < len(creditors) {
		pay := debtors[i].amount
		if creditors[j].amount < pay {
			pay = creditors[j].amount
		}
		if pay > 0 {
			transfers = append(transfers, Transfer{
				From:   debtors[i].name,
				To:     creditors[j].name,
				Amount: pay,
			})
		}
		debtors[i].amount -= pay
		creditors[j].amount -= pay
		if debtors[i].amount == 0 {
			i++
		}
		if creditors[j].amount == 0 {
			j++
		}
	}
	return transfers
}

func sortTransfers(transfers []Transfer) {
	sort.Slice(transfers, func(i, j int) bool {
		if transfers[i].Amount != transfers[j].Amount {
			return transfers[i].Amount > transfers[j].Amount
		}
		if transfers[i].From != transfers[j].From {
			return transfers[i].From < transfers[j].From
		}
		return transfers[i].To < transfers[j].To
	})
}

func FormatJPY(amount int64) string {
	neg := amount < 0
	if neg {
		amount = -amount
	}
	s := strconv.FormatInt(amount, 10)
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	b.WriteString("¥")
	rem := len(s) % 3
	if rem == 0 {
		rem = 3
	}
	b.WriteString(s[:rem])
	for i := rem; i < len(s); i += 3 {
		b.WriteByte(',')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func FormatSignedJPY(amount int64) string {
	if amount > 0 {
		return "+" + FormatJPY(amount)
	}
	return FormatJPY(amount)
}

func ParseJPY(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, "¥", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, errors.New("empty amount")
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, err
	}
	return v, nil
}

func SplitSummaryLabel(e Expense) string {
	if e.SplitMode == SplitCustom {
		cnt := 0
		for _, v := range e.CustomShares {
			if v > 0 {
				cnt++
			}
		}
		return fmt.Sprintf("Custom · %d %s", cnt, plural(cnt, "person", "people"))
	}
	cnt := len(e.Participants)
	return fmt.Sprintf("Equal · %d %s", cnt, plural(cnt, "person", "people"))
}

func plural(n int, singular, pl string) string {
	if n == 1 {
		return singular
	}
	return pl
}

func FormatSettlementSummary(trip *Trip, balances []PersonBalance, transfers []Transfer) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s — Settlement Summary (%s)\n", trip.Name, trip.Currency)
	fmt.Fprintf(&b, "Total Spend: %s across %d %s\n\n",
		FormatJPY(trip.TotalSpend()),
		len(trip.Expenses),
		plural(len(trip.Expenses), "expense", "expenses"),
	)
	b.WriteString("Balances:\n")
	for _, bal := range balances {
		fmt.Fprintf(&b, "  - %s: paid %s, share %s, net %s\n",
			bal.Name,
			FormatJPY(bal.Paid),
			FormatJPY(bal.FairShare),
			FormatSignedJPY(bal.Net),
		)
	}
	b.WriteString("\nMinimum Transfers to Settle:\n")
	if len(transfers) == 0 {
		b.WriteString("  All settled! No transfers needed.\n")
	} else {
		for _, tr := range transfers {
			fmt.Fprintf(&b, "  - %s -> %s: %s\n", tr.From, tr.To, FormatJPY(tr.Amount))
		}
	}
	return b.String()
}
