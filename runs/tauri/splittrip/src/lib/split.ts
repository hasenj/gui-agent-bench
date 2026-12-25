import type { Category, ExpenseView } from "../types";

export interface CustomRemainderState {
  assigned: number;
  remaining: number;
  status: "empty" | "exact" | "under" | "over";
}

export function parsePositiveInt(raw: string): number | null {
  const cleaned = raw.replace(/[,\s¥]/g, "").trim();
  if (!/^\d+$/.test(cleaned)) {
    return null;
  }
  const value = Number.parseInt(cleaned, 10);
  if (!Number.isSafeInteger(value) || value <= 0) {
    return null;
  }
  return value;
}

export function parseNonNegativeInt(raw: string): number {
  const cleaned = raw.replace(/[,\s¥]/g, "").trim();
  if (cleaned === "") {
    return 0;
  }
  if (!/^\d+$/.test(cleaned)) {
    return Number.NaN;
  }
  return Number.parseInt(cleaned, 10);
}

/**
 * Splits an integer amount equally across ordered participant IDs,
 * distributing any remainder (+1 yen) deterministically to the first `rem` members.
 */
export function computeEqualSharesPreview(
  amount: number,
  orderedSelectedIds: string[]
): Record<string, number> {
  const out: Record<string, number> = {};
  if (amount <= 0 || orderedSelectedIds.length === 0) {
    return out;
  }
  const count = orderedSelectedIds.length;
  const base = Math.floor(amount / count);
  const rem = amount % count;
  orderedSelectedIds.forEach((id, idx) => {
    out[id] = base + (idx < rem ? 1 : 0);
  });
  return out;
}

export function computeCustomRemainder(
  totalAmount: number,
  shares: Record<string, number>
): CustomRemainderState {
  const assigned = Object.values(shares).reduce(
    (acc, val) => acc + (Number.isFinite(val) && val > 0 ? Math.trunc(val) : 0),
    0
  );
  if (totalAmount <= 0) {
    return { assigned, remaining: -assigned, status: "empty" };
  }
  const remaining = totalAmount - assigned;
  if (remaining === 0 && assigned > 0) {
    return { assigned, remaining: 0, status: "exact" };
  }
  if (remaining > 0) {
    return { assigned, remaining, status: "under" };
  }
  return { assigned, remaining, status: "over" };
}

export function filterExpenses(
  expenses: ExpenseView[],
  categoryFilter: Category | "All",
  payerFilter: string
): ExpenseView[] {
  return expenses.filter((exp) => {
    if (categoryFilter !== "All" && exp.category !== categoryFilter) {
      return false;
    }
    if (payerFilter !== "All" && exp.payer_id !== payerFilter) {
      return false;
    }
    return true;
  });
}
