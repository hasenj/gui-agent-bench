package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// SplitMode determines how an expense is divided among participants.
type SplitMode string

const (
	SplitEqual  SplitMode = "equal"
	SplitCustom SplitMode = "custom"
)

// Categories supported by SplitTrip.
var Categories = []string{"Food", "Transit", "Lodging", "Tickets", "Other"}

// Expense represents a single shared expense in JPY (integer yen).
type Expense struct {
	ID          string         `json:"id"`
	Description string         `json:"description"`
	Amount      int64          `json:"amount"`
	Category    string         `json:"category"`
	Payer       string         `json:"payer"`
	SplitMode   SplitMode      `json:"split_mode"`
	SplitAmong  []string       `json:"split_among,omitempty"`
	CustomSplit map[string]int64 `json:"custom_split,omitempty"`
}

// Trip is the persisted root state for an offline expense-splitting trip.
type Trip struct {
	Name         string    `json:"name"`
	Currency     string    `json:"currency"`
	Participants []string  `json:"participants"`
	Expenses     []Expense `json:"expenses"`
	NextID       int       `json:"next_id"`
}

// Balance summarizes a single participant's financial position.
type Balance struct {
	Name      string
	Paid      int64
	FairShare int64
	Net       int64 // Paid - FairShare (>0 owed to them, <0 they owe)
}

// Transfer is a single settlement bank transfer from one person to another.
type Transfer struct {
	From   string
	To     string
	Amount int64
}

// DefaultTrip returns the seeded "Kyoto Weekend" sample trip with 4 people and 6 JPY expenses.
func DefaultTrip() Trip {
	return Trip{
		Name:         "Kyoto Weekend",
		Currency:     "JPY",
		Participants: []string{"Ken", "Yuki", "Maya", "Alex"},
		Expenses: []Expense{
			{
				ID:          "exp-1",
				Description: "Shinkansen Round Trip",
				Amount:      55200,
				Category:    "Transit",
				Payer:       "Ken",
				SplitMode:   SplitEqual,
				SplitAmong:  []string{"Ken", "Yuki", "Maya", "Alex"},
			},
			{
				ID:          "exp-2",
				Description: "Machiya Inn (2 Nights)",
				Amount:      48000,
				Category:    "Lodging",
				Payer:       "Yuki",
				SplitMode:   SplitEqual,
				SplitAmong:  []string{"Ken", "Yuki", "Maya", "Alex"},
			},
			{
				ID:          "exp-3",
				Description: "Pontocho Izakaya Dinner",
				Amount:      18400,
				Category:    "Food",
				Payer:       "Maya",
				SplitMode:   SplitEqual,
				SplitAmong:  []string{"Ken", "Yuki", "Maya", "Alex"},
			},
			{
				ID:          "exp-4",
				Description: "Fushimi Inari & Kiyomizu Tickets",
				Amount:      6400,
				Category:    "Tickets",
				Payer:       "Alex",
				SplitMode:   SplitEqual,
				SplitAmong:  []string{"Ken", "Yuki", "Maya", "Alex"},
			},
			{
				ID:          "exp-5",
				Description: "Nishiki Market Street Food",
				Amount:      9600,
				Category:    "Food",
				Payer:       "Ken",
				SplitMode:   SplitCustom,
				CustomSplit: map[string]int64{
					"Ken":  2800,
					"Yuki": 2400,
					"Maya": 2600,
					"Alex": 1800,
				},
			},
			{
				ID:          "exp-6",
				Description: "Arashiyama Bamboo & Taxi",
				Amount:      7200,
				Category:    "Transit",
				Payer:       "Yuki",
				SplitMode:   SplitEqual,
				SplitAmong:  []string{"Yuki", "Maya", "Alex"},
			},
		},
		NextID: 7,
	}
}

// Clone returns a deep copy of Trip so signal updates are immutable and safe.
func (t Trip) Clone() Trip {
	out := Trip{
		Name:         t.Name,
		Currency:     t.Currency,
		Participants: slices.Clone(t.Participants),
		Expenses:     make([]Expense, len(t.Expenses)),
		NextID:       t.NextID,
	}
	for i, e := range t.Expenses {
		ec := e
		ec.SplitAmong = slices.Clone(e.SplitAmong)
		if e.CustomSplit != nil {
			ec.CustomSplit = make(map[string]int64, len(e.CustomSplit))
			for k, v := range e.CustomSplit {
				ec.CustomSplit[k] = v
			}
		}
		out.Expenses[i] = ec
	}
	return out
}

