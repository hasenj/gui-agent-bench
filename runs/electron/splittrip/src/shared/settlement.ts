import {
  BalanceEntry,
  EXPENSE_CATEGORIES,
  Expense,
  ExpenseDraft,
  Participant,
  Transfer,
  TripData,
} from './types';

/**
 * Formats a whole-yen JPY integer with grouping commas and ¥ symbol.
 */
export function formatJPY(amount: number, options?: { signed?: boolean }): string {
  const rounded = Math.round(amount);
  const absFormatted = Math.abs(rounded).toLocaleString('en-US');
  if (rounded < 0) {
    return `-¥${absFormatted}`;
  }
  if (options?.signed && rounded > 0) {
    return `+¥${absFormatted}`;
  }
  return `¥${absFormatted}`;
}

/**
 * Splits an integer JPY amount equally across `participantIds`.
 * Any remainder yen is distributed +1 to the first `remainder` participants
 * so that shares always sum strictly to `amount`.
 */
export function computeEqualShares(
  amount: number,
  participantIds: string[]
): Record<string, number> {
  const uniqueIds = Array.from(new Set(participantIds));
  if (uniqueIds.length === 0 || !Number.isFinite(amount) || amount <= 0) {
    return {};
  }
  const total = Math.round(amount);
  const base = Math.floor(total / uniqueIds.length);
  const remainder = total % uniqueIds.length;
  const shares: Record<string, number> = {};
  uniqueIds.forEach((id, index) => {
    shares[id] = base + (index < remainder ? 1 : 0);
  });
  return shares;
}

export function validateParticipantName(
  rawName: string,
  participants: Participant[]
): string | null {
  const trimmed = rawName.trim();
  if (!trimmed) {
    return 'Enter a participant name.';
  }
  if (trimmed.length > 32) {
    return 'Name must be 32 characters or fewer.';
  }
  const normalized = trimmed.toLowerCase();
  const duplicate = participants.some((p) => p.name.trim().toLowerCase() === normalized);
  if (duplicate) {
    return `"${trimmed}" is already in this trip.`;
  }
  return null;
}

export function participantHasExpenses(
  data: TripData,
  participantId: string
): boolean {
  return data.expenses.some(
    (exp) =>
      exp.payerId === participantId ||
      exp.splitParticipantIds.includes(participantId) ||
      (exp.shares[participantId] ?? 0) > 0
  );
}

export function canRemoveParticipant(
  data: TripData,
  participantId: string
): { allowed: boolean; reason?: string } {
  if (data.participants.length <= 1) {
    return { allowed: false, reason: 'A trip must keep at least one participant.' };
  }
  if (participantHasExpenses(data, participantId)) {
    return {
      allowed: false,
      reason: 'Remove or reassign expenses involving this person first.',
    };
  }
  return { allowed: true };
}

export interface ExpenseValidationResult {
  valid: boolean;
  errors: {
    description?: string;
    amount?: string;
    category?: string;
    payerId?: string;
    split?: string;
  };
  expense?: Expense;
}

