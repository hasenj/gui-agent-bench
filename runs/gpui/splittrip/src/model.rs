use serde::{Deserialize, Serialize};
use std::collections::{BTreeMap, BTreeSet};
use std::fs;
use std::path::{Path, PathBuf};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Serialize, Deserialize)]
pub enum Category {
    Food,
    Transit,
    Lodging,
    Tickets,
    Other,
}

impl Category {
    pub const ALL: [Category; 5] = [
        Category::Food,
        Category::Transit,
        Category::Lodging,
        Category::Tickets,
        Category::Other,
    ];

    pub fn label(self) -> &'static str {
        match self {
            Category::Food => "Food",
            Category::Transit => "Transit",
            Category::Lodging => "Lodging",
            Category::Tickets => "Tickets",
            Category::Other => "Other",
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "mode", content = "data")]
pub enum SplitMode {
    Equal(Vec<String>),
    Custom(BTreeMap<String, i64>),
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Expense {
    pub id: u64,
    pub description: String,
    pub amount: i64,
    pub category: Category,
    pub payer: String,
    pub split: SplitMode,
}

impl Expense {
    /// Computes exact per-person shares whose sum is guaranteed to equal `self.amount`.
    pub fn shares(&self) -> BTreeMap<String, i64> {
        match &self.split {
            SplitMode::Equal(members) => equal_split_shares(self.amount, members),
            SplitMode::Custom(map) => map.clone(),
        }
    }

    pub fn split_summary(&self) -> String {
        match &self.split {
            SplitMode::Equal(members) => {
                if members.len() == 1 {
                    format!("Only {}", members[0])
                } else {
                    format!("Equal · {}", members.len())
                }
            }
            SplitMode::Custom(map) => {
                let active = map.values().filter(|&&v| v > 0).count();
                format!("Custom · {}", active)
            }
        }
    }