// DefaultDataPath returns the local offline JSON persistence path.
func DefaultDataPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "splittrip", "trip.json")
}

// LoadTrip loads a saved Trip from path, or returns DefaultTrip() if the file does not exist.
func LoadTrip(path string) (Trip, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultTrip(), false, nil
		}
		return DefaultTrip(), false, err
	}
	var trip Trip
	if err := json.Unmarshal(data, &trip); err != nil {
		return DefaultTrip(), false, err
	}
	if trip.Name == "" {
		trip.Name = "Kyoto Weekend"
	}
	if trip.Currency == "" {
		trip.Currency = "JPY"
	}
	if trip.NextID <= len(trip.Expenses) {
		trip.NextID = len(trip.Expenses) + 1
	}
	return trip, true, nil
}

// SaveTrip atomically persists trip as formatted JSON to path.
func SaveTrip(path string, trip Trip) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(trip, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// FormatJPY formats an integer JPY amount with thousands separators (e.g., ¥12,400).
func FormatJPY(amount int64) string {
	neg := amount < 0
	if neg {
		amount = -amount
	}
	s := strconv.FormatInt(amount, 10)
	if len(s) > 3 {
		var b strings.Builder
		rem := len(s) % 3
		if rem > 0 {
			b.WriteString(s[:rem])
			b.WriteByte(',')
		}
		for i := rem; i < len(s); i += 3 {
			if i > rem {
				b.WriteByte(',')
			}
			b.WriteString(s[i : i+3])
		}
		s = b.String()
	}
	if neg {
		return "-¥" + s
	}
	return "¥" + s
}

// FormatSignedJPY formats a net balance with an explicit + or - sign.
func FormatSignedJPY(amount int64) string {
	if amount > 0 {
		return "+" + FormatJPY(amount)
	}
	return FormatJPY(amount)
}

// ParseAmount parses a user-entered JPY amount (allowing commas, spaces, optional ¥).
func ParseAmount(raw string) (int64, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "¥")
	cleaned = strings.TrimPrefix(cleaned, "JPY")
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	if cleaned == "" {
		return 0, errors.New("Enter an amount")
	}
	v, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil {
		return 0, errors.New("Amount must be a whole number in JPY")
	}
	if v <= 0 {
		return 0, errors.New("Amount must be greater than ¥0")
	}
	return v, nil
}

// ParseShareAmount parses a non-negative custom share amount (empty counts as 0).
func ParseShareAmount(raw string) (int64, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "¥")
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	if cleaned == "" {
		return 0, nil
	}
	v, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil || v < 0 {
		return 0, errors.New("Custom shares must be 0 or positive whole numbers")
	}
	return v, nil
}

// ComputeExpenseShares calculates each participant's exact share for one expense.
// For equal splits, any remainder yen (amount % n) is distributed 1 yen at a time
// in participant order so shares always sum to e.Amount exactly.
func ComputeExpenseShares(e Expense, participants []string) map[string]int64 {
	shares := make(map[string]int64, len(participants))
	if e.SplitMode == SplitCustom && len(e.CustomSplit) > 0 {
		for k, v := range e.CustomSplit {
			if v > 0 {
				shares[k] = v
			}
		}
		return shares
	}
	// Equal split: preserve canonical participant ordering when possible.
	members := e.SplitAmong
	if len(members) == 0 {
		members = participants
	}
	ordered := make([]string, 0, len(members))
	seen := make(map[string]bool, len(members))
	for _, p := range participants {
		if slices.Contains(members, p) && !seen[p] {
			ordered = append(ordered, p)
			seen[p] = true
		}
	}
	for _, m := range members {
		if !seen[m] {
			ordered = append(ordered, m)
			seen[m] = true
		}
	}
	if len(ordered) == 0 {
		return shares
	}
	n := int64(len(ordered))
	base := e.Amount / n
	rem := e.Amount % n
	for i, m := range ordered {
		s := base
		if int64(i) < rem {
			s++
		}
		shares[m] = s
	}
	return shares
}

