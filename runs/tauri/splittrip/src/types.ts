export type Category = "Food" | "Transit" | "Lodging" | "Tickets" | "Other";

export const CATEGORIES: readonly Category[] = [
  "Food",
  "Transit",
  "Lodging",
  "Tickets",
  "Other",
] as const;

export type Theme = "light" | "dark";

export type SplitMode =
  | { type: "equal"; participants: string[] }
  | { type: "custom"; shares: Record<string, number> };

export interface ExpenseInput {
  description: string;
  amount: number;
  category: Category;
  payer_id: string;
  split: SplitMode;
  created_at?: string | null;
}

export interface ParticipantSummary {
  id: string;
  name: string;
  expense_count: number;
  can_remove: boolean;
}

export interface ExpenseView {
  id: string;
  description: string;
  amount: number;
  category: Category;
  payer_id: string;
  payer_name: string;
  split: SplitMode;
  resolved_shares: Record<string, number>;
  created_at: string;
}

export interface PersonBalance {
  participant_id: string;
  name: string;
  total_paid: number;
  fair_share: number;
  net_balance: number;
}

export interface Transfer {
  from_id: string;
  from_name: string;
  to_id: string;
  to_name: string;
  amount: number;
}

export interface AppSnapshot {
  trip_name: string;
  currency: string;
  theme: Theme;
  participants: ParticipantSummary[];
  expenses: ExpenseView[];
  total_spent: number;
  balances: PersonBalance[];
  transfers: Transfer[];
  settlement_text: string;
  data_path: string;
}
