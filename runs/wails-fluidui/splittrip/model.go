package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Category classifies a trip expense.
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

// SplitMode defines how an expense is divided among participants.
type SplitMode string

const (
	SplitEqual  SplitMode = "equal"
	SplitCustom SplitMode = "custom"
)

// Expense represents a single shared trip expense in whole JPY.
type Expense struct {
	ID           string           `json:"id"`
	Description  string           `json:"description"`
	Amount       int64            `json:"amount"`
	Category     Category         `json:"category"`
	Payer        string           `json:"payer"`
	SplitMode    SplitMode        `json:"split_mode"`
	SplitAmong   []string         `json:"split_among,omitempty"`
	CustomShares map[string]int64 `json:"custom_shares,omitempty"`
}

// Trip is the persisted root state of splittrip.
type Trip struct {
	Name         string    `json:"name"`
	Currency     string    `json:"currency"`
	Participants []string  `json:"participants"`
	Expenses     []Expense `json:"expenses"`
	NextID       int       `json:"next_id"`
}

// PersonBalance summarizes one participant's financial standing on the trip.
type PersonBalance struct {
	Name         string
	Paid         int64
	Share        int64
	Net          int64 // Paid - Share (>0 owed money, <0 owes money)
	ExpenseCount int
	MaxAbsNet    int64
}

// Transfer represents one bank transfer needed to settle up.
type Transfer struct {
	From   string
	To     string
	Amount int64
}

// SampleTrip returns the seeded Kyoto Weekend trip with 4 people and 6 JPY expenses.
func SampleTrip() Trip {
	return Trip{
		Name:         "Kyoto Weekend",
		Currency:     "JPY",
		Participants: []string{"Ken", "Yuki", "Maya", "Alex"},
		NextID:       7,
		Expenses: []Expense{
			{
				ID:          "exp-1",
				Description: "Shinkansen Tickets (Tokyo -> Kyoto)",
				Amount:      55200,
				Category:    CategoryTransit,
				Payer:       "Ken",
				SplitMode:   SplitEqual,
				SplitAmong:  []string{"Ken", "Yuki", "Maya", "Alex"},
			},
			{
				ID:          "exp-2",
				Description: "Machiyado Ryokan (2 Nights)",
				Amount:      48000,
				Category:    CategoryLodging,
				Payer:       "Yuki",
				SplitMode:   SplitEqual,
				SplitAmong:  []string{"Ken", "Yuki", "Maya", "Alex"},
			},
			{
				ID:          "exp-3",
				Description: "Nishiki Market & Kaiseki Dinner",
				Amount:      26400,
				Category:    CategoryFood,
				Payer:       "Ken",
				SplitMode:   SplitEqual,
				SplitAmong:  []string{"Ken", "Yuki", "Maya", "Alex"},
			},
			{
				ID:          "exp-4",
				Description: "Kiyomizu-dera & Fushimi Inari Passes",
				Amount:      8800,
				Category:    CategoryTickets,
				Payer:       "Maya",
				SplitMode:   SplitEqual,
				SplitAmong:  []string{"Ken", "Yuki", "Maya", "Alex"},
			},
			{
				ID:          "exp-5",
				Description: "Arashiyama Matcha & Street Snacks",
				Amount:      7200,
				Category:    CategoryFood,
				Payer:       "Alex",
				SplitMode:   SplitEqual,
				SplitAmong:  []string{"Yuki", "Maya", "Alex"},
			},
			{
				ID:          "exp-6",
				Description: "Kyoto Taxi & Ceramic Souvenirs",
				Amount:      9600,
				Category:    CategoryOther,
				Payer:       "Maya",
				SplitMode:   SplitCustom,
				CustomShares: map[string]int64{
					"Ken":  2000,
					"Yuki": 2600,
					"Maya": 3000,
					"Alex": 2000,
				},
			},
		},
	}
}

// Clone makes a deep copy of the trip.
func (t Trip) Clone() Trip {
	cp := Trip{
		Name:         t.Name,
		Currency:     t.Currency,
		Participants: slices.Clone(t.Participants),
		Expenses:     make([]Expense, len(t.Expenses)),
		NextID:       t.NextID,
	}
	for i, e := range t.Expenses {
		ec := e
		ec.SplitAmong = slices.Clone(e.SplitAmong)
		if e.CustomShares != nil {
			ec.CustomShares = make(map[string]int64, len(e.CustomShares))
			for k, v := range e.CustomShares {
				ec.CustomShares[k] = v
			}
		}
		cp.Expenses[i] = ec
	}
	return cp
}