// TotalSpend returns the total trip spend across all expenses.
func TotalSpend(trip Trip) int64 {
	var total int64
	for _, e := range trip.Expenses {
		total += e.Amount
	}
	return total
}

// ComputeBalances returns each participant's paid total, fair share, and net balance.
func ComputeBalances(trip Trip) []Balance {
	paid := make(map[string]int64, len(trip.Participants))
	share := make(map[string]int64, len(trip.Participants))
	for _, e := range trip.Expenses {
		paid[e.Payer] += e.Amount
		for name, amt := range ComputeExpenseShares(e, trip.Participants) {
			share[name] += amt
		}
	}
	out := make([]Balance, len(trip.Participants))
	for i, name := range trip.Participants {
		p := paid[name]
		s := share[name]
		out[i] = Balance{
			Name:      name,
			Paid:      p,
			FairShare: s,
			Net:       p - s,
		}
	}
	return out
}

// ParticipantExpenseCount counts how many expenses reference a participant as payer or in split.
func ParticipantExpenseCount(trip Trip, name string) int {
	count := 0
	for _, e := range trip.Expenses {
		if e.Payer == name {
			count++
			continue
		}
		if e.SplitMode == SplitCustom {
			if amt, ok := e.CustomSplit[name]; ok && amt > 0 {
				count++
			}
		} else if slices.Contains(e.SplitAmong, name) {
			count++
		}
	}
	return count
}

// AddParticipant validates and appends a new participant to trip.
func AddParticipant(trip Trip, rawName string) (Trip, error) {
	name := strings.TrimSpace(rawName)
	if name == "" {
		return trip, errors.New("Enter a participant name")
	}
	if len([]rune(name)) > 32 {
		return trip, errors.New("Name must be 32 characters or fewer")
	}
	for _, existing := range trip.Participants {
		if strings.EqualFold(existing, name) {
			return trip, fmt.Errorf("%q is already in the trip", existing)
		}
	}
	next := trip.Clone()
	next.Participants = append(next.Participants, name)
	return next, nil
}

// RemoveParticipant removes a participant only if they have no associated expenses.
func RemoveParticipant(trip Trip, name string) (Trip, error) {
	if !slices.Contains(trip.Participants, name) {
		return trip, errors.New("Participant not found")
	}
	if c := ParticipantExpenseCount(trip, name); c > 0 {
		return trip, fmt.Errorf("Cannot remove %s: involved in %d expense(s)", name, c)
	}
	next := trip.Clone()
	next.Participants = slices.DeleteFunc(next.Participants, func(p string) bool {
		return p == name
	})
	return next, nil
}

// ValidateExpense validates an expense draft against the current trip participants.
func ValidateExpense(e Expense, participants []string) error {
	if strings.TrimSpace(e.Description) == "" {
		return errors.New("Enter a description")
	}
	if e.Amount <= 0 {
		return errors.New("Amount must be greater than ¥0")
	}
	if !slices.Contains(Categories, e.Category) {
		return errors.New("Select a valid category")
	}
	if !slices.Contains(participants, e.Payer) {
		return errors.New("Select a valid payer")
	}
	switch e.SplitMode {
	case SplitEqual:
		if len(e.SplitAmong) == 0 {
			return errors.New("Select at least one person to split with")
		}
		for _, m := range e.SplitAmong {
			if !slices.Contains(participants, m) {
				return fmt.Errorf("Unknown participant %q in split", m)
			}
		}
	case SplitCustom:
		var sum int64
		nonZero := 0
		for name, amt := range e.CustomSplit {
			if !slices.Contains(participants, name) {
				return fmt.Errorf("Unknown participant %q in custom split", name)
			}
			if amt < 0 {
				return errors.New("Custom shares cannot be negative")
			}
			if amt > 0 {
				nonZero++
			}
			sum += amt
		}
		if nonZero == 0 {
			return errors.New("Assign at least one positive custom share")
		}
		if sum != e.Amount {
			diff := e.Amount - sum
			if diff > 0 {
				return fmt.Errorf("Custom shares are short by %s", FormatJPY(diff))
			}
			return fmt.Errorf("Custom shares exceed total by %s", FormatJPY(-diff))
		}
	default:
		return errors.New("Invalid split mode")
	}
	return nil
}

