import { escapeHtml, formatJpy } from "../lib/format";
import {
  computeCustomRemainder,
  computeEqualSharesPreview,
  parseNonNegativeInt,
  parsePositiveInt,
} from "../lib/split";
import {
  CATEGORIES,
  type AppSnapshot,
  type Category,
  type ExpenseInput,
  type ExpenseView,
} from "../types";

export interface ExpenseModalState {
  mode: "add" | "edit";
  expenseId: string | null;
  description: string;
  amountText: string;
  category: Category;
  payerId: string;
  splitType: "equal" | "custom";
  selectedIds: Set<string>;
  customRaw: Record<string, string>;
  error: string | null;
  submitting: boolean;
}

export function createExpenseModalState(
  snapshot: AppSnapshot,
  editing?: ExpenseView
): ExpenseModalState {
  const allIds = snapshot.participants.map((p) => p.id);
  if (!editing) {
    const customRaw: Record<string, string> = {};
    for (const id of allIds) customRaw[id] = "";
    return {
      mode: "add",
      expenseId: null,
      description: "",
      amountText: "",
      category: "Food",
      payerId: allIds[0] ?? "",
      splitType: "equal",
      selectedIds: new Set(allIds),
      customRaw,
      error: null,
      submitting: false,
    };
  }

  const customRaw: Record<string, string> = {};
  for (const id of allIds) {
    const val = editing.resolved_shares[id] ?? 0;
    customRaw[id] = val > 0 ? String(val) : "";
  }

  const selectedIds =
    editing.split.type === "equal"
      ? new Set(editing.split.participants)
      : new Set(
          Object.entries(editing.split.shares)
            .filter(([, v]) => v > 0)
            .map(([k]) => k)
        );

  return {
    mode: "edit",
    expenseId: editing.id,
    description: editing.description,
    amountText: String(editing.amount),
    category: editing.category,
    payerId: editing.payer_id,
    splitType: editing.split.type,
    selectedIds: selectedIds.size > 0 ? selectedIds : new Set(allIds),
    customRaw,
    error: null,
    submitting: false,
  };
}

export function renderExpenseModal(
  snapshot: AppSnapshot,
  state: ExpenseModalState
): string {
  const categoryOptions = CATEGORIES.map(
    (cat) =>
      `<option value="${cat}" ${state.category === cat ? "selected" : ""}>${cat}</option>`
  ).join("");

  const payerOptions = snapshot.participants
    .map(
      (p) =>
        `<option value="${escapeHtml(p.id)}" ${state.payerId === p.id ? "selected" : ""}>${escapeHtml(p.name)}</option>`
    )
    .join("");

  const splitSectionHtml =
    state.splitType === "equal"
      ? renderEqualSplitSection(snapshot, state)
      : renderCustomSplitSection(snapshot, state);

  return `
    <div class="modal-backdrop" data-action="close-modal-backdrop">
      <div class="modal-panel" role="dialog" aria-modal="true" aria-labelledby="expense-modal-title">
        <div class="modal-header">
          <h2 class="modal-title" id="expense-modal-title">
            ${state.mode === "add" ? "Add Expense" : "Edit Expense"}
          </h2>
          <button type="button" class="btn-icon" data-action="close-modal" aria-label="Close">✕</button>
        </div>

        <form id="expense-modal-form" novalidate>
          <div class="modal-body">
            ${
              state.error
                ? `<div class="error-banner" role="alert">${escapeHtml(state.error)}</div>`
                : ""
            }

            <div class="field">
              <label class="field-label" for="exp-description">Description</label>
              <input
                type="text"
                id="exp-description"
                class="input"
                placeholder="e.g., Ramen lunch near Gion"
                maxlength="120"
                value="${escapeHtml(state.description)}"
                required
              />
            </div>

            <div class="form-grid">
              <div class="field">
                <label class="field-label" for="exp-amount">Amount (JPY)</label>
                <input
                  type="text"
                  inputmode="numeric"
                  id="exp-amount"
                  class="input tabular"
                  placeholder="e.g., 4800"
                  value="${escapeHtml(state.amountText)}"
                  required
                />
              </div>

              <div class="field">
                <label class="field-label" for="exp-category">Category</label>
                <select id="exp-category" class="input">
                  ${categoryOptions}
                </select>
              </div>
            </div>

            <div class="field">
              <label class="field-label" for="exp-payer">Paid by</label>
              <select id="exp-payer" class="input">
                ${payerOptions}
              </select>
            </div>

            <div class="field">
              <span class="field-label">Split Mode</span>
              <div class="segmented" role="tablist">
                <button
                  type="button"
                  role="tab"
                  aria-selected="${state.splitType === "equal"}"
                  class="segmented-btn ${state.splitType === "equal" ? "active" : ""}"
                  data-action="set-split-mode"
                  data-mode="equal"
                >Equal Split</button>
                <button
                  type="button"
                  role="tab"
                  aria-selected="${state.splitType === "custom"}"
                  class="segmented-btn ${state.splitType === "custom" ? "active" : ""}"
                  data-action="set-split-mode"
                  data-mode="custom"
                >Custom Amounts</button>
              </div>
            </div>

            <div id="split-section-container">
              ${splitSectionHtml}
            </div>
          </div>

          <div class="modal-footer">
            <button type="button" class="btn btn-secondary" data-action="close-modal">Cancel</button>
            <button
              type="submit"
              class="btn btn-primary"
              id="expense-submit-btn"
              ${state.submitting ? "disabled" : ""}
            >
              ${state.mode === "add" ? "Add Expense" : "Save Changes"}
            </button>
          </div>
        </form>
      </div>
    </div>
  `;
}

