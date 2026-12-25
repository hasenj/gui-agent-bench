import { pickParticipantColor } from '../shared/seed';
import {
  canRemoveParticipant,
  computeBalances,
  computeEqualShares,
  computeMinimumTransfers,
  formatJPY,
  formatSettlementSummary,
  validateAndBuildExpense,
  validateParticipantName,
} from '../shared/settlement';
import {
  EXPENSE_CATEGORIES,
  Expense,
  ExpenseCategory,
  SplitMode,
  SplittripAPI,
  TripData,
} from '../shared/types';

declare global {
  interface Window {
    splittripAPI: SplittripAPI;
  }
}

interface FilterState {
  category: ExpenseCategory | 'ALL';
  payerId: string;
}

interface ModalState {
  editingId: string | null;
  splitMode: SplitMode;
  selectedMemberIds: Set<string>;
  customShares: Record<string, number>;
}

let tripData: TripData | null = null;
const filterState: FilterState = { category: 'ALL', payerId: 'ALL' };
const modalState: ModalState = {
  editingId: null,
  splitMode: 'equal',
  selectedMemberIds: new Set<string>(),
  customShares: {},
};

let toastTimer: number | null = null;
let copyResetTimer: number | null = null;

function byId<T extends HTMLElement>(id: string): T {
  const el = document.getElementById(id);
  if (!el) {
    throw new Error(`Missing required element #${id}`);
  }
  return el as T;
}

function escapeHtml(text: string): string {
  return text
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}

function showToast(message: string): void {
  const toast = byId<HTMLDivElement>('toast');
  toast.textContent = message;
  toast.classList.remove('hidden');
  if (toastTimer !== null) {
    window.clearTimeout(toastTimer);
  }
  toastTimer = window.setTimeout(() => {
    toast.classList.add('hidden');
    toastTimer = null;
  }, 2200);
}