// TotalSpend returns the sum of all expense amounts in the trip.
func (t Trip) TotalSpend() int64 {
	var total int64
	for _, e := range t.Expenses {
		total += e.Amount
	}
	return total
}

// FormatJPY formats a whole yen amount with commas and a yen symbol (e.g., "¥55,200").
func FormatJPY(amount int64) string {
	neg := amount < 0
	if neg {
		amount = -amount
	}
	digits := strconv.FormatInt(amount, 10)
	var b strings.Builder
	if neg {
		b.WriteString("-")
	}
	b.WriteString("¥")
	rem := len(digits) % 3
	if rem > 0 {
		b.WriteString(digits[:rem])
		if len(digits) > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(digits); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

// FormatSignedJPY formats a balance with explicit leading + or - (e.g., "+¥45,000", "-¥31,800", "¥0").
func FormatSignedJPY(amount int64) string {
	if amount > 0 {
		return "+" + FormatJPY(amount)
	}
	if amount < 0 {
		return FormatJPY(amount)
	}
	return "¥0"
}

// ParseAmount parses a user-entered JPY amount string (accepting optional commas, spaces, or ¥).
func ParseAmount(raw string) (int64, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "¥")
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	if cleaned == "" {
		return 0, errors.New("amount is required")
	}
	val, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil {
		return 0, errors.New("enter a whole yen number")
	}
	if val <= 0 {
		return 0, errors.New("amount must be greater than zero")
	}
	return val, nil
}

// ParseNonNegativeAmount parses a custom share field (empty is treated as 0).
func ParseNonNegativeAmount(raw string) (int64, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "¥")
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	if cleaned == "" {
		return 0, nil
	}
	val, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil {
		return 0, errors.New("must be a whole number")
	}
	if val < 0 {
		return 0, errors.New("cannot be negative")
	}
	return val, nil
}

// EqualShares distributes amount evenly across members, assigning any remainder yen
// deterministically 1 yen at a time in member slice order.
func EqualShares(amount int64, members []string) map[string]int64 {
	res := make(map[string]int64, len(members))
	if len(members) == 0 {
		return res
	}
	n := int64(len(members))
	base := amount / n
	rem := amount % n
	for i, m := range members {
		share := base
		if int64(i) < rem {
			share++
		}
		res[m] = share
	}
	return res
}

// ExpenseShares returns the per-person share map for an expense.
func ExpenseShares(exp Expense) map[string]int64 {
	if exp.SplitMode == SplitCustom {
		res := make(map[string]int64, len(exp.CustomShares))
		for k, v := range exp.CustomShares {
			if v > 0 {
				res[k] = v
			}
		}
		return res
	}
	return EqualShares(exp.Amount, exp.SplitAmong)
}

// ValidateParticipantName checks for empty or case-insensitive duplicate participant names.
func ValidateParticipantName(name string, existing []string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return errors.New("enter a participant name")
	}
	if len([]rune(trimmed)) > 28 {
		return errors.New("name must be 28 characters or fewer")
	}
	for _, p := range existing {
		if strings.EqualFold(strings.TrimSpace(p), trimmed) {
			return fmt.Errorf("%q is already in this trip", trimmed)
		}
	}
	return nil
}

// ParticipantExpenseCount returns how many expenses reference name as payer or split member.
func ParticipantExpenseCount(trip Trip, name string) int {
	count := 0
	for _, e := range trip.Expenses {
		if e.Payer == name {
			count++
			continue
		}
		if e.SplitMode == SplitCustom {
			if e.CustomShares[name] > 0 {
				count++
			}
		} else if slices.Contains(e.SplitAmong, name) {
			count++
		}
	}
	return count
}

// CanRemoveParticipant returns true only if the participant is not referenced by any expense.
func CanRemoveParticipant(trip Trip, name string) bool {
	return ParticipantExpenseCount(trip, name) == 0
}