export function renderEqualSplitSection(
  snapshot: AppSnapshot,
  state: ExpenseModalState
): string {
  const parsedAmount = parsePositiveInt(state.amountText) ?? 0;
  const orderedSelected = snapshot.participants
    .map((p) => p.id)
    .filter((id) => state.selectedIds.has(id));
  const preview = computeEqualSharesPreview(parsedAmount, orderedSelected);

  const allSelected = orderedSelected.length === snapshot.participants.length;

  return `
    <div class="split-box">
      <div class="split-box-header">
        <span>Split equally among <strong class="tabular">${orderedSelected.length}</strong> ${
          orderedSelected.length === 1 ? "person" : "people"
        }</span>
        <button type="button" class="btn btn-ghost btn-sm" data-action="toggle-select-all">
          ${allSelected ? "Select payer only" : "Select all"}
        </button>
      </div>
      ${snapshot.participants
        .map((p) => {
          const checked = state.selectedIds.has(p.id);
          const share = checked ? (preview[p.id] ?? 0) : 0;
          return `
            <div class="split-member-row">
              <label class="split-check-label">
                <input
                  type="checkbox"
                  data-action="toggle-equal-member"
                  data-id="${escapeHtml(p.id)}"
                  ${checked ? "checked" : ""}
                />
                <span>${escapeHtml(p.name)}</span>
              </label>
              <span class="split-preview-amt tabular" data-preview-id="${escapeHtml(p.id)}">
                ${checked && parsedAmount > 0 ? formatJpy(share) : "—"}
              </span>
            </div>
          `;
        })
        .join("")}
    </div>
  `;
}

export function renderCustomSplitSection(
  snapshot: AppSnapshot,
  state: ExpenseModalState
): string {
  const remainderHtml = renderRemainderBannerHtml(snapshot, state);

  return `
    <div class="split-box">
      <div class="split-box-header">
        <span>Enter each person's exact JPY share</span>
        <button type="button" class="btn btn-ghost btn-sm" data-action="prefill-equal-custom">
          Fill equally
        </button>
      </div>
      ${snapshot.participants
        .map(
          (p) => `
          <div class="split-member-row">
            <label for="custom-share-${escapeHtml(p.id)}" style="font-weight:500;font-size:13px;">
              ${escapeHtml(p.name)}
            </label>
            <input
              type="text"
              inputmode="numeric"
              id="custom-share-${escapeHtml(p.id)}"
              class="input custom-share-input tabular"
              data-custom-share-id="${escapeHtml(p.id)}"
              placeholder="0"
              value="${escapeHtml(state.customRaw[p.id] ?? "")}"
            />
          </div>
        `
        )
        .join("")}
      <div id="custom-remainder-slot">
        ${remainderHtml}
      </div>
    </div>
  `;
}

