use crate::models::{
    AppSnapshot, Expense, ExpenseInput, ExpenseView, Participant, ParticipantSummary,
    PersonBalance, SplitMode, Transfer, TripData,
};
use std::collections::{BTreeMap, HashMap, HashSet};

pub fn validate_participant_name(
    raw_name: &str,
    existing: &[Participant],
) -> Result<String, String> {
    let trimmed = raw_name.trim();
    if trimmed.is_empty() {
        return Err("Participant name cannot be empty.".to_string());
    }
    if trimmed.chars().count() > 36 {
        return Err("Participant name must be 36 characters or fewer.".to_string());
    }
    let lower = trimmed.to_lowercase();
    if existing.iter().any(|p| p.name.to_lowercase() == lower) {
        return Err(format!("'{}' is already in this trip.", trimmed));
    }
    Ok(trimmed.to_string())
}

pub fn participant_expense_count(participant_id: &str, expenses: &[Expense]) -> usize {
    expenses
        .iter()
        .filter(|exp| {
            if exp.payer_id == participant_id {
                return true;
            }
            match &exp.split {
                SplitMode::Equal { participants } => participants.iter().any(|id| id == participant_id),
                SplitMode::Custom { shares } => shares.get(participant_id).copied().unwrap_or(0) > 0,
            }
        })
        .count()
}

pub fn validate_and_build_expense(
    input: ExpenseInput,
    id: String,
    participants: &[Participant],
    fallback_date: &str,
) -> Result<Expense, String> {
    let description = input.description.trim().to_string();
    if description.is_empty() {
        return Err("Description cannot be empty.".to_string());
    }
    if description.chars().count() > 120 {
        return Err("Description must be 120 characters or fewer.".to_string());
    }
    if input.amount <= 0 {
        return Err("Amount must be a positive number.".to_string());
    }
    if input.amount > 1_000_000_000 {
        return Err("Amount exceeds maximum allowed value.".to_string());
    }

    let valid_ids: HashSet<&str> = participants.iter().map(|p| p.id.as_str()).collect();
    if !valid_ids.contains(input.payer_id.as_str()) {
        return Err("Selected payer does not exist in this trip.".to_string());
    }

    let normalized_split = match input.split {
        SplitMode::Equal { participants: ids } => {
            let selected_set: HashSet<&str> = ids.iter().map(String::as_str).collect();
            let mut ordered: Vec<String> = Vec::new();
            for p in participants {
                if selected_set.contains(p.id.as_str()) {
                    ordered.push(p.id.clone());
                }
            }
            if ordered.is_empty() {
                return Err("Select at least one participant for an equal split.".to_string());
            }
            SplitMode::Equal {
                participants: ordered,
            }
        }
        SplitMode::Custom { shares } => {
            let mut cleaned = BTreeMap::new();
            let mut total: i64 = 0;
            for (pid, val) in shares {
                if !valid_ids.contains(pid.as_str()) {
                    return Err("Custom split references an unknown participant.".to_string());
                }
                if val < 0 {
                    return Err("Custom shares cannot be negative.".to_string());
                }
                if val > 0 {
                    total = total
                        .checked_add(val)
                        .ok_or_else(|| "Custom share total overflowed.".to_string())?;
                    cleaned.insert(pid, val);
                }
            }
            if cleaned.is_empty() {
                return Err("Assign at least one positive share for a custom split.".to_string());
            }
            if total != input.amount {
                let diff = input.amount - total;
                return Err(format!(
                    "Custom shares must sum to {} (difference: {}).",
                    format_jpy(input.amount),
                    format_signed_jpy(diff)
                ));
            }
            SplitMode::Custom { shares: cleaned }
        }
    };

    let created_at = input
        .created_at
        .map(|s| s.trim().to_string())
        .filter(|s| !s.is_empty())
        .unwrap_or_else(|| fallback_date.to_string());

    Ok(Expense {
        id,
        description,
        amount: input.amount,
        category: input.category,
        payer_id: input.payer_id,
        split: normalized_split,
        created_at,
    })
}

pub fn compute_expense_shares(
    expense: &Expense,
    participant_order: &[String],
) -> BTreeMap<String, i64> {
    let mut result = BTreeMap::new();
    match &expense.split {
        SplitMode::Equal { participants } => {
            let selected: HashSet<&str> = participants.iter().map(String::as_str).collect();
            let ordered: Vec<&String> = participant_order
                .iter()
                .filter(|id| selected.contains(id.as_str()))
                .collect();
            if ordered.is_empty() {
                return result;
            }
            let count = ordered.len() as i64;
            let base = expense.amount / count;
            let rem = expense.amount % count;
            for (idx, pid) in ordered.into_iter().enumerate() {
                let extra = if (idx as i64) < rem { 1 } else { 0 };
                result.insert(pid.clone(), base + extra);
            }
        }
        SplitMode::Custom { shares } => {
            for (pid, &val) in shares {
                if val > 0 {
                    result.insert(pid.clone(), val);
                }
            }
        }
    }
    result
}

