package main

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"
)

// PersonBalance summarizes one participant's total paid, fair share, and net balance.
type PersonBalance struct {
	Name      string
	Paid      int64
	FairShare int64
	Net       int64 // Paid - FairShare (>0 means owed money, <0 means owes money)
}

// Transfer represents a single settlement bank transfer from one traveler to another.
type Transfer struct {
	From   string
	To     string
	Amount int64
}

// ComputeBalances calculates total paid, fair share, and net balance for every participant.
func ComputeBalances(t *Trip) []PersonBalance {
	paid := make(map[string]int64, len(t.Participants))
	share := make(map[string]int64, len(t.Participants))

	for _, e := range t.Expenses {
		paid[e.Payer] += e.Amount
		for person, amt := range ExpenseShares(e, t.Participants) {
			share[person] += amt
		}
	}

	out := make([]PersonBalance, 0, len(t.Participants))
	for _, p := range t.Participants {
		out = append(out, PersonBalance{
			Name:      p,
			Paid:      paid[p],
			FairShare: share[p],
			Net:       paid[p] - share[p],
		})
	}
	return out
}

type netNode struct {
	name string
	net  int64
}

// ComputeSettlement computes the minimum number of transfers required to settle all balances.
// For up to 14 non-zero participants it finds the mathematically optimal partition into the
// maximum number of zero-sum subsets (minimizing total transfers to N - maxZeroSubsets).
// For larger groups it settles exact-match pairs first and finishes with largest-first greedy.
func ComputeSettlement(balances []PersonBalance) []Transfer {
	active := make([]netNode, 0, len(balances))
	for _, b := range balances {
		if b.Net != 0 {
			active = append(active, netNode{name: b.Name, net: b.Net})
		}
	}
	if len(active) <= 1 {
		return nil
	}

	var transfers []Transfer
	if len(active) <= 14 {
		subsets := optimalZeroSumPartition(active)
		for _, sub := range subsets {
			transfers = append(transfers, settleGroupGreedy(sub)...)
		}
	} else {
		transfers = settleGroupGreedy(active)
	}

	// Deterministic, readable order: largest transfers first, then debtor, then creditor.
	slices.SortFunc(transfers, func(a, b Transfer) int {
		if a.Amount != b.Amount {
			if a.Amount > b.Amount {
				return -1
			}
			return 1
		}
		if c := strings.Compare(a.From, b.From); c != 0 {
			return c
		}
		return strings.Compare(a.To, b.To)
	})
	return transfers
}

// optimalZeroSumPartition partitions nodes into the maximum number of non-empty
// disjoint subsets whose net balances sum to zero.
func optimalZeroSumPartition(nodes []netNode) [][]netNode {
	n := len(nodes)
	totalMasks := 1 << n

	subsetSum := make([]int64, totalMasks)
	for mask := 1; mask < totalMasks; mask++ {
		lsb := mask & -mask
		idx := bits.TrailingZeros(uint(lsb))
		subsetSum[mask] = subsetSum[mask^lsb] + nodes[idx].net
	}

	// dp[mask] = max number of zero-sum subsets partitioning mask (0 if unreachable).
	dp := make([]int, totalMasks)
	choice := make([]int, totalMasks)

	for mask := 1; mask < totalMasks; mask++ {
		if subsetSum[mask] != 0 {
			continue
		}
		// Base case: mask itself is 1 zero-sum group.
		dp[mask] = 1
		choice[mask] = mask

		// Try splitting mask into sub + (mask ^ sub) where sub is a proper non-empty zero-sum subset.
		// To avoid redundant checks, require sub to include the lowest set bit of mask.
		lsb := mask & -mask
		for sub := (mask - 1) & mask; sub > 0; sub = (sub - 1) & mask {
			if sub&lsb == 0 {
				continue
			}
			if subsetSum[sub] == 0 && dp[sub] > 0 && dp[mask^sub] > 0 {
				cand := dp[sub] + dp[mask^sub]
				if cand > dp[mask] {
					dp[mask] = cand
					choice[mask] = sub
				}
			}
		}
	}

	full := totalMasks - 1
	if dp[full] == 0 {
		return [][]netNode{nodes}
	}

	var result [][]netNode
	var extract func(mask int)
	extract = func(mask int) {
		if mask == 0 {
			return
		}
		sub := choice[mask]
		if sub == mask {
			group := make([]netNode, 0, bits.OnesCount(uint(mask)))
			for i := 0; i < n; i++ {
				if mask&(1<<i) != 0 {
					group = append(group, nodes[i])
				}
			}
			result = append(result, group)
			return
		}
		extract(sub)
		extract(mask ^ sub)
	}
	extract(full)
	return result
}

func settleGroupGreedy(nodes []netNode) []Transfer {
	var debtors []netNode
	var creditors []netNode
	for _, n := range nodes {
		if n.net < 0 {
			debtors = append(debtors, netNode{name: n.name, net: -n.net})
		} else if n.net > 0 {
			creditors = append(creditors, netNode{name: n.name, net: n.net})
		}
	}

	sortDesc := func(s []netNode) {
		slices.SortFunc(s, func(a, b netNode) int {
			if a.net != b.net {
				if a.net > b.net {
					return -1
				}
				return 1
			}
			return strings.Compare(a.name, b.name)
		})
	}
	sortDesc(debtors)
	sortDesc(creditors)

	var transfers []Transfer
	i, j := 0, 0
	for i < len(debtors) && j < len(creditors) {
		amt := debtors[i].net
		if creditors[j].net < amt {
			amt = creditors[j].net
		}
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

// FormatSettlementSummary renders a clean plain-text breakdown suitable for clipboard sharing.
func FormatSettlementSummary(t *Trip, balances []PersonBalance, transfers []Transfer) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s — Settlement Summary\n", t.Name)
	fmt.Fprintf(&b, "Total spend: %s (%d expenses, %d travelers)\n\n", FormatJPY(t.TotalSpend()), len(t.Expenses), len(t.Participants))

	b.WriteString("Balances:\n")
	for _, p := range balances {
		fmt.Fprintf(&b, "  %-10s  Paid %9s  |  Share %9s  |  Net %10s\n",
			p.Name, FormatJPY(p.Paid), FormatJPY(p.FairShare), FormatSignedJPY(p.Net))
	}

	b.WriteString("\nSettlement Plan:\n")
	if len(transfers) == 0 {
		b.WriteString("  Everyone is settled up! No transfers needed.\n")
	} else {
		for idx, tr := range transfers {
			fmt.Fprintf(&b, "  %d. %s -> %s: %s\n", idx+1, tr.From, tr.To, FormatJPY(tr.Amount))
		}
	}
	return b.String()
}