    pub fn involves_participant(&self, name: &str) -> bool {
        if self.payer == name {
            return true;
        }
        match &self.split {
            SplitMode::Equal(members) => members.iter().any(|m| m == name),
            SplitMode::Custom(map) => map.get(name).copied().unwrap_or(0) > 0,
        }
    }
}

/// Divides `amount` equally among `members`, distributing any remainder yen
/// (+1 each to the first `amount % n` members in order) so shares sum to `amount`.
pub fn equal_split_shares(amount: i64, members: &[String]) -> BTreeMap<String, i64> {
    let mut result = BTreeMap::new();
    if members.is_empty() || amount <= 0 {
        return result;
    }
    let count = members.len() as i64;
    let base = amount / count;
    let remainder = (amount % count) as usize;
    for (idx, member) in members.iter().enumerate() {
        let extra = if idx < remainder { 1 } else { 0 };
        *result.entry(member.clone()).or_insert(0) += base + extra;
    }
    result
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PersonBalance {
    pub name: String,
    pub total_paid: i64,
    pub fair_share: i64,
    pub net_balance: i64,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Transfer {
    pub from: String,
    pub to: String,
    pub amount: i64,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct TripData {
    pub title: String,
    pub currency: String,
    pub participants: Vec<String>,
    pub expenses: Vec<Expense>,
    pub next_expense_id: u64,
}

impl TripData {
    /// Realistic seeded "Kyoto Weekend" trip with 4 people and 6 expenses in JPY.
    pub fn seeded_kyoto() -> Self {
        let all = vec![
            "Ken".to_string(),
            "Yuki".to_string(),
            "Maya".to_string(),
            "Alex".to_string(),
        ];

        let mut taxi_custom = BTreeMap::new();
        taxi_custom.insert("Ken".to_string(), 1_200);
        taxi_custom.insert("Yuki".to_string(), 1_000);
        taxi_custom.insert("Maya".to_string(), 1_000);
        taxi_custom.insert("Alex".to_string(), 1_000);

        let expenses = vec![
            Expense {
                id: 1,
                description: "Ryokan stay (2 nights, Gion)".to_string(),
                amount: 48_000,
                category: Category::Lodging,
                payer: "Ken".to_string(),
                split: SplitMode::Equal(all.clone()),
            },
            Expense {
                id: 2,
                description: "Shinkansen round-trip tickets".to_string(),
                amount: 55_200,
                category: Category::Transit,
                payer: "Yuki".to_string(),
                split: SplitMode::Equal(all.clone()),
            },
            Expense {
                id: 3,
                description: "Kaiseki dinner at Pontocho".to_string(),
                amount: 24_000,
                category: Category::Food,
                payer: "Maya".to_string(),
                split: SplitMode::Equal(all.clone()),
            },
            Expense {
                id: 4,
                description: "Kiyomizu-dera & Fushimi Inari entry".to_string(),
                amount: 3_600,
                category: Category::Tickets,
                payer: "Alex".to_string(),
                split: SplitMode::Equal(all.clone()),
            },
            Expense {
                id: 5,
                description: "Matcha sweets & Uji cafe".to_string(),
                amount: 4_800,
                category: Category::Food,
                payer: "Yuki".to_string(),
                split: SplitMode::Equal(vec![
                    "Yuki".to_string(),
                    "Maya".to_string(),
                    "Alex".to_string(),
                ]),
            },
            Expense {
                id: 6,
                description: "Taxi to Arashiyama & luggage locker".to_string(),
                amount: 4_200,
                category: Category::Transit,
                payer: "Ken".to_string(),
                split: SplitMode::Custom(taxi_custom),
            },
        ];

        Self {
            title: "Kyoto Weekend".to_string(),
            currency: "JPY".to_string(),
            participants: all,
            expenses,
            next_expense_id: 7,
        }
    }

    pub fn default_storage_path() -> PathBuf {
        dirs::data_local_dir()
            .unwrap_or_else(|| PathBuf::from("."))
            .join("splittrip")
            .join("trip.json")
    }

    pub fn load_or_seed(path: &Path) -> Self {
        if let Ok(raw) = fs::read_to_string(path)
            && let Ok(parsed) = serde_json::from_str::<TripData>(&raw)
            && !parsed.participants.is_empty()
        {
            return parsed;
        }
        let seeded = Self::seeded_kyoto();
        let _ = seeded.save(path);
        seeded
    }

    pub fn save(&self, path: &Path) -> Result<(), String> {
        if let Some(parent) = path.parent() {
            fs::create_dir_all(parent)
                .map_err(|e| format!("Failed to create save directory: {e}"))?;
        }
        let json = serde_json::to_string_pretty(self)
            .map_err(|e| format!("Failed to serialize trip data: {e}"))?;
        let tmp_path = path.with_extension("json.tmp");
        fs::write(&tmp_path, json).map_err(|e| format!("Failed to write trip file: {e}"))?;
        fs::rename(&tmp_path, path).map_err(|e| format!("Failed to commit trip file: {e}"))?;
        Ok(())
    }

    pub fn total_spend(&self) -> i64 {
        self.expenses.iter().map(|e| e.amount).sum()
    }

    pub fn add_participant(&mut self, raw_name: &str) -> Result<String, String> {
        let name = raw_name.trim();
        if name.is_empty() {
            return Err("Enter a participant name.".to_string());
        }
        if name.chars().count() > 24 {
            return Err("Name must be 24 characters or fewer.".to_string());
        }
        let lower = name.to_lowercase();
        if self
            .participants
            .iter()
            .any(|existing| existing.to_lowercase() == lower)
        {
            return Err(format!("\"{name}\" is already on this trip."));
        }
        let owned = name.to_string();
        self.participants.push(owned.clone());
        Ok(owned)
    }

    pub fn can_remove_participant(&self, name: &str) -> bool {
        self.participants.iter().any(|p| p == name)
            && !self.expenses.iter().any(|e| e.involves_participant(name))
    }

    pub fn remove_participant(&mut self, name: &str) -> Result<(), String> {
        if !self.participants.iter().any(|p| p == name) {
            return Err(format!("Participant \"{name}\" not found."));
        }
        if self.expenses.iter().any(|e| e.involves_participant(name)) {
            return Err(format!(
                "Cannot remove {name} while they are part of an expense."
            ));
        }
        self.participants.retain(|p| p != name);
        Ok(())
    }

    fn validate_expense_inputs(
        &self,
        description: &str,
        amount: i64,
        payer: &str,
        split: &SplitMode,
    ) -> Result<(String, SplitMode), String> {
        let desc = description.trim();
        if desc.is_empty() {
            return Err("Enter an expense description.".to_string());
        }
        if amount <= 0 {
            return Err("Amount must be greater than ¥0.".to_string());
        }
        if !self.participants.iter().any(|p| p == payer) {
            return Err("Select a valid payer.".to_string());
        }

        let valid_set: BTreeSet<&str> = self.participants.iter().map(|s| s.as_str()).collect();
        let normalized_split = match split {
            SplitMode::Equal(members) => {
                let filtered: Vec<String> = self
                    .participants
                    .iter()
                    .filter(|p| members.iter().any(|m| m == *p))
                    .cloned()
                    .collect();
                if filtered.is_empty() {
                    return Err("Select at least one person to split with.".to_string());
                }
                SplitMode::Equal(filtered)
            }
            SplitMode::Custom(map) => {
                let mut clean = BTreeMap::new();
                let mut sum = 0i64;
                for (person, &val) in map {
                    if !valid_set.contains(person.as_str()) {
                        return Err(format!("Unknown participant \"{person}\" in split."));
                    }
                    if val < 0 {
                        return Err(format!("Share for {person} cannot be negative."));
                    }
                    if val > 0 {
                        clean.insert(person.clone(), val);
                        sum = sum
                            .checked_add(val)
                            .ok_or_else(|| "Custom split sum overflowed.".to_string())?;
                    }
                }
                if sum != amount {
                    let diff = amount - sum;
                    if diff > 0 {
                        return Err(format!(
                            "Custom shares are short by {}.",
                            format_jpy(diff)
                        ));
                    } else {
                        return Err(format!(
                            "Custom shares exceed total by {}.",
                            format_jpy(-diff)
                        ));
                    }
                }
                SplitMode::Custom(clean)
            }
        };

        Ok((desc.to_string(), normalized_split))
    }

    pub fn add_expense(
        &mut self,
        description: &str,
        amount: i64,
        category: Category,
        payer: &str,
        split: SplitMode,
    ) -> Result<u64, String> {
        let (desc, clean_split) = self.validate_expense_inputs(description, amount, payer, &split)?;
        let id = self.next_expense_id;
        self.next_expense_id += 1;
        self.expenses.push(Expense {
            id,
            description: desc,
            amount,
            category,
            payer: payer.to_string(),
            split: clean_split,
        });
        Ok(id)
    }

    pub fn update_expense(
        &mut self,
        id: u64,
        description: &str,
        amount: i64,
        category: Category,
        payer: &str,
        split: SplitMode,
    ) -> Result<(), String> {
        let (desc, clean_split) = self.validate_expense_inputs(description, amount, payer, &split)?;
        let Some(existing) = self.expenses.iter_mut().find(|e| e.id == id) else {
            return Err("Expense not found.".to_string());
        };
        existing.description = desc;
        existing.amount = amount;
        existing.category = category;
        existing.payer = payer.to_string();
        existing.split = clean_split;
        Ok(())
    }

    pub fn delete_expense(&mut self, id: u64) -> bool {
        let before = self.expenses.len();
        self.expenses.retain(|e| e.id != id);
        self.expenses.len() != before
    }

    pub fn balances(&self) -> Vec<PersonBalance> {
        let mut paid_map: BTreeMap<&str, i64> = BTreeMap::new();
        let mut share_map: BTreeMap<&str, i64> = BTreeMap::new();

        for expense in &self.expenses {
            *paid_map.entry(expense.payer.as_str()).or_insert(0) += expense.amount;
            for (person, share) in expense.shares() {
                if let Some(p) = self.participants.iter().find(|p| **p == person) {
                    *share_map.entry(p.as_str()).or_insert(0) += share;
                }
            }
        }

        self.participants
            .iter()
            .map(|name| {
                let total_paid = paid_map.get(name.as_str()).copied().unwrap_or(0);
                let fair_share = share_map.get(name.as_str()).copied().unwrap_or(0);
                PersonBalance {
                    name: name.clone(),
                    total_paid,
                    fair_share,
                    net_balance: total_paid - fair_share,
                }
            })
            .collect()
    }

    /// Computes the minimum number of transfers required to settle all balances.
    ///
    /// Uses exact opposite-pair elimination followed by bitmask zero-sum subset
    /// partitioning (optimal for up to 14 non-zero participants) with a greedy
    /// fallback for larger groups.
    pub fn settlements(&self) -> Vec<Transfer> {
        let mut nonzero: Vec<(String, i64)> = self
            .balances()
            .into_iter()
            .filter(|b| b.net_balance != 0)
            .map(|b| (b.name, b.net_balance))
            .collect();

        if nonzero.is_empty() {
            return Vec::new();
        }

        let mut transfers = Vec::new();

        // Step 1: Greedily pair exact opposites (-x, +x) first (always optimal).
        let mut matched = vec![false; nonzero.len()];
        for i in 0..nonzero.len() {
            if matched[i] || nonzero[i].1 >= 0 {
                continue;
            }
            for j in 0..nonzero.len() {
                if !matched[j] && nonzero[j].1 == -nonzero[i].1 {
                    matched[i] = true;
                    matched[j] = true;
                    transfers.push(Transfer {
                        from: nonzero[i].0.clone(),
                        to: nonzero[j].0.clone(),
                        amount: nonzero[j].1,
                    });
                    break;
                }
            }
        }

        let remaining: Vec<(String, i64)> = nonzero
            .drain(..)
            .enumerate()
            .filter_map(|(idx, item)| (!matched[idx]).then_some(item))
            .collect();

        if remaining.is_empty() {
            sort_transfers(&mut transfers);
            return transfers;
        }

        // Step 2: Optimal zero-sum subset partition DP for <= 14 remaining people.
        if remaining.len() <= 14 {
            let subsets = partition_max_zero_sum_subsets(&remaining);
            for subset in subsets {
                settle_greedy(&subset, &mut transfers);
            }
        } else {
            settle_greedy(&remaining, &mut transfers);
        }

        sort_transfers(&mut transfers);
        transfers
    }

    pub fn settlement_summary_text(&self) -> String {
        let balances = self.balances();
        let transfers = self.settlements();
        let mut out = String::new();
        out.push_str(&format!(
            "{} — Settlement Summary\n",
            self.title
        ));
        out.push_str(&format!(
            "Total spent: {} across {} expenses ({} people)\n\n",
            format_jpy(self.total_spend()),
            self.expenses.len(),
            self.participants.len()
        ));
        out.push_str("Balances:\n");
        for b in &balances {
            out.push_str(&format!(
                "  {:<10} Paid {:>9} | Share {:>9} | Net {:>10}\n",
                b.name,
                format_jpy(b.total_paid),
                format_jpy(b.fair_share),
                format_signed_jpy(b.net_balance)
            ));
        }
        out.push_str("\nMinimum Transfers:\n");
        if transfers.is_empty() {
            out.push_str("  All settled up! No transfers needed.\n");
        } else {
            for t in &transfers {
                out.push_str(&format!(
                    "  {} → {}: {}\n",
                    t.from,
                    t.to,
                    format_jpy(t.amount)
                ));
            }
        }
        out
    }
}

fn sort_transfers(transfers: &mut [Transfer]) {
    transfers.sort_by(|a, b| {
        b.amount
            .cmp(&a.amount)
            .then_with(|| a.from.cmp(&b.from))
            .then_with(|| a.to.cmp(&b.to))
    });
}

fn settle_greedy(entries: &[(String, i64)], out: &mut Vec<Transfer>) {
    let mut debtors: Vec<(String, i64)> = entries
        .iter()
        .filter(|(_, bal)| *bal < 0)
        .map(|(n, bal)| (n.clone(), -*bal))
        .collect();
    let mut creditors: Vec<(String, i64)> = entries
        .iter()
        .filter(|(_, bal)| *bal > 0)
        .map(|(n, bal)| (n.clone(), *bal))
        .collect();

    loop {
        debtors.sort_by(|a, b| b.1.cmp(&a.1).then_with(|| a.0.cmp(&b.0)));
        creditors.sort_by(|a, b| b.1.cmp(&a.1).then_with(|| a.0.cmp(&b.0)));

        let Some(d) = debtors.first_mut() else {
            break;
        };
        let Some(c) = creditors.first_mut() else {
            break;
        };
        if d.1 <= 0 || c.1 <= 0 {
            break;
        }

        let amount = d.1.min(c.1);
        out.push(Transfer {
            from: d.0.clone(),
            to: c.0.clone(),
            amount,
        });
        d.1 -= amount;
        c.1 -= amount;

        if d.1 == 0 {
            debtors.remove(0);
        }
        if c.1 == 0 {
            creditors.remove(0);
        }
    }
}

/// Partitions `entries` (whose total sum is 0) into the maximum number of
/// non-empty zero-sum subsets, guaranteeing `entries.len() - subsets.len()` transfers.
fn partition_max_zero_sum_subsets(entries: &[(String, i64)]) -> Vec<Vec<(String, i64)>> {
    let n = entries.len();
    let total_masks = 1usize << n;
    let mut mask_sum = vec![0i64; total_masks];
    for mask in 1..total_masks {
        let lsb = mask.trailing_zeros() as usize;
        mask_sum[mask] = mask_sum[mask ^ (1 << lsb)] + entries[lsb].1;
    }

    // dp[mask] = max number of zero-sum subsets partitioning `mask` (0 if impossible)
    let mut dp = vec![0usize; total_masks];
    let mut choice = vec![0usize; total_masks];

    for mask in 1..total_masks {
        if mask_sum[mask] != 0 {
            continue;
        }
        dp[mask] = 1;
        choice[mask] = mask;

        // Enumerate proper non-empty submasks
        let mut sub = (mask - 1) & mask;
        while sub > 0 {
            if mask_sum[sub] == 0 {
                let rest = mask ^ sub;
                if dp[rest] > 0 && dp[rest] + 1 > dp[mask] {
                    dp[mask] = dp[rest] + 1;
                    choice[mask] = sub;
                }
            }
            sub = (sub - 1) & mask;
        }
    }

    let mut result = Vec::new();
    let mut cur = total_masks - 1;
    if dp[cur] == 0 {
        // Fallback if balances didn't sum to 0 for any reason
        return vec![entries.to_vec()];
    }
    while cur > 0 {
        let sub = choice[cur];
        let mut group = Vec::new();
        for (i, item) in entries.iter().enumerate() {
            if (sub & (1 << i)) != 0 {
                group.push(item.clone());
            }
        }
        result.push(group);
        cur ^= sub;
    }
    result
}

pub fn format_jpy(amount: i64) -> String {
    if amount < 0 {
        format!("-¥{}", format_thousands(amount.unsigned_abs()))
    } else {
        format!("¥{}", format_thousands(amount as u64))
    }
}

pub fn format_signed_jpy(amount: i64) -> String {
    if amount > 0 {
        format!("+¥{}", format_thousands(amount as u64))
    } else if amount < 0 {
        format!("-¥{}", format_thousands(amount.unsigned_abs()))
    } else {
        "¥0".to_string()
    }
}

pub fn format_thousands(value: u64) -> String {
    let digits = value.to_string();
    let mut out = String::with_capacity(digits.len() + digits.len() / 3);
    let len = digits.len();
    for (i, ch) in digits.chars().enumerate() {
        if i > 0 && (len - i).is_multiple_of(3) {
            out.push(',');
        }
        out.push(ch);
    }
    out
}

pub fn parse_jpy(raw: &str) -> Result<i64, String> {
    let cleaned: String = raw
        .trim()
        .chars()
        .filter(|&c| c != ',' && c != '¥' && c != ' ')
        .collect();
    if cleaned.is_empty() {
        return Err("Enter an amount.".to_string());
    }
    if cleaned.starts_with('-') {
        return Err("Amount cannot be negative.".to_string());
    }
    cleaned
        .parse::<i64>()
        .map_err(|_| "Enter a valid whole yen amount.".to_string())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn seeded_kyoto_balances_and_transfers() {
        let trip = TripData::seeded_kyoto();
        assert_eq!(trip.title, "Kyoto Weekend");
        assert_eq!(trip.participants, vec!["Ken", "Yuki", "Maya", "Alex"]);
        assert_eq!(trip.expenses.len(), 6);
        assert_eq!(trip.total_spend(), 139_800);

        let balances = trip.balances();
        assert_eq!(balances.len(), 4);
        assert_eq!(balances[0].name, "Ken");
        assert_eq!(balances[0].total_paid, 52_200);
        assert_eq!(balances[0].fair_share, 33_900);
        assert_eq!(balances[0].net_balance, 18_300);

        assert_eq!(balances[1].name, "Yuki");
        assert_eq!(balances[1].total_paid, 60_000);
        assert_eq!(balances[1].fair_share, 35_300);
        assert_eq!(balances[1].net_balance, 24_700);

        assert_eq!(balances[2].name, "Maya");
        assert_eq!(balances[2].total_paid, 24_000);
        assert_eq!(balances[2].fair_share, 35_300);
        assert_eq!(balances[2].net_balance, -11_300);

        assert_eq!(balances[3].name, "Alex");
        assert_eq!(balances[3].total_paid, 3_600);
        assert_eq!(balances[3].fair_share, 35_300);
        assert_eq!(balances[3].net_balance, -31_700);

        let sum_net: i64 = balances.iter().map(|b| b.net_balance).sum();
        assert_eq!(sum_net, 0);

        let transfers = trip.settlements();
        assert_eq!(transfers.len(), 3);
        // Verify transfers exactly settle every balance
        let mut net_check: BTreeMap<String, i64> = balances
            .iter()
            .map(|b| (b.name.clone(), b.net_balance))
            .collect();
        for t in &transfers {
            assert!(t.amount > 0);
            *net_check.get_mut(&t.from).unwrap() += t.amount;
            *net_check.get_mut(&t.to).unwrap() -= t.amount;
        }
        assert!(net_check.values().all(|&v| v == 0));
    }

    #[test]
    fn participant_validation_and_removal_rules() {
        let mut trip = TripData::seeded_kyoto();
        assert!(trip.add_participant("   ").is_err());
        assert!(trip.add_participant("ken").is_err());
        assert!(trip.add_participant("KEN").is_err());

        assert_eq!(trip.add_participant("  Sora  ").unwrap(), "Sora");
        assert!(trip.can_remove_participant("Sora"));
        assert!(!trip.can_remove_participant("Ken"));

        assert!(trip.remove_participant("Ken").is_err());
        assert!(trip.remove_participant("Sora").is_ok());
        assert!(!trip.participants.contains(&"Sora".to_string()));
    }

    #[test]
    fn add_edit_delete_expense_and_custom_split_validation() {
        let mut trip = TripData::seeded_kyoto();

        // Invalid custom split (short by 200)
        let mut bad_custom = BTreeMap::new();
        bad_custom.insert("Ken".to_string(), 500);
        bad_custom.insert("Yuki".to_string(), 300);
        let err = trip
            .add_expense(
                "Ramen",
                1_000,
                Category::Food,
                "Ken",
                SplitMode::Custom(bad_custom),
            )
            .unwrap_err();
        assert!(err.contains("short by ¥200"));

        // Valid equal split with remainder (1000 / 3 = 334, 333, 333)
        let id = trip
            .add_expense(
                "Coffee",
                1_000,
                Category::Food,
                "Alex",
                SplitMode::Equal(vec![
                    "Ken".to_string(),
                    "Yuki".to_string(),
                    "Alex".to_string(),
                ]),
            )
            .unwrap();
        let added = trip.expenses.iter().find(|e| e.id == id).unwrap();
        let shares = added.shares();
        assert_eq!(shares.values().sum::<i64>(), 1_000);
        assert_eq!(shares["Ken"], 334);
        assert_eq!(shares["Yuki"], 333);
        assert_eq!(shares["Alex"], 333);

        // Update expense
        trip.update_expense(
            id,
            "Espresso",
            1_200,
            Category::Food,
            "Maya",
            SplitMode::Equal(vec!["Maya".to_string(), "Alex".to_string()]),
        )
        .unwrap();
        let updated = trip.expenses.iter().find(|e| e.id == id).unwrap();
        assert_eq!(updated.description, "Espresso");
        assert_eq!(updated.amount, 1_200);
        assert_eq!(updated.payer, "Maya");

        // Delete expense
        assert!(trip.delete_expense(id));
        assert!(!trip.delete_expense(id));
    }

    #[test]
    fn optimal_minimum_transfer_finds_disjoint_zero_subsets() {
        // Two independent pairs: A owes 1000, B owed 1000; C owes 3000, D owed 3000.
        // Plus a 3-way zero subset: E owes 1500, F owes 500, G owed 2000.
        // Minimum transfers = 1 + 1 + 2 = 4 (whereas naive greedy could do 5).
        let mut trip = TripData {
            title: "Subset Test".to_string(),
            currency: "JPY".to_string(),
            participants: vec!["A", "B", "C", "D", "E", "F", "G"]
                .into_iter()
                .map(String::from)
                .collect(),
            expenses: Vec::new(),
            next_expense_id: 1,
        };
        let mut custom = BTreeMap::new();
        custom.insert("A".to_string(), 1_000);
        trip.add_expense("e1", 1_000, Category::Other, "B", SplitMode::Custom(custom))
            .unwrap();

        let mut custom2 = BTreeMap::new();
        custom2.insert("C".to_string(), 3_000);
        trip.add_expense("e2", 3_000, Category::Other, "D", SplitMode::Custom(custom2))
            .unwrap();

        let mut custom3 = BTreeMap::new();
        custom3.insert("E".to_string(), 1_500);
        custom3.insert("F".to_string(), 500);
        trip.add_expense("e3", 2_000, Category::Other, "G", SplitMode::Custom(custom3))
            .unwrap();

        let transfers = trip.settlements();
        assert_eq!(transfers.len(), 4);
    }

    #[test]
    fn json_persistence_round_trip() {
        let dir = tempfile::tempdir().unwrap();
        let file = dir.path().join("trip.json");

        let mut trip = TripData::load_or_seed(&file);
        assert!(file.exists());
        assert_eq!(trip.expenses.len(), 6);

        trip.add_participant("Hana").unwrap();
        trip.add_expense(
            "Souvenir",
            3_000,
            Category::Other,
            "Hana",
            SplitMode::Equal(vec!["Hana".to_string(), "Ken".to_string()]),
        )
        .unwrap();
        trip.save(&file).unwrap();

        let reloaded = TripData::load_or_seed(&file);
        assert_eq!(reloaded, trip);
    }

    #[test]
    fn format_and_parse_jpy_helpers() {
        assert_eq!(format_jpy(0), "¥0");
        assert_eq!(format_jpy(48_000), "¥48,000");
        assert_eq!(format_jpy(-31_700), "-¥31,700");
        assert_eq!(format_signed_jpy(18_300), "+¥18,300");
        assert_eq!(format_signed_jpy(-11_300), "-¥11,300");
        assert_eq!(format_signed_jpy(0), "¥0");

        assert_eq!(parse_jpy("48,000").unwrap(), 48_000);
        assert_eq!(parse_jpy("¥ 4200").unwrap(), 4_200);
        assert!(parse_jpy("").is_err());
        assert!(parse_jpy("-500").is_err());
        assert!(parse_jpy("abc").is_err());
    }
}