function applyTheme(theme: 'light' | 'dark'): void {
  document.documentElement.dataset.theme = theme;
  const iconEl = byId<HTMLSpanElement>('theme-icon');
  const labelEl = byId<HTMLSpanElement>('theme-label');

  if (theme === 'dark') {
    iconEl.innerHTML = `<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><circle cx="12" cy="12" r="4" stroke="currentColor" stroke-width="2"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></svg>`;
    labelEl.textContent = 'Light';
  } else {
    iconEl.innerHTML = `<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
    labelEl.textContent = 'Dark';
  }
}

async function persistTrip(): Promise<void> {
  if (!tripData) return;
  await window.splittripAPI.saveTrip(tripData);
}

function renderAll(): void {
  if (!tripData) return;
  applyTheme(tripData.theme);

  const balances = computeBalances(tripData);
  const transfers = computeMinimumTransfers(balances);
  const participantMap = new Map(tripData.participants.map((p) => [p.id, p]));

  // Header & KPI strip
  byId<HTMLSpanElement>('trip-name-pill').textContent = tripData.tripName;
  byId<HTMLParagraphElement>('header-subtitle').textContent =
    `${tripData.participants.length} participants · ${tripData.expenses.length} expenses · local JSON auto-save`;

  const totalSpent = tripData.expenses.reduce((sum, e) => sum + e.amount, 0);
  const avgPerPerson =
    tripData.participants.length > 0
      ? Math.round(totalSpent / tripData.participants.length)
      : 0;

  byId<HTMLElement>('kpi-total').textContent = formatJPY(totalSpent);
  byId<HTMLElement>('kpi-expense-count').textContent =
    `${tripData.expenses.length} expense${tripData.expenses.length === 1 ? '' : 's'}`;
  byId<HTMLElement>('kpi-average').textContent = formatJPY(avgPerPerson);
  byId<HTMLElement>('kpi-participant-count').textContent =
    `${tripData.participants.length} participant${tripData.participants.length === 1 ? '' : 's'}`;
  byId<HTMLElement>('kpi-transfers').textContent = String(transfers.length);
  byId<HTMLElement>('kpi-transfer-meta').textContent =
    transfers.length === 0 ? 'All settled up' : 'Minimum bank transfers';

  const topSpender = [...balances].sort((a, b) => b.paid - a.paid)[0];
  if (topSpender && topSpender.paid > 0) {
    byId<HTMLElement>('kpi-top-spender').textContent = topSpender.name;
    byId<HTMLElement>('kpi-top-amount').textContent = `${formatJPY(topSpender.paid)} paid`;
  } else {
    byId<HTMLElement>('kpi-top-spender').textContent = '—';
    byId<HTMLElement>('kpi-top-amount').textContent = '¥0 paid';
  }

  renderCategoryFilters();
  renderPayerFilter();
  renderExpensesList(participantMap);
  renderParticipants(balances);
  renderBalances(balances);
  renderSettlements(transfers, participantMap);
}

function renderCategoryFilters(): void {
  const container = byId<HTMLDivElement>('category-filters');
  const categories: Array<ExpenseCategory | 'ALL'> = ['ALL', ...EXPENSE_CATEGORIES];
  container.innerHTML = categories
    .map((cat) => {
      const label = cat === 'ALL' ? 'All' : cat;
      const active = filterState.category === cat ? 'active' : '';
      return `<button type="button" class="filter-pill ${active}" data-category="${cat}">${label}</button>`;
    })
    .join('');

  container.querySelectorAll<HTMLButtonElement>('.filter-pill').forEach((btn) => {
    btn.addEventListener('click', () => {
      const cat = btn.dataset.category as ExpenseCategory | 'ALL';
      filterState.category = cat;
      renderAll();
    });
  });
}

function renderPayerFilter(): void {
  if (!tripData) return;
  const select = byId<HTMLSelectElement>('filter-payer');
  const validPayer =
    filterState.payerId === 'ALL' ||
    tripData.participants.some((p) => p.id === filterState.payerId);
  if (!validPayer) {
    filterState.payerId = 'ALL';
  }

  select.innerHTML =
    `<option value="ALL">All payers</option>` +
    tripData.participants
      .map(
        (p) =>
          `<option value="${escapeHtml(p.id)}"${filterState.payerId === p.id ? ' selected' : ''}>${escapeHtml(p.name)}</option>`
      )
      .join('');

  const clearBtn = byId<HTMLButtonElement>('clear-filters-btn');
  const isFiltered = filterState.category !== 'ALL' || filterState.payerId !== 'ALL';
  clearBtn.classList.toggle('hidden', !isFiltered);
}

function renderExpensesList(
  participantMap: Map<string, { id: string; name: string; color: string }>
): void {
  if (!tripData) return;
  const listEl = byId<HTMLDivElement>('expense-list');

  const filtered = tripData.expenses.filter((exp) => {
    if (filterState.category !== 'ALL' && exp.category !== filterState.category) {
      return false;
    }
    if (filterState.payerId !== 'ALL' && exp.payerId !== filterState.payerId) {
      return false;
    }
    return true;
  });

  const countBadge = byId<HTMLSpanElement>('filtered-count');
  countBadge.textContent =
    filtered.length === tripData.expenses.length
      ? `${tripData.expenses.length}`
      : `${filtered.length} of ${tripData.expenses.length}`;

  if (filtered.length === 0) {
    listEl.innerHTML = `
      <div class="empty-state">
        <strong>${tripData.expenses.length === 0 ? 'No expenses yet' : 'No matching expenses'}</strong>
        <span>${tripData.expenses.length === 0 ? 'Click “Add Expense” to record the first shared cost.' : 'Try clearing the category or payer filter.'}</span>
      </div>`;
    return;
  }

  listEl.innerHTML = filtered
    .map((exp) => {
      const payer = participantMap.get(exp.payerId);
      const payerName = payer?.name ?? 'Unknown';
      const payerColor = payer?.color ?? '#888';
      const splitCount = Object.values(exp.shares).filter((v) => v > 0).length;
      const splitLabel =
        exp.splitMode === 'equal'
          ? `Equal split (${splitCount})`
          : `Custom split (${splitCount})`;

      return `
        <div class="expense-row" data-testid="expense-row" data-id="${escapeHtml(exp.id)}">
          <div class="expense-main">
            <div class="expense-top-line">
              <span class="expense-desc">${escapeHtml(exp.description)}</span>
              <span class="cat-badge cat-${exp.category}">${exp.category}</span>
            </div>
            <div class="expense-sub-line">
              <span class="payer-dot" style="background:${escapeHtml(payerColor)}"></span>
              <span>Paid by <strong>${escapeHtml(payerName)}</strong></span>
              <span>·</span>
              <span>${splitLabel}</span>
              <span>·</span>
              <span class="num">${escapeHtml(exp.date)}</span>
            </div>
          </div>
          <div class="expense-amount num">${formatJPY(exp.amount)}</div>
          <div class="expense-actions">
            <button type="button" class="icon-btn edit-expense-btn" data-id="${escapeHtml(exp.id)}" title="Edit expense" aria-label="Edit ${escapeHtml(exp.description)}">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none">
                <path d="M12 20h9M16.5 3.5a2.12 2.12 0 1 1 3 3L7 19l-4 1 1-4 12.5-12.5z" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
            </button>
            <button type="button" class="icon-btn danger delete-expense-btn" data-id="${escapeHtml(exp.id)}" title="Delete expense" aria-label="Delete ${escapeHtml(exp.description)}">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none">
                <path d="M3 6h18M8 6V4h8v2M19 6l-1 14H6L5 6" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
            </button>
          </div>
        </div>
      `;
    })
    .join('');

  listEl.querySelectorAll<HTMLButtonElement>('.edit-expense-btn').forEach((btn) => {
    btn.addEventListener('click', () => {
      const target = tripData?.expenses.find((e) => e.id === btn.dataset.id);
      if (target) openExpenseModal(target);
    });
  });

  listEl.querySelectorAll<HTMLButtonElement>('.delete-expense-btn').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!tripData) return;
      const targetId = btn.dataset.id;
      const existing = tripData.expenses.find((e) => e.id === targetId);
      if (!existing) return;
      tripData.expenses = tripData.expenses.filter((e) => e.id !== targetId);
      void persistTrip();
      renderAll();
      showToast(`Deleted "${existing.description}"`);
    });
  });
}

function renderParticipants(balances: ReturnType<typeof computeBalances>): void {
  if (!tripData) return;
  const container = byId<HTMLDivElement>('participants-list');
  byId<HTMLSpanElement>('participants-badge').textContent = String(
    tripData.participants.length
  );

  const balanceMap = new Map(balances.map((b) => [b.participantId, b]));

  container.innerHTML = tripData.participants
    .map((p) => {
      const check = canRemoveParticipant(tripData!, p.id);
      const bal = balanceMap.get(p.id);
      const paidCount = bal?.expenseCount ?? 0;
      const initial = p.name.trim().charAt(0).toUpperCase() || '?';
      const removeTitle = check.allowed
        ? `Remove ${p.name}`
        : (check.reason ?? 'Cannot remove participant');

      return `
        <div class="participant-chip" data-testid="participant-chip" data-id="${escapeHtml(p.id)}">
          <span class="avatar" style="background:${escapeHtml(p.color)}">${escapeHtml(initial)}</span>
          <div class="participant-info">
            <span class="participant-name">${escapeHtml(p.name)}</span>
            <span class="participant-meta num">${paidCount} paid</span>
          </div>
          <button
            type="button"
            class="icon-btn danger remove-participant-btn"
            data-id="${escapeHtml(p.id)}"
            title="${escapeHtml(removeTitle)}"
            aria-label="${escapeHtml(removeTitle)}"
            ${check.allowed ? '' : 'disabled'}
          >
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none">
              <path d="M18 6L6 18M6 6l12 12" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
            </svg>
          </button>
        </div>
      `;
    })
    .join('');

  container.querySelectorAll<HTMLButtonElement>('.remove-participant-btn').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!tripData) return;
      const pid = btn.dataset.id;
      if (!pid) return;
      const check = canRemoveParticipant(tripData, pid);
      if (!check.allowed) {
        showToast(check.reason ?? 'Cannot remove participant');
        return;
      }
      const removed = tripData.participants.find((p) => p.id === pid);
      tripData.participants = tripData.participants.filter((p) => p.id !== pid);
      void persistTrip();
      renderAll();
      if (removed) showToast(`Removed ${removed.name}`);
    });
  });
}

function renderBalances(balances: ReturnType<typeof computeBalances>): void {
  const container = byId<HTMLDivElement>('balances-list');
  const maxAbs = Math.max(1, ...balances.map((b) => Math.abs(b.net)));

  const sorted = [...balances].sort((a, b) => b.net - a.net || a.name.localeCompare(b.name));

  container.innerHTML = sorted
    .map((b) => {
      const pct = Math.min(100, Math.round((Math.abs(b.net) / maxAbs) * 100));
      const negWidth = b.net < 0 ? Math.max(4, pct) : 0;
      const posWidth = b.net > 0 ? Math.max(4, pct) : 0;
      const netClass = b.net > 0 ? 'pos' : b.net < 0 ? 'neg' : 'zero';
      const initial = b.name.trim().charAt(0).toUpperCase() || '?';

      return `
        <div class="balance-row" data-testid="balance-row" data-id="${escapeHtml(b.participantId)}">
          <div class="balance-header">
            <div class="balance-person">
              <span class="avatar" style="background:${escapeHtml(b.color)}">${escapeHtml(initial)}</span>
              <div class="balance-name-block">
                <span class="balance-name">${escapeHtml(b.name)}</span>
                <span class="balance-sub num">Paid ${formatJPY(b.paid)} · Share ${formatJPY(b.share)}</span>
              </div>
            </div>
            <span class="balance-net num ${netClass}">${b.net === 0 ? 'Settled' : formatJPY(b.net, { signed: true })}</span>
          </div>
          <div class="diverging-track" aria-label="${escapeHtml(b.name)} net balance ${formatJPY(b.net, { signed: true })}">
            <div class="bar-half neg">
              <div class="bar-fill neg" style="width:${negWidth}%"></div>
            </div>
            <div class="bar-axis"></div>
            <div class="bar-half pos">
              <div class="bar-fill pos" style="width:${posWidth}%"></div>
            </div>
          </div>
        </div>
      `;
    })
    .join('');
}

function renderSettlements(
  transfers: ReturnType<typeof computeMinimumTransfers>,
  participantMap: Map<string, { id: string; name: string; color: string }>
): void {
  const container = byId<HTMLDivElement>('settlement-list');
  byId<HTMLSpanElement>('settlement-badge').textContent =
    `${transfers.length} transfer${transfers.length === 1 ? '' : 's'}`;

  if (transfers.length === 0) {
    container.innerHTML = `
      <div class="empty-state">
        <strong>All settled up!</strong>
        <span>No bank transfers are needed right now.</span>
      </div>`;
    return;
  }

  container.innerHTML = transfers
    .map((t) => {
      const fromColor = participantMap.get(t.fromId)?.color ?? '#888';
      const toColor = participantMap.get(t.toId)?.color ?? '#888';
      return `
        <div class="transfer-row" data-testid="transfer-row">
          <div class="transfer-flow">
            <span class="transfer-person">
              <span class="payer-dot" style="background:${escapeHtml(fromColor)}"></span>
              <span>${escapeHtml(t.fromName)}</span>
            </span>
            <span class="transfer-arrow" aria-label="pays">→</span>
            <span class="transfer-person">
              <span class="payer-dot" style="background:${escapeHtml(toColor)}"></span>
              <span>${escapeHtml(t.toName)}</span>
            </span>
          </div>
          <span class="transfer-amount num">${formatJPY(t.amount)}</span>
        </div>
      `;
    })
    .join('');
}

/* ==================== Expense Modal ==================== */

function clearModalErrors(): void {
  for (const id of ['err-desc', 'err-amount', 'err-payer', 'err-split']) {
    const el = byId<HTMLSpanElement>(id);
    el.textContent = '';
    el.classList.add('hidden');
  }
}

function showModalError(id: string, message?: string): void {
  const el = byId<HTMLSpanElement>(id);
  if (message) {
    el.textContent = message;
    el.classList.remove('hidden');
  } else {
    el.textContent = '';
    el.classList.add('hidden');
  }
}

function getModalAmount(): number {
  const raw = byId<HTMLInputElement>('expense-amount').value.trim();
  if (!raw) return 0;
  const parsed = Number(raw);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 0;
}

function updateModalSplitUI(): void {
  if (!tripData) return;
  const amount = getModalAmount();
  const isEqual = modalState.splitMode === 'equal';

  byId<HTMLButtonElement>('mode-equal-btn').classList.toggle('active', isEqual);
  byId<HTMLButtonElement>('mode-custom-btn').classList.toggle('active', !isEqual);
  byId<HTMLDivElement>('equal-split-panel').classList.toggle('hidden', !isEqual);
  byId<HTMLDivElement>('custom-split-panel').classList.toggle('hidden', isEqual);

  if (isEqual) {
    const orderedSelected = tripData.participants
      .map((p) => p.id)
      .filter((id) => modalState.selectedMemberIds.has(id));
    const shares = computeEqualShares(amount, orderedSelected);

    const summaryEl = byId<HTMLSpanElement>('equal-split-summary');
    if (orderedSelected.length === 0) {
      summaryEl.textContent = 'Select at least one person';
    } else if (amount > 0) {
      const avg = Math.floor(amount / orderedSelected.length);
      const hasRem = amount % orderedSelected.length !== 0;
      summaryEl.textContent = `${orderedSelected.length} selected · ${formatJPY(avg)}${hasRem ? '–' + formatJPY(avg + 1) : ''} each`;
    } else {
      summaryEl.textContent = `${orderedSelected.length} selected`;
    }

    const grid = byId<HTMLDivElement>('equal-members-grid');
    grid.innerHTML = tripData.participants
      .map((p) => {
        const selected = modalState.selectedMemberIds.has(p.id);
        const shareVal = selected ? (shares[p.id] ?? 0) : 0;
        return `
          <label class="member-toggle-chip ${selected ? 'selected' : ''}">
            <span class="member-toggle-left">
              <input type="checkbox" class="equal-member-checkbox" value="${escapeHtml(p.id)}" ${selected ? 'checked' : ''} />
              <span>${escapeHtml(p.name)}</span>
            </span>
            <span class="member-share-preview num">${selected && amount > 0 ? formatJPY(shareVal) : '—'}</span>
          </label>
        `;
      })
      .join('');

    grid.querySelectorAll<HTMLInputElement>('.equal-member-checkbox').forEach((cb) => {
      cb.addEventListener('change', () => {
        if (cb.checked) {
          modalState.selectedMemberIds.add(cb.value);
        } else {
          modalState.selectedMemberIds.delete(cb.value);
        }
        updateModalSplitUI();
      });
    });
  } else {
    const list = byId<HTMLDivElement>('custom-shares-list');
    // Only re-render inputs if participant set doesn't match DOM
    const existingInputs = list.querySelectorAll<HTMLInputElement>('.custom-share-input');
    if (existingInputs.length !== tripData.participants.length) {
      list.innerHTML = tripData.participants
        .map((p) => {
          const val = modalState.customShares[p.id] ?? 0;
          return `
            <div class="custom-share-row">
              <label for="custom-share-${escapeHtml(p.id)}">
                <span class="payer-dot" style="background:${escapeHtml(p.color)}"></span>
                <span>${escapeHtml(p.name)}</span>
              </label>
              <input
                type="number"
                id="custom-share-${escapeHtml(p.id)}"
                class="custom-share-input num"
                data-pid="${escapeHtml(p.id)}"
                min="0"
                step="1"
                value="${val}"
              />
            </div>
          `;
        })
        .join('');

      list.querySelectorAll<HTMLInputElement>('.custom-share-input').forEach((input) => {
        input.addEventListener('input', () => {
          const pid = input.dataset.pid!;
          const num = input.value.trim() === '' ? 0 : Number(input.value);
          modalState.customShares[pid] = Number.isFinite(num) ? Math.round(num) : 0;
          updateCustomRemainderBanner();
        });
      });
    } else {
      existingInputs.forEach((input) => {
        const pid = input.dataset.pid!;
        if (document.activeElement !== input) {
          input.value = String(modalState.customShares[pid] ?? 0);
        }
      });
    }
    updateCustomRemainderBanner();
  }
}

function updateCustomRemainderBanner(): void {
  if (!tripData) return;
  const amount = getModalAmount();
  const allocated = tripData.participants.reduce(
    (sum, p) => sum + (modalState.customShares[p.id] ?? 0),
    0
  );
  const remaining = amount - allocated;
  const banner = byId<HTMLSpanElement>('custom-remainder-banner');
  banner.classList.remove('balanced', 'under', 'over');

  if (amount > 0 && remaining === 0) {
    banner.textContent = `Balanced · ${formatJPY(allocated)} / ${formatJPY(amount)} ✓`;
    banner.classList.add('balanced');
  } else if (remaining > 0) {
    banner.textContent = `${formatJPY(remaining)} remaining (${formatJPY(allocated)} / ${formatJPY(amount)})`;
    banner.classList.add('under');
  } else if (remaining < 0) {
    banner.textContent = `Over by ${formatJPY(Math.abs(remaining))} (${formatJPY(allocated)} / ${formatJPY(amount)})`;
    banner.classList.add('over');
  } else {
    banner.textContent = `Allocated ${formatJPY(allocated)}`;
    banner.classList.add('under');
  }
}

function openExpenseModal(existing?: Expense): void {
  if (!tripData) return;
  clearModalErrors();

  modalState.editingId = existing?.id ?? null;
  modalState.splitMode = existing?.splitMode ?? 'equal';

  byId<HTMLHeadingElement>('modal-title').textContent = existing
    ? 'Edit Expense'
    : 'Add Expense';
  byId<HTMLButtonElement>('save-expense-btn').textContent = existing
    ? 'Save Changes'
    : 'Add Expense';
  byId<HTMLInputElement>('expense-id').value = existing?.id ?? '';
  byId<HTMLInputElement>('expense-desc').value = existing?.description ?? '';
  byId<HTMLInputElement>('expense-amount').value = existing ? String(existing.amount) : '';
  byId<HTMLSelectElement>('expense-category').value = existing?.category ?? 'Food';
  byId<HTMLInputElement>('expense-date').value =
    existing?.date ?? new Date().toISOString().slice(0, 10);

  const payerSelect = byId<HTMLSelectElement>('expense-payer');
  payerSelect.innerHTML = tripData.participants
    .map(
      (p) =>
        `<option value="${escapeHtml(p.id)}">${escapeHtml(p.name)}</option>`
    )
    .join('');
  payerSelect.value =
    existing?.payerId ?? tripData.participants[0]?.id ?? '';

  if (existing) {
    modalState.selectedMemberIds = new Set(existing.splitParticipantIds);
    modalState.customShares = {};
    for (const p of tripData.participants) {
      modalState.customShares[p.id] = existing.shares[p.id] ?? 0;
    }
  } else {
    modalState.selectedMemberIds = new Set(tripData.participants.map((p) => p.id));
    modalState.customShares = {};
    for (const p of tripData.participants) {
      modalState.customShares[p.id] = 0;
    }
  }

  byId<HTMLDivElement>('custom-shares-list').innerHTML = '';
  updateModalSplitUI();

  byId<HTMLDivElement>('expense-modal').classList.remove('hidden');
  byId<HTMLInputElement>('expense-desc').focus();
}

function closeExpenseModal(): void {
  byId<HTMLDivElement>('expense-modal').classList.add('hidden');
  modalState.editingId = null;
}

/* ==================== Event Wiring ==================== */

function wireEvents(): void {
  byId<HTMLButtonElement>('add-expense-btn').addEventListener('click', () => {
    openExpenseModal();
  });

  byId<HTMLButtonElement>('close-modal-btn').addEventListener('click', closeExpenseModal);
  byId<HTMLButtonElement>('cancel-modal-btn').addEventListener('click', closeExpenseModal);
  byId<HTMLDivElement>('expense-modal').addEventListener('click', (e) => {
    if (e.target === e.currentTarget) closeExpenseModal();
  });

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      const modal = byId<HTMLDivElement>('expense-modal');
      if (!modal.classList.contains('hidden')) {
        closeExpenseModal();
      }
    }
  });

  byId<HTMLSelectElement>('filter-payer').addEventListener('change', (e) => {
    filterState.payerId = (e.target as HTMLSelectElement).value;
    renderAll();
  });

  byId<HTMLButtonElement>('clear-filters-btn').addEventListener('click', () => {
    filterState.category = 'ALL';
    filterState.payerId = 'ALL';
    renderAll();
  });

  byId<HTMLButtonElement>('theme-toggle').addEventListener('click', () => {
    if (!tripData) return;
    tripData.theme = tripData.theme === 'dark' ? 'light' : 'dark';
    applyTheme(tripData.theme);
    void persistTrip();
  });

  byId<HTMLButtonElement>('reset-sample-btn').addEventListener('click', async () => {
    tripData = await window.splittripAPI.resetTrip();
    filterState.category = 'ALL';
    filterState.payerId = 'ALL';
    renderAll();
    showToast('Restored Kyoto Weekend sample trip');
  });

  byId<HTMLButtonElement>('copy-summary-btn').addEventListener('click', async () => {
    if (!tripData) return;
    const balances = computeBalances(tripData);
    const transfers = computeMinimumTransfers(balances);
    const text = formatSettlementSummary(tripData, balances, transfers);
    await window.splittripAPI.copyText(text);

    const btn = byId<HTMLButtonElement>('copy-summary-btn');
    const label = byId<HTMLSpanElement>('copy-summary-label');
    btn.classList.add('copied');
    label.textContent = 'Copied!';
    showToast('Settlement summary copied to clipboard');

    if (copyResetTimer !== null) window.clearTimeout(copyResetTimer);
    copyResetTimer = window.setTimeout(() => {
      btn.classList.remove('copied');
      label.textContent = 'Copy Summary';
      copyResetTimer = null;
    }, 2000);
  });

  // Add Participant Form
  byId<HTMLFormElement>('add-participant-form').addEventListener('submit', (e) => {
    e.preventDefault();
    if (!tripData) return;
    const input = byId<HTMLInputElement>('new-participant-name');
    const errorEl = byId<HTMLParagraphElement>('participant-error');
    const rawName = input.value;
    const err = validateParticipantName(rawName, tripData.participants);

    if (err) {
      errorEl.textContent = err;
      errorEl.classList.remove('hidden');
      input.focus();
      return;
    }

    errorEl.classList.add('hidden');
    const name = rawName.trim();
    tripData.participants.push({
      id: `p_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`,
      name,
      color: pickParticipantColor(tripData.participants.length),
    });
    input.value = '';
    void persistTrip();
    renderAll();
    showToast(`Added ${name}`);
  });

  byId<HTMLInputElement>('new-participant-name').addEventListener('input', () => {
    byId<HTMLParagraphElement>('participant-error').classList.add('hidden');
  });

  // Modal Split Controls
  byId<HTMLInputElement>('expense-amount').addEventListener('input', () => {
    updateModalSplitUI();
  });

  byId<HTMLButtonElement>('mode-equal-btn').addEventListener('click', () => {
    modalState.splitMode = 'equal';
    updateModalSplitUI();
  });

  byId<HTMLButtonElement>('mode-custom-btn').addEventListener('click', () => {
    if (!tripData) return;
    modalState.splitMode = 'custom';
    const currentSum = Object.values(modalState.customShares).reduce((a, b) => a + b, 0);
    const amount = getModalAmount();
    if (currentSum === 0 && amount > 0) {
      const ids =
        modalState.selectedMemberIds.size > 0
          ? tripData.participants
              .map((p) => p.id)
              .filter((id) => modalState.selectedMemberIds.has(id))
          : tripData.participants.map((p) => p.id);
      const equal = computeEqualShares(amount, ids);
      for (const p of tripData.participants) {
        modalState.customShares[p.id] = equal[p.id] ?? 0;
      }
    }
    byId<HTMLDivElement>('custom-shares-list').innerHTML = '';
    updateModalSplitUI();
  });

  byId<HTMLButtonElement>('select-all-members-btn').addEventListener('click', () => {
    if (!tripData) return;
    modalState.selectedMemberIds = new Set(tripData.participants.map((p) => p.id));
    updateModalSplitUI();
  });

  byId<HTMLButtonElement>('fill-equal-custom-btn').addEventListener('click', () => {
    if (!tripData) return;
    const amount = getModalAmount();
    const equal = computeEqualShares(
      amount,
      tripData.participants.map((p) => p.id)
    );
    for (const p of tripData.participants) {
      modalState.customShares[p.id] = equal[p.id] ?? 0;
    }
    byId<HTMLDivElement>('custom-shares-list').innerHTML = '';
    updateModalSplitUI();
  });

  // Submit Expense Form
  byId<HTMLFormElement>('expense-form').addEventListener('submit', (e) => {
    e.preventDefault();
    if (!tripData) return;

    const rawAmount = byId<HTMLInputElement>('expense-amount').value.trim();
    const parsedAmount = rawAmount === '' ? NaN : Number(rawAmount);

    const draft = {
      id: modalState.editingId ?? undefined,
      description: byId<HTMLInputElement>('expense-desc').value,
      amount: parsedAmount,
      category: byId<HTMLSelectElement>('expense-category').value as ExpenseCategory,
      payerId: byId<HTMLSelectElement>('expense-payer').value,
      splitMode: modalState.splitMode,
      splitParticipantIds: Array.from(modalState.selectedMemberIds),
      customShares: { ...modalState.customShares },
      date: byId<HTMLInputElement>('expense-date').value,
    };

    const result = validateAndBuildExpense(
      draft,
      tripData.participants,
      `exp_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`
    );

    showModalError('err-desc', result.errors.description);
    showModalError('err-amount', result.errors.amount);
    showModalError('err-payer', result.errors.payerId);
    showModalError('err-split', result.errors.split);

    if (!result.valid || !result.expense) {
      return;
    }

    if (modalState.editingId) {
      tripData.expenses = tripData.expenses.map((exp) =>
        exp.id === modalState.editingId ? result.expense! : exp
      );
      showToast(`Updated "${result.expense.description}"`);
    } else {
      tripData.expenses.unshift(result.expense);
      showToast(`Added "${result.expense.description}"`);
    }

    void persistTrip();
    closeExpenseModal();
    renderAll();
  });
}

async function init(): Promise<void> {
  wireEvents();
  tripData = await window.splittripAPI.loadTrip();
  renderAll();
}

void init();