pub fn compute_balances(data: &TripData) -> Vec<PersonBalance> {
    let participant_order: Vec<String> = data.participants.iter().map(|p| p.id.clone()).collect();
    let mut paid: HashMap<&str, i64> = HashMap::new();
    let mut fair_share: HashMap<&str, i64> = HashMap::new();

    for exp in &data.expenses {
        *paid.entry(exp.payer_id.as_str()).or_insert(0) += exp.amount;
        let shares = compute_expense_shares(exp, &participant_order);
        for (pid, share) in shares {
            if let Some(p) = data.participants.iter().find(|p| p.id == pid) {
                *fair_share.entry(p.id.as_str()).or_insert(0) += share;
            }
        }
    }

    data.participants
        .iter()
        .map(|p| {
            let total_paid = paid.get(p.id.as_str()).copied().unwrap_or(0);
            let share = fair_share.get(p.id.as_str()).copied().unwrap_or(0);
            PersonBalance {
                participant_id: p.id.clone(),
                name: p.name.clone(),
                total_paid,
                fair_share: share,
                net_balance: total_paid - share,
            }
        })
        .collect()
}

/// Computes the minimum number of transfers needed to settle all net balances.
/// Uses exact zero-sum subset decomposition DP for up to 12 non-zero participants
/// (provably minimum number of transfers), with greedy fallback for larger groups.
pub fn compute_minimum_transfers(balances: &[PersonBalance]) -> Vec<Transfer> {
    let nonzero: Vec<&PersonBalance> = balances.iter().filter(|b| b.net_balance != 0).collect();
    let m = nonzero.len();
    if m == 0 {
        return Vec::new();
    }

    let mut transfers = if m <= 12 {
        let total_masks = 1usize << m;
        let mut mask_sum = vec![0i64; total_masks];
        for mask in 1..total_masks {
            let lsb = mask & mask.wrapping_neg();
            let bit = lsb.trailing_zeros() as usize;
            mask_sum[mask] = mask_sum[mask ^ lsb] + nonzero[bit].net_balance;
        }

        let mut dp = vec![0u8; total_masks];
        let mut split_choice = vec![0usize; total_masks];

        for mask in 1..total_masks {
            if mask_sum[mask] != 0 {
                continue;
            }
            dp[mask] = 1;
            split_choice[mask] = mask;

            let mut sub = (mask - 1) & mask;
            while sub > 0 {
                if mask_sum[sub] == 0 {
                    let other = mask ^ sub;
                    let candidate = dp[sub].saturating_add(dp[other]);
                    if candidate > dp[mask] {
                        dp[mask] = candidate;
                        split_choice[mask] = sub;
                    }
                }
                sub = (sub - 1) & mask;
            }
        }

        let mut groups: Vec<Vec<&PersonBalance>> = Vec::new();
        let mut stack = vec![total_masks - 1];
        while let Some(mask) = stack.pop() {
            if mask == 0 {
                continue;
            }
            let chosen = split_choice[mask];
            if chosen == mask || chosen == 0 {
                let mut group = Vec::new();
                for (i, &person) in nonzero.iter().enumerate() {
                    if (mask & (1 << i)) != 0 {
                        group.push(person);
                    }
                }
                groups.push(group);
            } else {
                stack.push(chosen);
                stack.push(mask ^ chosen);
            }
        }

        let mut out = Vec::new();
        for group in groups {
            out.extend(settle_group_greedy(&group));
        }
        out
    } else {
        settle_group_greedy(&nonzero)
    };

    transfers.sort_by(|a, b| {
        b.amount
            .cmp(&a.amount)
            .then_with(|| a.from_name.cmp(&b.from_name))
            .then_with(|| a.to_name.cmp(&b.to_name))
    });
    transfers
}