// UpsertExpense adds a new expense (if e.ID == "") or replaces an existing expense by ID.
func UpsertExpense(trip Trip, e Expense) (Trip, error) {
	e.Description = strings.TrimSpace(e.Description)
	if err := ValidateExpense(e, trip.Participants); err != nil {
		return trip, err
	}
	next := trip.Clone()
	if e.ID == "" {
		if next.NextID <= 0 {
			next.NextID = len(next.Expenses) + 1
		}
		e.ID = fmt.Sprintf("exp-%d", next.NextID)
		next.NextID++
		next.Expenses = append([]Expense{e}, next.Expenses...)
		return next, nil
	}
	for i := range next.Expenses {
		if next.Expenses[i].ID == e.ID {
			next.Expenses[i] = e
			return next, nil
		}
	}
	next.Expenses = append([]Expense{e}, next.Expenses...)
	return next, nil
}

// DeleteExpense removes an expense by ID.
func DeleteExpense(trip Trip, id string) Trip {
	next := trip.Clone()
	next.Expenses = slices.DeleteFunc(next.Expenses, func(e Expense) bool {
		return e.ID == id
	})
	return next
}

type settlementNode struct {
	name string
	net  int64
}

// ComputeSettlements computes the minimum number of bank transfers required to settle all debts.
// Uses exact zero-sum subset partition DP when active non-zero balances <= 16 (guaranteeing
// mathematically minimal transfer count), with deterministic greedy fallback for larger groups.
func ComputeSettlements(balances []Balance) []Transfer {
	active := make([]settlementNode, 0, len(balances))
	for _, b := range balances {
		if b.Net != 0 {
			active = append(active, settlementNode{name: b.Name, net: b.Net})
		}
	}
	if len(active) <= 1 {
		return nil
	}
	// If too many active nodes for exact bitmask DP, fall back to greedy settlement.
	if len(active) > 16 {
		return settleGroupGreedy(active)
	}

	n := len(active)
	fullMask := (1 << n) - 1

	// Compute subset sum for every bitmask.
	subsetSum := make([]int64, 1<<n)
	for mask := 1; mask <= fullMask; mask++ {
		lsb := mask & -mask
		bit := bitsTrailingZeros(lsb)
		subsetSum[mask] = subsetSum[mask^lsb] + active[bit].net
	}

	// dp[mask] = maximum number of disjoint non-empty zero-sum subsets partitioning mask.
	// parent[mask] = submask chosen in the optimal partition.
	dp := make([]int, 1<<n)
	parent := make([]int, 1<<n)
	for mask := 1; mask <= fullMask; mask++ {
		if subsetSum[mask] != 0 {
			continue
		}
		// At minimum, mask itself is 1 zero-sum subset.
		best := 1
		bestSub := mask
		// Iterate proper non-empty submasks that contain the lowest set bit of mask to avoid duplicates.
		lsb := mask & -mask
		for sub := (mask - 1) & mask; sub > 0; sub = (sub - 1) & mask {
			if sub&lsb == 0 {
				continue
			}
			if subsetSum[sub] == 0 {
				rem := mask ^ sub
				if dp[rem] > 0 && dp[sub]+dp[rem] > best {
					best = dp[sub] + dp[rem]
					bestSub = sub
				}
			}
		}
		dp[mask] = best
		parent[mask] = bestSub
	}

	if dp[fullMask] == 0 {
		// Defensive fallback if balances somehow didn't sum to 0.
		return settleGroupGreedy(active)
	}

	// Reconstruct disjoint minimal zero-sum subsets.
	var groups [][]settlementNode
	var collect func(mask int)
	collect = func(mask int) {
		if mask == 0 {
			return
		}
		sub := parent[mask]
		if sub == mask {
			var g []settlementNode
			for i := 0; i < n; i++ {
				if mask&(1<<i) != 0 {
					g = append(g, active[i])
				}
			}
			groups = append(groups, g)
			return
		}
		collect(sub)
		collect(mask ^ sub)
	}
	collect(fullMask)

	// Each irreducible zero-sum subset of size k settles in exactly k-1 transfers via greedy matching.
	var transfers []Transfer
	for _, g := range groups {
		transfers = append(transfers, settleGroupGreedy(g)...)
	}

	// Sort transfers deterministically: largest amount first, then debtor, then creditor.
	sort.Slice(transfers, func(i, j int) bool {
		if transfers[i].Amount != transfers[j].Amount {
			return transfers[i].Amount > transfers[j].Amount
		}
		if transfers[i].From != transfers[j].From {
			return transfers[i].From < transfers[j].From
		}
		return transfers[i].To < transfers[j].To
	})
	return transfers
}

