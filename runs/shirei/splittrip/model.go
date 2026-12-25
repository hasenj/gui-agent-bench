package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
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
}

type Trip struct {
	Name         string    `json:"name"`
	Currency     string    `json:"currency"`
	Participants []string  `json:"participants"`
	Expenses     []Expense `json:"expenses"`
	NextID       int       `json:"next_id"`
}

type PersonBalance struct {
	Name         string
	Paid         int64
	FairShare    int64
	Net          int64 // Paid - FairShare (>0 means owed money, <0 means owes money)
	ExpenseCount int   // number of expenses where person is payer or has a non-zero/included share
}

type Transfer struct {
	From   string
	To     string
	Amount int64
}

func SeededKyotoTrip() Trip {
	all := []string{"Ken", "Yuki", "Maya", "Alex"}
	return Trip{
		Name:         "Kyoto Weekend",
		Currency:     "JPY",
		Participants: append([]string(nil), all...),
		Expenses: []Expense{
			{
				ID:           "exp-1",
				Description:  "Machiya Guesthouse (2 nights)",
				Amount:       48000,
				Category:     CategoryLodging,
				Payer:        "Ken",
				SplitMode:    SplitEqual,
				Participants: append([]string(nil), all...),
			},
			{
				ID:           "exp-2",
				Description:  "Shinkansen & ICOCA Transit",
				Amount:       22400,
				Category:     CategoryTransit,
				Payer:        "Yuki",
				SplitMode:    SplitEqual,
				Participants: append([]string(nil), all...),
			},
			{
				ID:           "exp-3",
				Description:  "Pontocho Kaiseki Dinner",
				Amount:       19600,
				Category:     CategoryFood,
				Payer:        "Maya",
				SplitMode:    SplitEqual,
				Participants: append([]string(nil), all...),
			},
			{
				ID:           "exp-4",
				Description:  "Kiyomizu-dera & Fushimi Inari Tickets",
				Amount:       6000,
				Category:     CategoryTickets,
				Payer:        "Alex",
				SplitMode:    SplitEqual,
				Participants: append([]string(nil), all...),
			},
			{
				ID:           "exp-5",
				Description:  "Nishiki Market Street Food & Matcha",
				Amount:       7200,
				Category:     CategoryFood,
				Payer:        "Ken",
				SplitMode:    SplitEqual,
				Participants: append([]string(nil), all...),
			},
			{
				ID:          "exp-6",
				Description: "Arashiyama Tea House & River Boat",
				Amount:      9000,
				Category:    CategoryOther,
				Payer:       "Yuki",
				SplitMode:   SplitCustom,
				CustomShares: map[string]int64{
					"Yuki": 3000,
					"Maya": 3000,
					"Alex": 3000,
				},
			},
		},
		NextID: 7,
	}
}