// ValidateExpense validates an expense before saving.
func ValidateExpense(trip Trip, exp Expense) error {
	if strings.TrimSpace(exp.Description) == "" {
		return errors.New("description is required")
	}
	if exp.Amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	if !slices.Contains(AllCategories, exp.Category) {
		return errors.New("choose a valid category")
	}
	if !slices.Contains(trip.Participants, exp.Payer) {
		return errors.New("choose a valid payer")
	}
	switch exp.SplitMode {
	case SplitEqual:
		if len(exp.SplitAmong) == 0 {
			return errors.New("select at least one participant to split with")
		}
		for _, m := range exp.SplitAmong {
			if !slices.Contains(trip.Participants, m) {
				return fmt.Errorf("unknown participant %q in split", m)
			}
		}
	case SplitCustom:
		var sum int64
		for m, v := range exp.CustomShares {
			if v < 0 {
				return fmt.Errorf("share for %s cannot be negative", m)
			}
			if v > 0 && !slices.Contains(trip.Participants, m) {
				return fmt.Errorf("unknown participant %q in custom shares", m)
			}
			sum += v
		}
		if sum != exp.Amount {
			diff := exp.Amount - sum
			if diff > 0 {
				return fmt.Errorf("custom shares are %s short of total", FormatJPY(diff))
			}
			return fmt.Errorf("custom shares exceed total by %s", FormatJPY(-diff))
		}
	default:
		return errors.New("invalid split mode")
	}
	return nil
}

// ComputeBalances calculates paid, fair share, and net balance for every participant.
func ComputeBalances(trip Trip) []PersonBalance {
	paid := make(map[string]int64, len(trip.Participants))
	share := make(map[string]int64, len(trip.Participants))
	counts := make(map[string]int, len(trip.Participants))

	for _, e := range trip.Expenses {
		paid[e.Payer] += e.Amount
		seen := map[string]bool{e.Payer: true}
		counts[e.Payer]++

		for member, amt := range ExpenseShares(e) {
			share[member] += amt
			if !seen[member] && amt > 0 {
				counts[member]++
				seen[member] = true
			}
		}
	}

	out := make([]PersonBalance, len(trip.Participants))
	var maxAbs int64
	for i, name := range trip.Participants {
		net := paid[name] - share[name]
		absNet := net
		if absNet < 0 {
			absNet = -absNet
		}
		if absNet > maxAbs {
			maxAbs = absNet
		}
		out[i] = PersonBalance{
			Name:         name,
			Paid:         paid[name],
			Share:        share[name],
			Net:          net,
			ExpenseCount: counts[name],
		}
	}
	for i := range out {
		out[i].MaxAbsNet = maxAbs
	}
	return out
}

type netEntry struct {
	name string
	net  int64
}

// ComputeSettlement computes the minimum number of transfers needed to settle all balances.
// For <= 14 non-zero participants it uses exact DP subset partitioning to find the true global
// minimum number of transfers; for larger groups it falls back to greedy matching.
func ComputeSettlement(balances []PersonBalance) []Transfer {
	var nonZero []netEntry
	for _, b := range balances {
		if b.Net != 0 {
			nonZero = append(nonZero, netEntry{name: b.Name, net: b.Net})
		}
	}
	if len(nonZero) < 2 {
		return nil
	}

	if len(nonZero) <= 14 {
		subsets := partitionZeroSumSubsets(nonZero)
		var transfers []Transfer
		for _, group := range subsets {
			transfers = append(transfers, settleGreedy(group)...)
		}
		sortTransfers(transfers)
		return transfers
	}

	transfers := settleGreedy(nonZero)
	sortTransfers(transfers)
	return transfers
}

// partitionZeroSumSubsets partitions nonZero entries into the maximum number of disjoint
// non-empty subsets that each sum to zero. A partition into M zero-sum subsets settles in
// exactly (N - M) transfers, which is provably optimal.
func partitionZeroSumSubsets(entries []netEntry) [][]netEntry {
	n := len(entries)
	fullMask := (1 << n) - 1

	sums := make([]int64, 1<<n)
	for mask := 1; mask <= fullMask; mask++ {
		lsb := mask & -mask
		idx := bitsTrailingZeros(lsb)
		sums[mask] = sums[mask^lsb] + entries[idx].net
	}

	// dp[mask] = max number of zero-sum subsets covering mask
	dp := make([]int, 1<<n)
	choice := make([]int, 1<<n)
	for i := range dp {
		dp[i] = -1
	}
	dp[0] = 0

	for mask := 1; mask <= fullMask; mask++ {
		if sums[mask] != 0 {
			continue
		}
		// Start with mask as a single subset.
		dp[mask] = 1
		choice[mask] = mask

		// Try splitting off a smaller non-empty zero-sum submask.
		for sub := (mask - 1) & mask; sub > 0; sub = (sub - 1) & mask {
			if sums[sub] == 0 && dp[mask^sub] > 0 {
				if cand := dp[mask^sub] + 1; cand > dp[mask] {
					dp[mask] = cand
					choice[mask] = sub
				}
			}
		}
	}

	if dp[fullMask] <= 0 {
		return [][]netEntry{entries}
	}

	var result [][]netEntry
	for rem := fullMask; rem > 0; {
		sub := choice[rem]
		var group []netEntry
		for i := 0; i < n; i++ {
			if sub&(1<<i) != 0 {
				group = append(group, entries[i])
			}
		}
		result = append(result, group)
		rem ^= sub
	}
	return result
}