func settleGroupGreedy(nodes []settlementNode) []Transfer {
	type entry struct {
		name string
		amt  int64
	}
	var debtors, creditors []entry
	for _, nd := range nodes {
		if nd.net < 0 {
			debtors = append(debtors, entry{name: nd.name, amt: -nd.net})
		} else if nd.net > 0 {
			creditors = append(creditors, entry{name: nd.name, amt: nd.net})
		}
	}
	sort.Slice(debtors, func(i, j int) bool {
		if debtors[i].amt != debtors[j].amt {
			return debtors[i].amt > debtors[j].amt
		}
		return debtors[i].name < debtors[j].name
	})
	sort.Slice(creditors, func(i, j int) bool {
		if creditors[i].amt != creditors[j].amt {
			return creditors[i].amt > creditors[j].amt
		}
		return creditors[i].name < creditors[j].name
	})

	var transfers []Transfer
	i, j := 0, 0
	for i < len(debtors) && j < len(creditors) {
		amt := debtors[i].amt
		if creditors[j].amt < amt {
			amt = creditors[j].amt
		}
		if amt > 0 {
			transfers = append(transfers, Transfer{
				From:   debtors[i].name,
				To:     creditors[j].name,
				Amount: amt,
			})
		}
		debtors[i].amt -= amt
		creditors[j].amt -= amt
		if debtors[i].amt == 0 {
			i++
		}
		if creditors[j].amt == 0 {
			j++
		}
	}
	return transfers
}

func bitsTrailingZeros(x int) int {
	c := 0
	for x > 1 {
		x >>= 1
		c++
	}
	return c
}

// MaxAbsNet returns the maximum absolute net balance across balances (minimum 1 for safe division).
func MaxAbsNet(balances []Balance) int64 {
	var m int64 = 1
	for _, b := range balances {
		a := int64(math.Abs(float64(b.Net)))
		if a > m {
			m = a
		}
	}
	return m
}

// ExpenseSplitSummary returns a concise human-readable label for how an expense is split.
func ExpenseSplitSummary(e Expense, participants []string) string {
	if e.SplitMode == SplitCustom {
		n := 0
		for _, amt := range e.CustomSplit {
			if amt > 0 {
				n++
			}
		}
		if n == 1 {
			return "Custom · 1 person"
		}
		return fmt.Sprintf("Custom · %d people", n)
	}
	n := len(e.SplitAmong)
	if n == 0 {
		n = len(participants)
	}
	if n == len(participants) && n > 1 {
		return fmt.Sprintf("Equal · all %d", n)
	}
	if n == 1 {
		return "Equal · 1 person"
	}
	return fmt.Sprintf("Equal · %d people", n)
}

// FormatSettlementSummary renders a clean plain-text settlement report for clipboard export.
func FormatSettlementSummary(trip Trip) string {
	balances := ComputeBalances(trip)
	transfers := ComputeSettlements(balances)
	total := TotalSpend(trip)

	var b strings.Builder
	fmt.Fprintf(&b, "%s — Settlement Summary (%s)\n", trip.Name, trip.Currency)
	fmt.Fprintf(&b, "Total Spend: %s across %d expenses (%d people)\n\n", FormatJPY(total), len(trip.Expenses), len(trip.Participants))

	b.WriteString("Balances:\n")
	for _, bal := range balances {
		fmt.Fprintf(&b, "  %-10s  Paid %9s  |  Share %9s  |  Net %10s\n",
			bal.Name, FormatJPY(bal.Paid), FormatJPY(bal.FairShare), FormatSignedJPY(bal.Net))
	}

	b.WriteString("\nMinimum Transfers to Settle:\n")
	if len(transfers) == 0 {
		b.WriteString("  Everyone is settled up!\n")
	} else {
		for i, tr := range transfers {
			fmt.Fprintf(&b, "  %d. %s → %s: %s\n", i+1, tr.From, tr.To, FormatJPY(tr.Amount))
		}
	}
	return b.String()
}
