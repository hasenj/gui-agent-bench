import {
  avatarColor,
  escapeHtml,
  formatJpy,
  formatSignedJpy,
  initials,
} from "../lib/format";
import { filterExpenses } from "../lib/split";
import {
  CATEGORIES,
  type AppSnapshot,
  type Category,
  type ExpenseView,
} from "../types";

export interface UiViewState {
  categoryFilter: Category | "All";
  payerFilter: string;
  participantDraft: string;
  participantError: string | null;
  copiedRecently: boolean;
}

const ICON_PLUS = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M8 3v10M3 8h10"/></svg>`;
const ICON_SUN = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><circle cx="8" cy="8" r="3"/><path d="M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5M3.4 3.4l1.1 1.1M11.5 11.5l1.1 1.1M12.6 3.4l-1.1 1.1M4.5 11.5l-1.1 1.1"/></svg>`;
const ICON_MOON = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M13.5 9.8A5.8 5.8 0 0 1 6.2 2.5a5.8 5.8 0 1 0 7.3 7.3Z"/></svg>`;
const ICON_RESET = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 8a5.5 5.5 0 1 0 1.4-3.7L2.5 5.8"/><path d="M2.5 2.5v3.3h3.3"/></svg>`;
const ICON_COPY = `<svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><rect x="5.5" y="5.5" width="8" height="8" rx="1.5"/><path d="M3.5 10.5h-1a1 1 0 0 1-1-1v-7a1 1 0 0 1 1-1h7a1 1 0 0 1 1 1v1"/></svg>`;
const ICON_CHECK = `<svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 8.5l3.2 3.2L13 4.8"/></svg>`;
const ICON_EDIT = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M11.3 2.7a1.5 1.5 0 0 1 2.1 2.1L5.8 12.4 2.5 13.5l1.1-3.3 7.7-7.5Z"/></svg>`;
const ICON_TRASH = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 4.2h11M6 4.2V2.8a.8.8 0 0 1 .8-.8h2.4a.8.8 0 0 1 .8.8v1.4M12 4.2l-.7 9a1 1 0 0 1-1 .8H5.7a1 1 0 0 1-1-.8l-.7-9"/></svg>`;
const ICON_X = `<svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M4 4l8 8M12 4l-8 8"/></svg>`;

function describeSplit(exp: ExpenseView, totalParticipants: number): string {
  if (exp.split.type === "equal") {
    const count = exp.split.participants.length;
    if (count === totalParticipants) {
      return `Equal · all ${count}`;
    }
    return `Equal · ${count} ${count === 1 ? "person" : "people"}`;
  }
  const activeCount = Object.values(exp.split.shares).filter((v) => v > 0).length;
  return `Custom · ${activeCount} ${activeCount === 1 ? "person" : "people"}`;
}