export function validateAndBuildExpense(
  draft: ExpenseDraft,
  participants: Participant[],
  fallbackId: string
): ExpenseValidationResult {
  const errors: ExpenseValidationResult['errors'] = {};
  const participantIds = new Set(participants.map((p) => p.id));

  const description = draft.description.trim();
  if (!description) {
    errors.description = 'Enter a short description.';
  } else if (description.length > 80) {
    errors.description = 'Description must be 80 characters or fewer.';
  }

  if (
    !Number.isFinite(draft.amount) ||
    !Number.isInteger(draft.amount) ||
    draft.amount <= 0
  ) {
    errors.amount = 'Enter a positive whole-yen amount.';
  }

  if (!EXPENSE_CATEGORIES.includes(draft.category)) {
    errors.category = 'Choose a valid category.';
  }

  if (!participantIds.has(draft.payerId)) {
    errors.payerId = 'Choose who paid for this expense.';
  }

  let shares: Record<string, number> = {};
  let splitParticipantIds: string[] = [];

  if (draft.splitMode === 'equal') {
    splitParticipantIds = participants
      .map((p) => p.id)
      .filter((id) => draft.splitParticipantIds.includes(id));
    if (splitParticipantIds.length === 0) {
      errors.split = 'Select at least one person to split with.';
    } else if (!errors.amount) {
      shares = computeEqualShares(draft.amount, splitParticipantIds);
    }
  } else {
    let sum = 0;
    let hasNegativeOrInvalid = false;
    for (const p of participants) {
      const val = draft.customShares[p.id] ?? 0;
      if (!Number.isFinite(val) || !Number.isInteger(val) || val < 0) {
        hasNegativeOrInvalid = true;
      } else if (val > 0) {
        shares[p.id] = val;
        splitParticipantIds.push(p.id);
        sum += val;
      }
    }
    if (hasNegativeOrInvalid) {
      errors.split = 'Custom shares must be non-negative whole yen amounts.';
    } else if (splitParticipantIds.length === 0) {
      errors.split = 'Assign at least one custom share.';
    } else if (!errors.amount && sum !== draft.amount) {
      const diff = draft.amount - sum;
      errors.split =
        diff > 0
          ? `Remaining ${formatJPY(diff)} still needs to be allocated.`
          : `Allocated ${formatJPY(Math.abs(diff))} over the expense total.`;
    }
  }

  if (Object.keys(errors).length > 0) {
    return { valid: false, errors };
  }

  const today = new Date().toISOString().slice(0, 10);
  return {
    valid: true,
    errors: {},
    expense: {
      id: draft.id ?? fallbackId,
      description,
      amount: draft.amount,
      category: draft.category,
      payerId: draft.payerId,
      splitMode: draft.splitMode,
      splitParticipantIds,
      shares,
      date: draft.date && /^\d{4}-\d{2}-\d{2}$/.test(draft.date) ? draft.date : today,
    },
  };
}

export function computeBalances(data: TripData): BalanceEntry[] {
  const map = new Map<string, BalanceEntry>();
  for (const p of data.participants) {
    map.set(p.id, {
      participantId: p.id,
      name: p.name,
      color: p.color,
      paid: 0,
      share: 0,
      net: 0,
      expenseCount: 0,
    });
  }

  for (const exp of data.expenses) {
    const payer = map.get(exp.payerId);
    if (payer) {
      payer.paid += exp.amount;
      payer.expenseCount += 1;
    }
    for (const [pid, shareAmount] of Object.entries(exp.shares)) {
      const member = map.get(pid);
      if (member && shareAmount > 0) {
        member.share += shareAmount;
      }
    }
  }

  const result: BalanceEntry[] = [];
  for (const entry of map.values()) {
    entry.net = entry.paid - entry.share;
    result.push(entry);
  }
  return result;
}

interface ActiveBalance {
  id: string;
  name: string;
  net: number;
}

/**
 * Settles a zero-sum group of balances using largest-debtor to largest-creditor matching.
 * For any irreducible zero-sum component of size c, this yields exactly c - 1 transfers.
 */
function settleGroupGreedy(group: ActiveBalance[]): Transfer[] {
  const debtors = group
    .filter((b) => b.net < 0)
    .map((b) => ({ id: b.id, name: b.name, amount: -b.net }));
  const creditors = group
    .filter((b) => b.net > 0)
    .map((b) => ({ id: b.id, name: b.name, amount: b.net }));

  const transfers: Transfer[] = [];

  while (debtors.length > 0 && creditors.length > 0) {
    debtors.sort((a, b) => b.amount - a.amount || a.name.localeCompare(b.name));
    creditors.sort((a, b) => b.amount - a.amount || a.name.localeCompare(b.name));

    const debtor = debtors[0]!;
    const creditor = creditors[0]!;
    const settled = Math.min(debtor.amount, creditor.amount);

    if (settled > 0) {
      transfers.push({
        fromId: debtor.id,
        fromName: debtor.name,
        toId: creditor.id,
        toName: creditor.name,
        amount: settled,
      });
    }

    debtor.amount -= settled;
    creditor.amount -= settled;

    if (debtor.amount === 0) debtors.shift();
    if (creditor.amount === 0) creditors.shift();
  }

  return transfers;
}