// ExpenseShares returns the exact integer JPY share per participant for an expense.
// The sum of returned shares always equals e.Amount when e is valid.
func ExpenseShares(e Expense) map[string]int64 {
	shares := make(map[string]int64)
	if e.Amount <= 0 {
		return shares
	}
	if e.SplitMode == SplitCustom {
		for name, amt := range e.CustomShares {
			if amt > 0 {
				shares[name] = amt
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
	for i, name := range e.Participants {
		s := base
		if int64(i) < rem {
			s++
		}
		shares[name] = s
	}
	return shares
}

func (e Expense) SplitParticipantCount() int {
	if e.SplitMode == SplitCustom {
		count := 0
		for _, amt := range e.CustomShares {
			if amt > 0 {
				count++
			}
		}
		return count
	}
	return len(e.Participants)
}

func (t Trip) TotalSpent() int64 {
	var total int64
	for _, e := range t.Expenses {
		total += e.Amount
	}
	return total
}

func ComputeBalances(trip Trip) []PersonBalance {
	idx := make(map[string]int, len(trip.Participants))
	balances := make([]PersonBalance, len(trip.Participants))
	for i, name := range trip.Participants {
		idx[name] = i
		balances[i] = PersonBalance{Name: name}
	}

	for _, e := range trip.Expenses {
		involved := make(map[string]bool)
		if pi, ok := idx[e.Payer]; ok {
			balances[pi].Paid += e.Amount
			involved[e.Payer] = true
		}
		shares := ExpenseShares(e)
		for name, share := range shares {
			if si, ok := idx[name]; ok {
				balances[si].FairShare += share
				if share > 0 {
					involved[name] = true
				}
			}
		}
		if e.SplitMode == SplitEqual {
			for _, name := range e.Participants {
				involved[name] = true
			}
		}
		for name := range involved {
			if ii, ok := idx[name]; ok {
				balances[ii].ExpenseCount++
			}
		}
	}

	for i := range balances {
		balances[i].Net = balances[i].Paid - balances[i].FairShare
	}
	return balances
}

// ComputeSettlement computes the minimum number of transfers required to settle
// all non-zero balances. For <= 14 active participants it solves the exact
// maximum zero-sum subset partition via bitmask DP so transfer count is provably
// minimal; for larger groups it falls back to deterministic greedy matching.
func ComputeSettlement(balances []PersonBalance) []Transfer {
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
	if len(active) < 2 {
		return nil
	}

	var transfers []Transfer
	if len(active) <= 14 {
		n := len(active)
		full := (1 << n) - 1
		sums := make([]int64, 1<<n)
		for mask := 1; mask <= full; mask++ {
			lsb := mask & -mask
			bit := 0
			for (1 << bit) < lsb {
				bit++
			}
			sums[mask] = sums[mask^lsb] + active[bit].net
		}

		// dp[mask] = max number of disjoint non-empty zero-sum subsets covering mask.
		// Only meaningful when sums[mask] == 0.
		dp := make([]int, 1<<n)
		choice := make([]int, 1<<n)
		for mask := 1; mask <= full; mask++ {
			if sums[mask] != 0 {
				continue
			}
			dp[mask] = 1
			choice[mask] = mask
			// Enumerate proper non-empty submasks of mask that contain the lowest set bit
			// to avoid checking symmetric splits twice.
			lsb := mask & -mask
			for sub := (mask - 1) & mask; sub > 0; sub = (sub - 1) & mask {
				if sub&lsb == 0 {
					continue
				}
				if sums[sub] == 0 {
					rem := mask ^ sub
					if dp[rem] > 0 && 1+dp[rem] > dp[mask] {
						dp[mask] = 1 + dp[rem]
						choice[mask] = sub
					}
				}
			}
		}

		if dp[full] > 0 {
			mask := full
			for mask > 0 {
				sub := choice[mask]
				var group []PersonBalance
				for i := 0; i < n; i++ {
					if sub&(1<<i) != 0 {
						group = append(group, PersonBalance{Name: active[i].name, Net: active[i].net})
					}
				}
				transfers = append(transfers, settleGroupGreedy(group)...)
				mask ^= sub
			}
		} else {
			transfers = settleGroupGreedy(balances)
		}
	} else {
		transfers = settleGroupGreedy(balances)
	}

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

func settleGroupGreedy(balances []PersonBalance) []Transfer {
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

	sortEntries := func(list []entry) {
		sort.Slice(list, func(i, j int) bool {
			if list[i].amount != list[j].amount {
				return list[i].amount > list[j].amount
			}
			return list[i].name < list[j].name
		})
	}

	var transfers []Transfer
	for len(debtors) > 0 && len(creditors) > 0 {
		sortEntries(debtors)
		sortEntries(creditors)
		pay := debtors[0].amount
		if creditors[0].amount < pay {
			pay = creditors[0].amount
		}
		if pay > 0 {
			transfers = append(transfers, Transfer{
				From:   debtors[0].name,
				To:     creditors[0].name,
				Amount: pay,
			})
		}
		debtors[0].amount -= pay
		creditors[0].amount -= pay
		if debtors[0].amount == 0 {
			debtors = debtors[1:]
		}
		if creditors[0].amount == 0 {
			creditors = creditors[1:]
		}
	}
	return transfers
}

func FormatJPY(amount int64) string {
	neg := amount < 0
	var u uint64
	if neg {
		if amount == math.MinInt64 {
			u = uint64(math.MaxInt64) + 1
		} else {
			u = uint64(-amount)
		}
	} else {
		u = uint64(amount)
	}
	s := fmt.Sprintf("%d", u)
	n := len(s)
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	b.WriteString("¥")
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func FormatSignedJPY(amount int64) string {
	if amount > 0 {
		return "+" + FormatJPY(amount)
	}
	return FormatJPY(amount)
}

func FormatSettlementSummary(trip Trip, balances []PersonBalance, transfers []Transfer) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s — Settlement Summary (%s)\n", trip.Name, trip.Currency)
	fmt.Fprintf(&b, "Total spent: %s across %d expenses (%d people)\n\n",
		FormatJPY(trip.TotalSpent()), len(trip.Expenses), len(trip.Participants))

	b.WriteString("Balances:\n")
	for _, bal := range balances {
		fmt.Fprintf(&b, "  %-10s  Paid %9s  |  Share %9s  |  Net %10s\n",
			bal.Name, FormatJPY(bal.Paid), FormatJPY(bal.FairShare), FormatSignedJPY(bal.Net))
	}

	b.WriteString("\nMinimum Transfers:\n")
	if len(transfers) == 0 {
		b.WriteString("  Everyone is settled up!\n")
	} else {
		for _, tr := range transfers {
			fmt.Fprintf(&b, "  %s -> %s: %s\n", tr.From, tr.To, FormatJPY(tr.Amount))
		}
	}
	return b.String()
}

func DefaultDataPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return "splittrip.json"
	}
	return filepath.Join(dir, "splittrip", "trip.json")
}

func LoadOrSeedTrip(path string) (Trip, error) {
	if path == "" {
		return SeededKyotoTrip(), nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			trip := SeededKyotoTrip()
			_ = SaveTrip(path, trip)
			return trip, nil
		}
		return SeededKyotoTrip(), err
	}
	var trip Trip
	if err := json.Unmarshal(data, &trip); err != nil {
		return SeededKyotoTrip(), err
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
	return trip, nil
}

func SaveTrip(path string, trip Trip) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(trip, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
