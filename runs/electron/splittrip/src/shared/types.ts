export const EXPENSE_CATEGORIES = [
  'Food',
  'Transit',
  'Lodging',
  'Tickets',
  'Other',
] as const;

export type ExpenseCategory = (typeof EXPENSE_CATEGORIES)[number];

export type SplitMode = 'equal' | 'custom';

export type ThemeMode = 'light' | 'dark';

export interface Participant {
  id: string;
  name: string;
  color: string;
}

export interface Expense {
  id: string;
  description: string;
  /** Whole-yen integer amount (JPY) */
  amount: number;
  category: ExpenseCategory;
  payerId: string;
  splitMode: SplitMode;
  /** Participant IDs included in the split (in order) */
  splitParticipantIds: string[];
  /** Exact integer JPY share per participant ID; sums to `amount` */
  shares: Record<string, number>;
  /** ISO date string YYYY-MM-DD */
  date: string;
}

export interface TripData {
  version: number;
  tripName: string;
  currency: 'JPY';
  theme: ThemeMode;
  participants: Participant[];
  expenses: Expense[];
}

export interface BalanceEntry {
  participantId: string;
  name: string;
  color: string;
  paid: number;
  share: number;
  /** Positive = owed money; Negative = owes money */
  net: number;
  expenseCount: number;
}

export interface Transfer {
  fromId: string;
  fromName: string;
  toId: string;
  toName: string;
  amount: number;
}

export interface ExpenseDraft {
  id?: string;
  description: string;
  amount: number;
  category: ExpenseCategory;
  payerId: string;
  splitMode: SplitMode;
  splitParticipantIds: string[];
  customShares: Record<string, number>;
  date?: string;
}

export interface SplittripAPI {
  loadTrip: () => Promise<TripData>;
  saveTrip: (data: TripData) => Promise<{ ok: boolean; path: string }>;
  resetTrip: () => Promise<TripData>;
  copyText: (text: string) => Promise<boolean>;
  getDataPath: () => Promise<string>;
}