fn settle_group_greedy(group: &[&PersonBalance]) -> Vec<Transfer> {
    let mut debtors: Vec<(&PersonBalance, i64)> = group
        .iter()
        .filter(|b| b.net_balance < 0)
        .map(|&b| (b, -b.net_balance))
        .collect();
    let mut creditors: Vec<(&PersonBalance, i64)> = group
        .iter()
        .filter(|b| b.net_balance > 0)
        .map(|&b| (b, b.net_balance))
        .collect();

    debtors.sort_by(|a, b| b.1.cmp(&a.1).then_with(|| a.0.name.cmp(&b.0.name)));
    creditors.sort_by(|a, b| b.1.cmp(&a.1).then_with(|| a.0.name.cmp(&b.0.name)));

    let mut transfers = Vec::new();
    let mut d = 0;
    let mut c = 0;

    while d < debtors.len() && c < creditors.len() {
        let amount = debtors[d].1.min(creditors[c].1);
        if amount > 0 {
            transfers.push(Transfer {
                from_id: debtors[d].0.participant_id.clone(),
                from_name: debtors[d].0.name.clone(),
                to_id: creditors[c].0.participant_id.clone(),
                to_name: creditors[c].0.name.clone(),
                amount,
            });
            debtors[d].1 -= amount;
            creditors[c].1 -= amount;
        }
        if debtors[d].1 == 0 {
            d += 1;
        }
        if creditors[c].1 == 0 {
            c += 1;
        }
    }

    transfers
}

pub fn format_jpy(amount: i64) -> String {
    let negative = amount < 0;
    let digits = amount.unsigned_abs().to_string();
    let mut grouped = String::with_capacity(digits.len() + digits.len() / 3);
    for (idx, ch) in digits.chars().rev().enumerate() {
        if idx > 0 && idx % 3 == 0 {
            grouped.push(',');
        }
        grouped.push(ch);
    }
    let formatted: String = grouped.chars().rev().collect();
    if negative {
        format!("-¥{}", formatted)
    } else {
        format!("¥{}", formatted)
    }
}

pub fn format_signed_jpy(amount: i64) -> String {
    if amount > 0 {
        format!("+{}", format_jpy(amount))
    } else {
        format_jpy(amount)
    }
}

pub fn format_settlement_summary(
    trip_name: &str,
    total_spent: i64,
    balances: &[PersonBalance],
    transfers: &[Transfer],
) -> String {
    let mut lines = Vec::new();
    lines.push(format!("{} — Settlement Summary", trip_name));
    lines.push(format!("Total Spent: {}", format_jpy(total_spent)));
    lines.push(String::new());
    lines.push("Balances:".to_string());
    for b in balances {
        lines.push(format!(
            "  • {}: Paid {} | Share {} | Net {}",
            b.name,
            format_jpy(b.total_paid),
            format_jpy(b.fair_share),
            format_signed_jpy(b.net_balance)
        ));
    }
    lines.push(String::new());
    if transfers.is_empty() {
        lines.push("Settlement Plan: Everyone is settled up! (0 transfers)".to_string());
    } else {
        let label = if transfers.len() == 1 {
            "transfer"
        } else {
            "transfers"
        };
        lines.push(format!(
            "Minimum Settlement Plan ({} {}):",
            transfers.len(),
            label
        ));
        for t in transfers {
            lines.push(format!(
                "  • {} → {}: {}",
                t.from_name,
                t.to_name,
                format_jpy(t.amount)
            ));
        }
    }
    lines.join("\n")
}

