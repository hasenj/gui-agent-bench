use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Serialize, Deserialize)]
pub enum Category {
    Food,
    Transit,
    Lodging,
    Tickets,
    Other,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Theme {
    Light,
    Dark,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Participant {
    pub id: String,
    pub name: String,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "type", rename_all = "lowercase")]
pub enum SplitMode {
    Equal { participants: Vec<String> },
    Custom { shares: BTreeMap<String, i64> },
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Expense {
    pub id: String,
    pub description: String,
    pub amount: i64,
    pub category: Category,
    pub payer_id: String,
    pub split: SplitMode,
    pub created_at: String,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct TripData {
    pub trip_name: String,
    pub currency: String,
    pub theme: Theme,
    pub next_id: u64,
    pub participants: Vec<Participant>,
    pub expenses: Vec<Expense>,
}

#[derive(Debug, Clone, Deserialize)]
pub struct ExpenseInput {
    pub description: String,
    pub amount: i64,
    pub category: Category,
    pub payer_id: String,
    pub split: SplitMode,
    pub created_at: Option<String>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct ParticipantSummary {
    pub id: String,
    pub name: String,
    pub expense_count: usize,
    pub can_remove: bool,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct ExpenseView {
    pub id: String,
    pub description: String,
    pub amount: i64,
    pub category: Category,
    pub payer_id: String,
    pub payer_name: String,
    pub split: SplitMode,
    pub resolved_shares: BTreeMap<String, i64>,
    pub created_at: String,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct PersonBalance {
    pub participant_id: String,
    pub name: String,
    pub total_paid: i64,
    pub fair_share: i64,
    pub net_balance: i64,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct Transfer {
    pub from_id: String,
    pub from_name: String,
    pub to_id: String,
    pub to_name: String,
    pub amount: i64,
}

#[derive(Debug, Clone, Serialize)]
pub struct AppSnapshot {
    pub trip_name: String,
    pub currency: String,
    pub theme: Theme,
    pub participants: Vec<ParticipantSummary>,
    pub expenses: Vec<ExpenseView>,
    pub total_spent: i64,
    pub balances: Vec<PersonBalance>,
    pub transfers: Vec<Transfer>,
    pub settlement_text: String,
    pub data_path: String,
}