/**
 * Computes the provably minimum number of transfers required to settle all balances.
 *
 * For up to 12 non-zero participants, uses exact bitmask subset-partition DP to
 * maximize the number of disjoint zero-sum subsets (since m balances partitioned into
 * k zero-sum subsets require exactly m - k transfers). For > 12 non-zero participants,
 * gracefully falls back to largest-pair greedy settlement.
 */
export function computeMinimumTransfers(balances: BalanceEntry[]): Transfer[] {
  const active: ActiveBalance[] = balances
    .filter((b) => b.net !== 0)
    .map((b) => ({ id: b.participantId, name: b.name, net: b.net }));

  const m = active.length;
  if (m === 0) {
    return [];
  }

  let transfers: Transfer[];

  if (m <= 12) {
    const totalMasks = 1 << m;
    const subsetSum = new Int32Array(totalMasks);
    for (let mask = 1; mask < totalMasks; mask++) {
      const lsb = mask & -mask;
      const bitIndex = 31 - Math.clz32(lsb);
      subsetSum[mask] = (subsetSum[mask ^ lsb] ?? 0) + (active[bitIndex]?.net ?? 0);
    }

    // Collect minimal zero-sum subsets (atoms) or partition via DP
    const dp = new Int32Array(totalMasks);
    const chosenSub = new Int32Array(totalMasks);

    for (let mask = 1; mask < totalMasks; mask++) {
      if (subsetSum[mask] !== 0) continue;
      dp[mask] = 1;
      chosenSub[mask] = mask;

      for (let sub = (mask - 1) & mask; sub > 0; sub = (sub - 1) & mask) {
        if (subsetSum[sub] !== 0) continue;
        const rest = mask ^ sub;
        // rest is guaranteed zero-sum because mask and sub are zero-sum
        const candidate = (dp[sub] ?? 0) + (dp[rest] ?? 0);
        if (candidate > (dp[mask] ?? 0)) {
          dp[mask] = candidate;
          chosenSub[mask] = sub;
        }
      }
    }

    const fullMask = totalMasks - 1;
    const components: ActiveBalance[][] = [];

    if ((dp[fullMask] ?? 0) > 0) {
      const stack = [fullMask];
      while (stack.length > 0) {
        const cur = stack.pop()!;
        const sub = chosenSub[cur] ?? cur;
        if (sub === cur) {
          const group: ActiveBalance[] = [];
          for (let i = 0; i < m; i++) {
            if (cur & (1 << i)) {
              group.push(active[i]!);
            }
          }
          components.push(group);
        } else {
          stack.push(sub);
          stack.push(cur ^ sub);
        }
      }
      transfers = components.flatMap((group) => settleGroupGreedy(group));
    } else {
      transfers = settleGroupGreedy(active);
    }
  } else {
    transfers = settleGroupGreedy(active);
  }

  return transfers.sort(
    (a, b) =>
      b.amount - a.amount ||
      a.fromName.localeCompare(b.fromName) ||
      a.toName.localeCompare(b.toName)
  );
}

export function formatSettlementSummary(
  data: TripData,
  balances: BalanceEntry[],
  transfers: Transfer[]
): string {
  const totalSpent = data.expenses.reduce((sum, e) => sum + e.amount, 0);
  const lines: string[] = [
    `${data.tripName} — Settlement Summary`,
    `Total spent: ${formatJPY(totalSpent)} across ${data.expenses.length} expense${data.expenses.length === 1 ? '' : 's'} (${data.participants.length} people)`,
    '',
    'Balances:',
  ];

  for (const b of balances) {
    lines.push(
      `  ${b.name}: Paid ${formatJPY(b.paid)} | Share ${formatJPY(b.share)} | Net ${formatJPY(b.net, { signed: true })}`
    );
  }

  lines.push('');
  if (transfers.length === 0) {
    lines.push('Settlement Plan: Everyone is settled up!');
  } else {
    lines.push(
      `Settlement Plan (${transfers.length} transfer${transfers.length === 1 ? '' : 's'}):`
    );
    for (const t of transfers) {
      lines.push(`  ${t.fromName} → ${t.toName}: ${formatJPY(t.amount)}`);
    }
  }

  return lines.join('\n');
}