pub fn build_snapshot(data: &TripData, data_path: &str) -> AppSnapshot {
    let participant_order: Vec<String> = data.participants.iter().map(|p| p.id.clone()).collect();
    let name_map: HashMap<&str, &str> = data
        .participants
        .iter()
        .map(|p| (p.id.as_str(), p.name.as_str()))
        .collect();

    let participants = data
        .participants
        .iter()
        .map(|p| {
            let count = participant_expense_count(&p.id, &data.expenses);
            ParticipantSummary {
                id: p.id.clone(),
                name: p.name.clone(),
                expense_count: count,
                can_remove: count == 0,
            }
        })
        .collect();

    let expenses = data
        .expenses
        .iter()
        .map(|exp| ExpenseView {
            id: exp.id.clone(),
            description: exp.description.clone(),
            amount: exp.amount,
            category: exp.category,
            payer_id: exp.payer_id.clone(),
            payer_name: name_map
                .get(exp.payer_id.as_str())
                .copied()
                .unwrap_or("Unknown")
                .to_string(),
            split: exp.split.clone(),
            resolved_shares: compute_expense_shares(exp, &participant_order),
            created_at: exp.created_at.clone(),
        })
        .collect();

    let total_spent: i64 = data.expenses.iter().map(|e| e.amount).sum();
    let balances = compute_balances(data);
    let transfers = compute_minimum_transfers(&balances);
    let settlement_text =
        format_settlement_summary(&data.trip_name, total_spent, &balances, &transfers);

    AppSnapshot {
        trip_name: data.trip_name.clone(),
        currency: data.currency.clone(),
        theme: data.theme,
        participants,
        expenses,
        total_spent,
        balances,
        transfers,
        settlement_text,
        data_path: data_path.to_string(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::models::Category;
    use crate::seed::seeded_trip;

    #[test]
    fn seeded_trip_math_is_exact() {
        let trip = seeded_trip();
        let snap = build_snapshot(&trip, "/tmp/test.json");

        assert_eq!(snap.total_spent, 149_000);
        assert_eq!(snap.participants.len(), 4);
        assert_eq!(snap.expenses.len(), 6);

        let net_sum: i64 = snap.balances.iter().map(|b| b.net_balance).sum();
        assert_eq!(net_sum, 0);

        let ken = snap.balances.iter().find(|b| b.name == "Ken").unwrap();
        let yuki = snap.balances.iter().find(|b| b.name == "Yuki").unwrap();
        let maya = snap.balances.iter().find(|b| b.name == "Maya").unwrap();
        let alex = snap.balances.iter().find(|b| b.name == "Alex").unwrap();

        assert_eq!((ken.total_paid, ken.fair_share, ken.net_balance), (74_400, 37_800, 36_600));
        assert_eq!((yuki.total_paid, yuki.fair_share, yuki.net_balance), (56_000, 38_200, 17_800));
        assert_eq!((maya.total_paid, maya.fair_share, maya.net_balance), (12_000, 35_400, -23_400));
        assert_eq!((alex.total_paid, alex.fair_share, alex.net_balance), (6_600, 37_600, -31_000));

        assert_eq!(snap.transfers.len(), 3);
        assert_transfers_zero_balances(&snap.balances, &snap.transfers);
    }

    #[test]
    fn equal_split_distributes_remainder_without_drift() {
        let exp = Expense {
            id: "e1".to_string(),
            description: "Coffee".to_string(),
            amount: 1_000,
            category: Category::Food,
            payer_id: "p1".to_string(),
            split: SplitMode::Equal {
                participants: vec!["p1".into(), "p2".into(), "p3".into()],
            },
            created_at: "Today".into(),
        };
        let order = vec!["p1".into(), "p2".into(), "p3".into()];
        let shares = compute_expense_shares(&exp, &order);
        assert_eq!(shares.get("p1"), Some(&334));
        assert_eq!(shares.get("p2"), Some(&333));
        assert_eq!(shares.get("p3"), Some(&333));
        assert_eq!(shares.values().sum::<i64>(), 1_000);
    }

    #[test]
    fn optimal_solver_beats_naive_greedy_on_subset_partition() {
        // Creditors: A(+300), B(+300), C(+400); Debtors: D(-500), E(-500)
        // Wait: better adversarial case where greedy takes 4 transfers but optimal is 3:
        // A(+10), B(+6), C(-7), D(-6), E(-3) -> {B(+6), D(-6)} (1) + {A(+10), C(-7), E(-3)} (2) = 3 transfers.
        // Another classic case: A(+700), B(+500), C(-600), D(-400), E(-200):
        // Naive greedy matches A(+700) with C(-600) -> A(+100), then B(+500) with D(-400) -> B(+100),
        // then A(+100) & B(+100) with E(-200) => 4 transfers!
        // Optimal partition: {B(+500), D(-400)... no: {A(+700), C(-600)...}}
        // Consider: A(+600), B(+400), C(-600), D(-200), E(-200):
        // Optimal: {A(+600), C(-600)} (1) + {B(+400), D(-200), E(-200)} (2) = 3 transfers.
        // Consider: A(+1000), B(+500), C(-700), D(-500), E(-300):
        // Naive greedy matches A(+1000) with C(-700) -> A(+300), B(+500) with D(-500) -> 0, A(+300) with E(-300) -> 3.
        // True greedy-beating case:
        // Creditors: A(+1200), B(+600); Debtors: C(-800), D(-600), E(-400)
        // Greedy: C(-800)->A(+1200) leaving A(+400); D(-600)->B(+600) leaving 0; E(-400)->A(+400) => 3 transfers.
        // Classic greedy-beating case:
        // Creditors: A(+10), B(+7), C(+3) -> sum 20
        // Debtors:   D(-9), E(-6), F(-5) -> sum -20
        // Notice exact 2-subsets: {B(+7) + C(+3) = 10}? No:
        // {A(+10), D(-9)...} Wait: {B(+7), C(+3), ...} -> {A(+10) -5 -5}?
        // Let's use: A(+900), B(+600), C(+500), D(-1100), E(-600), F(-300)
        // Optimal partitions: {B(+600), E(-600)} (1) + {A(+900), C(+500), D(-1100), F(-300)} (3) = 4 transfers.
        // Even cleaner: A(+1000), B(+400), C(-600), D(-400), E(-400) -> {B(+400), D(-400)} (1) + {A(+1000), C(-600), E(-400)} (2) = 3 transfers!
        // Whereas greedy: C(-600)->A(+1000) leaves A(+400), D(-400)->B(+400) leaves 0, E(-400)->A(+400) = 3.
        // Real greedy-beating case (6 people, 3 pairs -> 3 transfers vs greedy 4):
        // Creditors: A(+10), B(+8), C(+4)
        // Debtors:   D(-9), E(-8), F(-5)
        // Wait: {B(+8), E(-8)} (1), {A(+10), D(-9), ...} not pair.
        // Guaranteed greedy-beating:
        // Creditors: A(+7), B(+6), C(+5)  (sum 18)
        // Debtors:   D(-9), E(-6), F(-3)  (sum -18) -> {B(+6), E(-6)} (1) + {A(+7), C(+5), D(-9), F(-3)} (3) = 4.
        // Wait: A(+9), B(+5), C(+4) vs D(-7), E(-6), F(-5):
        // Optimal: {B(+5), F(-5)} (1) + {A(+9), C(+4), D(-7), E(-6)} (3) = 4 transfers.
        // Greedy: D(-7)->A(+9) leaves A(+2); E(-6)->B(+5) leaves E(-1); F(-5)->C(+4) leaves F(-1);
        // E(-1)->A(+2) leaves A(+1); F(-1)->A(+1) => 5 transfers!!
        let balances = vec![
            PersonBalance { participant_id: "a".into(), name: "A".into(), total_paid: 900, fair_share: 0, net_balance: 900 },
            PersonBalance { participant_id: "b".into(), name: "B".into(), total_paid: 500, fair_share: 0, net_balance: 500 },
            PersonBalance { participant_id: "c".into(), name: "C".into(), total_paid: 400, fair_share: 0, net_balance: 400 },
            PersonBalance { participant_id: "d".into(), name: "D".into(), total_paid: 0, fair_share: 700, net_balance: -700 },
            PersonBalance { participant_id: "e".into(), name: "E".into(), total_paid: 0, fair_share: 600, net_balance: -600 },
            PersonBalance { participant_id: "f".into(), name: "F".into(), total_paid: 0, fair_share: 500, net_balance: -500 },
        ];
        let transfers = compute_minimum_transfers(&balances);
        assert_eq!(transfers.len(), 4);
        assert_transfers_zero_balances(&balances, &transfers);
    }

    #[test]
    fn validation_catches_bad_inputs() {
        let trip = seeded_trip();
        assert!(validate_participant_name("   ", &trip.participants).is_err());
        assert!(validate_participant_name("ken", &trip.participants).is_err());
        assert_eq!(
            validate_participant_name("  Sora ", &trip.participants).unwrap(),
            "Sora"
        );

        let bad_custom = ExpenseInput {
            description: "Ramen".into(),
            amount: 2_000,
            category: Category::Food,
            payer_id: "p1".into(),
            split: SplitMode::Custom {
                shares: BTreeMap::from([("p1".into(), 1_000), ("p2".into(), 500)]),
            },
            created_at: None,
        };
        assert!(validate_and_build_expense(bad_custom, "e99".into(), &trip.participants, "Today").is_err());
    }

    #[test]
    fn format_jpy_handles_commas_and_signs() {
        assert_eq!(format_jpy(0), "¥0");
        assert_eq!(format_jpy(149_000), "¥149,000");
        assert_eq!(format_jpy(-31_000), "-¥31,000");
        assert_eq!(format_signed_jpy(36_600), "+¥36,600");
        assert_eq!(format_signed_jpy(0), "¥0");
    }

    fn assert_transfers_zero_balances(balances: &[PersonBalance], transfers: &[Transfer]) {
        let mut net: HashMap<&str, i64> = balances
            .iter()
            .map(|b| (b.participant_id.as_str(), b.net_balance))
            .collect();
        for t in transfers {
            assert!(t.amount > 0);
            *net.get_mut(t.from_id.as_str()).unwrap() += t.amount;
            *net.get_mut(t.to_id.as_str()).unwrap() -= t.amount;
        }
        for (id, remaining) in net {
            assert_eq!(remaining, 0, "Participant {} not settled: {}", id, remaining);
        }
    }
}