export function renderMainApp(snapshot: AppSnapshot, ui: UiViewState): string {
  const isDark = snapshot.theme === "dark";
  const maxAbsNet = Math.max(
    1,
    ...snapshot.balances.map((b) => Math.abs(b.net_balance))
  );

  const filtered = filterExpenses(
    snapshot.expenses,
    ui.categoryFilter,
    ui.payerFilter
  );
  const filteredTotal = filtered.reduce((acc, e) => acc + e.amount, 0);
  const isFiltered = ui.categoryFilter !== "All" || ui.payerFilter !== "All";

  const balanceRowsHtml = snapshot.balances
    .map((b) => {
      const pct = Math.min(100, Math.round((Math.abs(b.net_balance) / maxAbsNet) * 100));
      const halfPct = (pct / 2).toFixed(2);
      const tone =
        b.net_balance > 0 ? "positive" : b.net_balance < 0 ? "negative" : "settled";
      const netLabel =
        b.net_balance === 0 ? "Settled" : formatSignedJpy(b.net_balance);

      return `
        <div class="balance-row">
          <div class="balance-top">
            <div class="person-ident">
              <span class="avatar" style="background:${avatarColor(b.name)}">${escapeHtml(initials(b.name))}</span>
              <span class="person-name">${escapeHtml(b.name)}</span>
            </div>
            <span class="net-pill ${tone} tabular">${netLabel}</span>
          </div>
          <div class="balance-track" aria-label="${escapeHtml(b.name)} net balance ${netLabel}">
            <div class="balance-zero"></div>
            ${
              b.net_balance !== 0
                ? `<div class="balance-fill ${tone}" style="width:${halfPct}%"></div>`
                : ""
            }
          </div>
          <div class="balance-sub tabular">
            <span>Paid ${formatJpy(b.total_paid)}</span>
            <span>Share ${formatJpy(b.fair_share)}</span>
          </div>
        </div>
      `;
    })
    .join("");

  const transfersHtml =
    snapshot.transfers.length === 0
      ? `<div class="settled-banner">${ICON_CHECK} Everyone is settled up — no transfers needed.</div>`
      : `<div class="transfer-list">
          ${snapshot.transfers
            .map(
              (t) => `
              <div class="transfer-row">
                <div class="transfer-parties">
                  <span class="avatar avatar-sm" style="background:${avatarColor(t.from_name)}">${escapeHtml(initials(t.from_name))}</span>
                  <span>${escapeHtml(t.from_name)}</span>
                  <span class="transfer-arrow" aria-hidden="true">→</span>
                  <span class="avatar avatar-sm" style="background:${avatarColor(t.to_name)}">${escapeHtml(initials(t.to_name))}</span>
                  <span>${escapeHtml(t.to_name)}</span>
                </div>
                <span class="transfer-amount tabular">${formatJpy(t.amount)}</span>
              </div>
            `
            )
            .join("")}
        </div>`;

  const participantsHtml = snapshot.participants
    .map((p) => {
      const countText =
        p.expense_count === 0
          ? "No expenses"
          : `${p.expense_count} ${p.expense_count === 1 ? "expense" : "expenses"}`;
      const removeTitle = p.can_remove
        ? `Remove ${p.name}`
        : `${p.name} is referenced in ${countText} and cannot be removed`;

      return `
        <div class="participant-row">
          <div class="person-ident">
            <span class="avatar avatar-sm" style="background:${avatarColor(p.name)}">${escapeHtml(initials(p.name))}</span>
            <span class="person-name">${escapeHtml(p.name)}</span>
          </div>
          <span class="participant-meta tabular">${countText}</span>
          <button
            type="button"
            class="btn-icon danger"
            data-action="remove-participant"
            data-id="${escapeHtml(p.id)}"
            title="${escapeHtml(removeTitle)}"
            aria-label="${escapeHtml(removeTitle)}"
            ${p.can_remove ? "" : "disabled"}
          >${ICON_X}</button>
        </div>
      `;
    })
    .join("");

  const categoryPillsHtml = (["All", ...CATEGORIES] as const)
    .map(
      (cat) => `
      <button
        type="button"
        class="filter-pill ${ui.categoryFilter === cat ? "active" : ""}"
        data-action="filter-category"
        data-category="${cat}"
      >${cat}</button>
    `
    )
    .join("");

  const payerOptionsHtml = [
    `<option value="All" ${ui.payerFilter === "All" ? "selected" : ""}>All payers</option>`,
    ...snapshot.participants.map(
      (p) =>
        `<option value="${escapeHtml(p.id)}" ${ui.payerFilter === p.id ? "selected" : ""}>${escapeHtml(p.name)}</option>`
    ),
  ].join("");

  const expensesContentHtml =
    filtered.length === 0
      ? `
        <div class="empty-state">
          <h3>${isFiltered ? "No matching expenses" : "No expenses recorded yet"}</h3>
          <p>${
            isFiltered
              ? "Try switching the category or payer filter."
              : "Add your first trip expense to see live balances and settlements."
          }</p>
          ${
            isFiltered
              ? `<button type="button" class="btn btn-secondary btn-sm" data-action="clear-filters">Clear filters</button>`
              : `<button type="button" class="btn btn-primary btn-sm" data-action="open-add-expense">${ICON_PLUS} Add Expense</button>`
          }
        </div>
      `
      : `
        <table class="expense-table">
          <thead>
            <tr>
              <th>Expense</th>
              <th>Category</th>
              <th>Paid by</th>
              <th class="num">Amount</th>
              <th class="num">Actions</th>
            </tr>
          </thead>
          <tbody>
            ${filtered
              .map(
                (exp) => `
                <tr>
                  <td>
                    <div class="expense-desc">${escapeHtml(exp.description)}</div>
                    <div class="expense-sub">
                      <span class="split-tag">${escapeHtml(describeSplit(exp, snapshot.participants.length))}</span>
                      <span>${escapeHtml(exp.created_at)}</span>
                    </div>
                  </td>
                  <td>
                    <span class="cat-badge cat-${exp.category}">${exp.category}</span>
                  </td>
                  <td>
                    <span class="payer-cell">
                      <span class="avatar avatar-sm" style="background:${avatarColor(exp.payer_name)}">${escapeHtml(initials(exp.payer_name))}</span>
                      <span>${escapeHtml(exp.payer_name)}</span>
                    </span>
                  </td>
                  <td class="num amount-cell tabular">${formatJpy(exp.amount)}</td>
                  <td class="num">
                    <span class="row-actions">
                      <button
                        type="button"
                        class="btn-icon"
                        data-action="edit-expense"
                        data-id="${escapeHtml(exp.id)}"
                        title="Edit expense"
                        aria-label="Edit ${escapeHtml(exp.description)}"
                      >${ICON_EDIT}</button>
                      <button
                        type="button"
                        class="btn-icon danger"
                        data-action="delete-expense"
                        data-id="${escapeHtml(exp.id)}"
                        title="Delete expense"
                        aria-label="Delete ${escapeHtml(exp.description)}"
                      >${ICON_TRASH}</button>
                    </span>
                  </td>
                </tr>
              `
              )
              .join("")}
          </tbody>
        </table>
      `;

  return `
    <div class="app-shell">
      <header class="topbar">
        <div class="brand-group">
          <div class="brand-mark" aria-hidden="true">¥</div>
          <div class="brand-meta">
            <div class="brand-title-row">
              <h1 class="brand-title">${escapeHtml(snapshot.trip_name)}</h1>
              <span class="trip-pill">${escapeHtml(snapshot.currency)} · Offline</span>
            </div>
            <div class="brand-subtitle tabular">
              Total ${formatJpy(snapshot.total_spent)} across ${snapshot.expenses.length} ${
                snapshot.expenses.length === 1 ? "expense" : "expenses"
              } · ${snapshot.participants.length} ${
                snapshot.participants.length === 1 ? "traveler" : "travelers"
              }
            </div>
          </div>
        </div>
        <div class="topbar-actions">
          <button
            type="button"
            class="theme-toggle"
            data-action="toggle-theme"
            title="Switch to ${isDark ? "light" : "dark"} mode"
            aria-label="Switch to ${isDark ? "light" : "dark"} mode"
          >
            ${isDark ? ICON_SUN : ICON_MOON}
            <span>${isDark ? "Light" : "Dark"}</span>
          </button>
          <button
            type="button"
            class="btn btn-secondary btn-sm"
            data-action="open-reset"
            title="Restore Kyoto Weekend sample trip"
          >
            ${ICON_RESET}
            <span>Reset Sample</span>
          </button>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            data-action="open-add-expense"
            ${snapshot.participants.length === 0 ? "disabled" : ""}
          >
            ${ICON_PLUS}
            <span>Add Expense</span>
          </button>
        </div>
      </header>

      <main class="workspace">
        <section class="left-column" aria-label="Trip summary and settlements">
          <article class="card">
            <div class="card-header">
              <div class="card-title-group">
                <h2 class="card-title">Balances</h2>
              </div>
              <div class="balance-legend">
                <span><i class="legend-dot neg"></i>Owes</span>
                <span><i class="legend-dot pos"></i>Owed</span>
              </div>
            </div>
            <div class="card-body">
              <div class="balance-list">
                ${balanceRowsHtml || `<div class="empty-state"><p>Add participants to track balances.</p></div>`}
              </div>
            </div>
          </article>

          <article class="card">
            <div class="card-header">
              <div class="card-title-group">
                <h2 class="card-title">Settlement Plan</h2>
                <span class="count-badge tabular">${
                  snapshot.transfers.length === 0
                    ? "Settled"
                    : `${snapshot.transfers.length} ${
                        snapshot.transfers.length === 1 ? "transfer" : "transfers"
                      }`
                }</span>
              </div>
              <button
                type="button"
                class="btn btn-secondary btn-sm ${ui.copiedRecently ? "btn-copied" : ""}"
                data-action="copy-summary"
              >
                ${ui.copiedRecently ? ICON_CHECK : ICON_COPY}
                <span>${ui.copiedRecently ? "Copied" : "Copy Summary"}</span>
              </button>
            </div>
            <div class="card-body">
              ${transfersHtml}
            </div>
          </article>

          <article class="card">
            <div class="card-header">
              <div class="card-title-group">
                <h2 class="card-title">Participants</h2>
                <span class="count-badge tabular">${snapshot.participants.length}</span>
              </div>
            </div>
            <div class="card-body">
              <div class="participant-list">
                ${participantsHtml}
              </div>
              <form class="add-person-form" id="add-participant-form" novalidate>
                <input
                  type="text"
                  id="participant-name-input"
                  class="input"
                  placeholder="Add traveler name..."
                  maxlength="36"
                  value="${escapeHtml(ui.participantDraft)}"
                  aria-label="New participant name"
                />
                <button type="submit" class="btn btn-secondary btn-sm">Add</button>
              </form>
              ${
                ui.participantError
                  ? `<div class="inline-error" role="alert">${escapeHtml(ui.participantError)}</div>`
                  : ""
              }
            </div>
          </article>
        </section>

        <section class="right-column" aria-label="Trip expenses">
          <article class="card expenses-card">
            <div class="card-header">
              <div class="card-title-group">
                <h2 class="card-title">Expenses</h2>
                <span class="count-badge tabular">${
                  isFiltered
                    ? `${filtered.length} of ${snapshot.expenses.length}`
                    : `${snapshot.expenses.length}`
                }</span>
              </div>
              <span class="expenses-subtotal tabular">${
                isFiltered
                  ? `Filtered: ${formatJpy(filteredTotal)}`
                  : `Total: ${formatJpy(snapshot.total_spent)}`
              }</span>
            </div>

            <div class="filter-bar">
              <div class="category-pills" role="group" aria-label="Filter by category">
                ${categoryPillsHtml}
              </div>
              <label class="payer-filter-wrap">
                <span>Payer:</span>
                <select id="payer-filter-select" class="select-sm" aria-label="Filter by payer">
                  ${payerOptionsHtml}
                </select>
              </label>
            </div>

            <div class="expense-scroll">
              ${expensesContentHtml}
            </div>
          </article>
        </section>
      </main>
    </div>
  `;
}