export function renderRemainderBannerHtml(
  snapshot: AppSnapshot,
  state: ExpenseModalState
): string {
  const totalAmount = parsePositiveInt(state.amountText) ?? 0;
  const parsedShares: Record<string, number> = {};
  let hasInvalidField = false;

  for (const p of snapshot.participants) {
    const val = parseNonNegativeInt(state.customRaw[p.id] ?? "");
    if (Number.isNaN(val)) {
      hasInvalidField = true;
    } else {
      parsedShares[p.id] = val;
    }
  }

  if (hasInvalidField) {
    return `<div class="remainder-bar over tabular"><span>Invalid share entered</span><span>Use whole yen numbers</span></div>`;
  }

  const check = computeCustomRemainder(totalAmount, parsedShares);
  if (check.status === "empty") {
    return `<div class="remainder-bar empty tabular"><span>Enter a total amount above</span><span>Assigned ${formatJpy(check.assigned)}</span></div>`;
  }
  if (check.status === "exact") {
    return `<div class="remainder-bar exact tabular"><span>Assigned ${formatJpy(check.assigned)} / ${formatJpy(totalAmount)}</span><span>Exact match ✓</span></div>`;
  }
  if (check.status === "under") {
    return `<div class="remainder-bar under tabular"><span>Assigned ${formatJpy(check.assigned)} / ${formatJpy(totalAmount)}</span><span>${formatJpy(check.remaining)} remaining</span></div>`;
  }
  return `<div class="remainder-bar over tabular"><span>Assigned ${formatJpy(check.assigned)} / ${formatJpy(totalAmount)}</span><span>Over by ${formatJpy(Math.abs(check.remaining))}</span></div>`;
}

export function validateModalToInput(
  snapshot: AppSnapshot,
  state: ExpenseModalState
): { ok: true; input: ExpenseInput } | { ok: false; error: string } {
  const description = state.description.trim();
  if (!description) {
    return { ok: false, error: "Please enter a description for this expense." };
  }
  const amount = parsePositiveInt(state.amountText);
  if (amount === null) {
    return { ok: false, error: "Please enter a valid positive whole-yen amount." };
  }
  if (!snapshot.participants.some((p) => p.id === state.payerId)) {
    return { ok: false, error: "Please select who paid for this expense." };
  }

  if (state.splitType === "equal") {
    const selected = snapshot.participants
      .map((p) => p.id)
      .filter((id) => state.selectedIds.has(id));
    if (selected.length === 0) {
      return { ok: false, error: "Select at least one person for an equal split." };
    }
    return {
      ok: true,
      input: {
        description,
        amount,
        category: state.category,
        payer_id: state.payerId,
        split: { type: "equal", participants: selected },
      },
    };
  }

  const shares: Record<string, number> = {};
  for (const p of snapshot.participants) {
    const val = parseNonNegativeInt(state.customRaw[p.id] ?? "");
    if (Number.isNaN(val) || val < 0) {
      return {
        ok: false,
        error: `Please enter a valid whole number for ${p.name}'s share.`,
      };
    }
    if (val > 0) {
      shares[p.id] = val;
    }
  }

  const check = computeCustomRemainder(amount, shares);
  if (check.status !== "exact") {
    if (check.remaining > 0) {
      return {
        ok: false,
        error: `Custom shares are short by ${formatJpy(check.remaining)} (must total ${formatJpy(amount)}).`,
      };
    }
    return {
      ok: false,
      error: `Custom shares exceed the total by ${formatJpy(Math.abs(check.remaining))} (must total ${formatJpy(amount)}).`,
    };
  }

  return {
    ok: true,
    input: {
      description,
      amount,
      category: state.category,
      payer_id: state.payerId,
      split: { type: "custom", shares },
    },
  };
}

export function renderResetConfirmModal(): string {
  return `
    <div class="modal-backdrop" data-action="close-modal-backdrop">
      <div class="modal-panel modal-sm" role="dialog" aria-modal="true" aria-labelledby="reset-modal-title">
        <div class="modal-header">
          <h2 class="modal-title" id="reset-modal-title">Reset Sample Trip?</h2>
          <button type="button" class="btn-icon" data-action="close-modal" aria-label="Close">✕</button>
        </div>
        <div class="modal-body">
          <p style="margin:0;color:var(--text-secondary);">
            This replaces your current participants and expenses with the seeded
            <strong>Kyoto Weekend</strong> sample trip (4 travelers, 6 expenses in JPY).
          </p>
        </div>
        <div class="modal-footer">
          <button type="button" class="btn btn-secondary" data-action="close-modal">Cancel</button>
          <button type="button" class="btn btn-danger" data-action="confirm-reset">Reset to Sample</button>
        </div>
      </div>
    </div>
  `;
}