func bitsTrailingZeros(x int) int {
	c := 0
	for x&1 == 0 {
		x >>= 1
		c++
	}
	return c
}

func settleGreedy(entries []netEntry) []Transfer {
	var debtors []netEntry
	var creditors []netEntry
	for _, e := range entries {
		if e.net < 0 {
			debtors = append(debtors, netEntry{name: e.name, net: -e.net})
		} else if e.net > 0 {
			creditors = append(creditors, netEntry{name: e.name, net: e.net})
		}
	}
	sort.Slice(debtors, func(i, j int) bool {
		if debtors[i].net != debtors[j].net {
			return debtors[i].net > debtors[j].net
		}
		return debtors[i].name < debtors[j].name
	})
	sort.Slice(creditors, func(i, j int) bool {
		if creditors[i].net != creditors[j].net {
			return creditors[i].net > creditors[j].net
		}
		return creditors[i].name < creditors[j].name
	})

	var transfers []Transfer
	i, j := 0, 0
	for i < len(debtors) && j < len(creditors) {
		amt := min(debtors[i].net, creditors[j].net)
		if amt > 0 {
			transfers = append(transfers, Transfer{
				From:   debtors[i].name,
				To:     creditors[j].name,
				Amount: amt,
			})
		}
		debtors[i].net -= amt
		creditors[j].net -= amt
		if debtors[i].net == 0 {
			i++
		}
		if creditors[j].net == 0 {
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

// SplitSummary returns a short human-readable description of an expense's split.
func SplitSummary(exp Expense, totalParticipants int) string {
	if exp.SplitMode == SplitCustom {
		n := 0
		for _, v := range exp.CustomShares {
			if v > 0 {
				n++
			}
		}
		return fmt.Sprintf("Custom (%d)", n)
	}
	if len(exp.SplitAmong) == totalParticipants && totalParticipants > 0 {
		return fmt.Sprintf("Equal (all %d)", totalParticipants)
	}
	return fmt.Sprintf("Equal (%d)", len(exp.SplitAmong))
}

// FormatSettlementSummary renders a clean plain-text summary suitable for clipboard export.
func FormatSettlementSummary(trip Trip) string {
	balances := ComputeBalances(trip)
	transfers := ComputeSettlement(balances)
	total := trip.TotalSpend()

	var b strings.Builder
	fmt.Fprintf(&b, "%s — Settlement Summary\n", trip.Name)
	fmt.Fprintf(&b, "Total Spent: %s across %d expenses (%d participants)\n\n",
		FormatJPY(total), len(trip.Expenses), len(trip.Participants))

	b.WriteString("Balances:\n")
	for _, pb := range balances {
		fmt.Fprintf(&b, "  %-10s  Paid: %9s  |  Share: %9s  |  Net: %10s\n",
			pb.Name, FormatJPY(pb.Paid), FormatJPY(pb.Share), FormatSignedJPY(pb.Net))
	}

	b.WriteString("\nMinimum Transfers to Settle:\n")
	if len(transfers) == 0 {
		b.WriteString("  Everyone is settled up — no transfers needed.\n")
	} else {
		for _, tr := range transfers {
			fmt.Fprintf(&b, "  %s -> %s: %s\n", tr.From, tr.To, FormatJPY(tr.Amount))
		}
	}
	return b.String()
}

// AveragePerPerson returns the rounded whole-yen average spend per participant.
func AveragePerPerson(trip Trip) int64 {
	if len(trip.Participants) == 0 {
		return 0
	}
	return int64(math.Round(float64(trip.TotalSpend()) / float64(len(trip.Participants))))
}
