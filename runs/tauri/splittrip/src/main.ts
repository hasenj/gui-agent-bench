import "./styles.css";
import { api } from "./api";
import { computeEqualSharesPreview, parsePositiveInt } from "./lib/split";
import { formatJpy } from "./lib/format";
import type { AppSnapshot, Category } from "./types";
import { renderMainApp, type UiViewState } from "./ui/render";
import {
  createExpenseModalState,
  renderExpenseModal,
  renderRemainderBannerHtml,
  renderResetConfirmModal,
  validateModalToInput,
  type ExpenseModalState,
} from "./ui/modal";

let snapshot: AppSnapshot | null = null;
const ui: UiViewState = {
  categoryFilter: "All",
  payerFilter: "All",
  participantDraft: "",
  participantError: null,
  copiedRecently: false,
};

let expenseModal: ExpenseModalState | null = null;
let resetModalOpen = false;
let toastTimer: number | null = null;
let copyTimer: number | null = null;

const appRoot = document.getElementById("app")!;
const mainRoot = document.createElement("div");
const modalRoot = document.createElement("div");
const toastEl = document.createElement("div");
toastEl.className = "toast";
toastEl.setAttribute("role", "status");
toastEl.setAttribute("aria-live", "polite");

appRoot.append(mainRoot, modalRoot, toastEl);

function showToast(message: string): void {
  toastEl.textContent = message;
  toastEl.classList.add("visible");
  if (toastTimer !== null) {
    window.clearTimeout(toastTimer);
  }
  toastTimer = window.setTimeout(() => {
    toastEl.classList.remove("visible");
    toastTimer = null;
  }, 2400);
}

function applyTheme(): void {
  if (!snapshot) return;
  document.documentElement.dataset.theme = snapshot.theme;
}

function renderMain(): void {
  if (!snapshot) return;
  applyTheme();
  // Reset payer filter if that participant was removed
  if (
    ui.payerFilter !== "All" &&
    !snapshot.participants.some((p) => p.id === ui.payerFilter)
  ) {
    ui.payerFilter = "All";
  }
  mainRoot.innerHTML = renderMainApp(snapshot, ui);
}

function renderModal(): void {
  if (!snapshot) return;
  if (expenseModal) {
    modalRoot.innerHTML = renderExpenseModal(snapshot, expenseModal);
  } else if (resetModalOpen) {
    modalRoot.innerHTML = renderResetConfirmModal();
  } else {
    modalRoot.innerHTML = "";
  }
}

function updateLiveSplitIndicators(): void {
  if (!snapshot || !expenseModal) return;

  if (expenseModal.splitType === "equal") {
    const parsedAmount = parsePositiveInt(expenseModal.amountText) ?? 0;
    const orderedSelected = snapshot.participants
      .map((p) => p.id)
      .filter((id) => expenseModal!.selectedIds.has(id));
    const preview = computeEqualSharesPreview(parsedAmount, orderedSelected);

    for (const p of snapshot.participants) {
      const el = modalRoot.querySelector<HTMLElement>(
        `[data-preview-id="${CSS.escape(p.id)}"]`
      );
      if (el) {
        const checked = expenseModal.selectedIds.has(p.id);
        el.textContent =
          checked && parsedAmount > 0 ? formatJpy(preview[p.id] ?? 0) : "—";
      }
    }
  } else {
    const slot = modalRoot.querySelector("#custom-remainder-slot");
    if (slot) {
      slot.innerHTML = renderRemainderBannerHtml(snapshot, expenseModal);
    }
  }
}

function closeModals(): void {
  expenseModal = null;
  resetModalOpen = false;
  renderModal();
}

function formatError(err: unknown): string {
  if (typeof err === "string") return err;
  if (err instanceof Error) return err.message;
  return "Something went wrong.";
}

// Delegated event handling on main workspace
mainRoot.addEventListener("click", async (event) => {
  const target = (event.target as HTMLElement).closest<HTMLElement>("[data-action]");
  if (!target || !snapshot) return;

  const action = target.dataset.action;

  if (action === "toggle-theme") {
    const nextTheme = snapshot.theme === "dark" ? "light" : "dark";
    try {
      snapshot = await api.setTheme(nextTheme);
      renderMain();
    } catch (err) {
      showToast(formatError(err));
    }
    return;
  }

  if (action === "open-add-expense") {
    expenseModal = createExpenseModalState(snapshot);
    resetModalOpen = false;
    renderModal();
    modalRoot.querySelector<HTMLInputElement>("#exp-description")?.focus();
    return;
  }

  if (action === "edit-expense") {
    const id = target.dataset.id;
    const found = snapshot.expenses.find((e) => e.id === id);
    if (!found) return;
    expenseModal = createExpenseModalState(snapshot, found);
    resetModalOpen = false;
    renderModal();
    modalRoot.querySelector<HTMLInputElement>("#exp-description")?.focus();
    return;
  }

  if (action === "delete-expense") {
    const id = target.dataset.id;
    if (!id) return;
    try {
      snapshot = await api.deleteExpense(id);
      renderMain();
      showToast("Expense deleted");
    } catch (err) {
      showToast(formatError(err));
    }
    return;
  }

  if (action === "remove-participant") {
    const id = target.dataset.id;
    if (!id) return;
    try {
      snapshot = await api.removeParticipant(id);
      ui.participantError = null;
      renderMain();
      showToast("Participant removed");
    } catch (err) {
      ui.participantError = formatError(err);
      renderMain();
    }
    return;
  }

  if (action === "filter-category") {
    ui.categoryFilter = (target.dataset.category as Category | "All") ?? "All";
    renderMain();
    return;
  }

  if (action === "clear-filters") {
    ui.categoryFilter = "All";
    ui.payerFilter = "All";
    renderMain();
    return;
  }

  if (action === "copy-summary") {
    try {
      await api.copyToClipboard(snapshot.settlement_text);
      ui.copiedRecently = true;
      renderMain();
      showToast("Settlement summary copied to clipboard");
      if (copyTimer !== null) window.clearTimeout(copyTimer);
      copyTimer = window.setTimeout(() => {
        ui.copiedRecently = false;
        renderMain();
        copyTimer = null;
      }, 2000);
    } catch (err) {
      showToast(formatError(err));
    }
    return;
  }

  if (action === "open-reset") {
    expenseModal = null;
    resetModalOpen = true;
    renderModal();
  }
});

mainRoot.addEventListener("change", (event) => {
  const target = event.target as HTMLElement;
  if (target.id === "payer-filter-select") {
    ui.payerFilter = (target as HTMLSelectElement).value;
    renderMain();
  }
});

mainRoot.addEventListener("input", (event) => {
  const target = event.target as HTMLElement;
  if (target.id === "participant-name-input") {
    ui.participantDraft = (target as HTMLInputElement).value;
    if (ui.participantError) {
      ui.participantError = null;
      const errEl = mainRoot.querySelector(".inline-error");
      errEl?.remove();
    }
  }
});

mainRoot.addEventListener("submit", async (event) => {
  const form = event.target as HTMLFormElement;
  if (form.id !== "add-participant-form") return;
  event.preventDefault();

  const name = ui.participantDraft.trim();
  try {
    snapshot = await api.addParticipant(name);
    ui.participantDraft = "";
    ui.participantError = null;
    renderMain();
    showToast(`Added ${name}`);
  } catch (err) {
    ui.participantError = formatError(err);
    renderMain();
    const input = mainRoot.querySelector<HTMLInputElement>("#participant-name-input");
    input?.focus();
  }
});

// Delegated event handling inside modal
modalRoot.addEventListener("click", async (event) => {
  const target = event.target as HTMLElement;
  if (target.dataset.action === "close-modal-backdrop") {
    closeModals();
    return;
  }

  const actionEl = target.closest<HTMLElement>("[data-action]");
  if (!actionEl || !snapshot) return;
  const action = actionEl.dataset.action;

  if (action === "close-modal") {
    closeModals();
    return;
  }

  if (action === "confirm-reset") {
    try {
      snapshot = await api.resetSample();
      ui.categoryFilter = "All";
      ui.payerFilter = "All";
      ui.participantDraft = "";
      ui.participantError = null;
      closeModals();
      renderMain();
      showToast("Restored Kyoto Weekend sample trip");
    } catch (err) {
      showToast(formatError(err));
    }
    return;
  }

  if (!expenseModal) return;

  if (action === "set-split-mode") {
    const mode = actionEl.dataset.mode as "equal" | "custom";
    if (mode !== expenseModal.splitType) {
      expenseModal.splitType = mode;
      expenseModal.error = null;
      // If switching to custom with all empty fields and valid amount, prefill equally for convenience
      if (mode === "custom") {
        const allEmpty = Object.values(expenseModal.customRaw).every(
          (v) => v.trim() === ""
        );
        const amt = parsePositiveInt(expenseModal.amountText);
        if (allEmpty && amt !== null) {
          const orderedSelected = snapshot.participants
            .map((p) => p.id)
            .filter((id) => expenseModal!.selectedIds.has(id));
          const preview = computeEqualSharesPreview(
            amt,
            orderedSelected.length > 0
              ? orderedSelected
              : snapshot.participants.map((p) => p.id)
          );
          for (const p of snapshot.participants) {
            expenseModal.customRaw[p.id] = preview[p.id] ? String(preview[p.id]) : "";
          }
        }
      }
      renderModal();
    }
    return;
  }

  if (action === "toggle-select-all") {
    const allIds = snapshot.participants.map((p) => p.id);
    if (expenseModal.selectedIds.size === allIds.length) {
      expenseModal.selectedIds = new Set(
        expenseModal.payerId ? [expenseModal.payerId] : allIds.slice(0, 1)
      );
    } else {
      expenseModal.selectedIds = new Set(allIds);
    }
    renderModal();
    return;
  }

  if (action === "prefill-equal-custom") {
    const amt = parsePositiveInt(expenseModal.amountText);
    if (amt === null) {
      expenseModal.error = "Enter a valid positive amount first to fill shares equally.";
      renderModal();
      return;
    }
    const allIds = snapshot.participants.map((p) => p.id);
    const preview = computeEqualSharesPreview(amt, allIds);
    for (const id of allIds) {
      expenseModal.customRaw[id] = String(preview[id] ?? 0);
    }
    expenseModal.error = null;
    renderModal();
  }
});

modalRoot.addEventListener("change", (event) => {
  if (!expenseModal) return;
  const target = event.target as HTMLElement;

  if (target.id === "exp-category") {
    expenseModal.category = (target as HTMLSelectElement).value as Category;
    return;
  }

  if (target.id === "exp-payer") {
    expenseModal.payerId = (target as HTMLSelectElement).value;
    return;
  }

  if (
    target instanceof HTMLInputElement &&
    target.dataset.action === "toggle-equal-member"
  ) {
    const id = target.dataset.id!;
    if (target.checked) {
      expenseModal.selectedIds.add(id);
    } else {
      expenseModal.selectedIds.delete(id);
    }
    renderModal();
  }
});

modalRoot.addEventListener("input", (event) => {
  if (!expenseModal) return;
  const target = event.target as HTMLInputElement;

  if (target.id === "exp-description") {
    expenseModal.description = target.value;
    return;
  }

  if (target.id === "exp-amount") {
    expenseModal.amountText = target.value;
    updateLiveSplitIndicators();
    return;
  }

  const shareId = target.dataset.customShareId;
  if (shareId) {
    expenseModal.customRaw[shareId] = target.value;
    updateLiveSplitIndicators();
  }
});

modalRoot.addEventListener("submit", async (event) => {
  const form = event.target as HTMLFormElement;
  if (form.id !== "expense-modal-form" || !snapshot || !expenseModal) return;
  event.preventDefault();

  const validation = validateModalToInput(snapshot, expenseModal);
  if (!validation.ok) {
    expenseModal.error = validation.error;
    renderModal();
    return;
  }

  expenseModal.submitting = true;
  expenseModal.error = null;
  renderModal();

  try {
    if (expenseModal.mode === "add") {
      snapshot = await api.addExpense(validation.input);
      closeModals();
      renderMain();
      showToast("Expense added");
    } else if (expenseModal.expenseId) {
      snapshot = await api.updateExpense(expenseModal.expenseId, validation.input);
      closeModals();
      renderMain();
      showToast("Expense updated");
    }
  } catch (err) {
    expenseModal.submitting = false;
    expenseModal.error = formatError(err);
    renderModal();
  }
});

window.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && (expenseModal || resetModalOpen)) {
    closeModals();
  }
});

async function bootstrap(): Promise<void> {
  try {
    snapshot = await api.getSnapshot();
    renderMain();
  } catch (err) {
    mainRoot.innerHTML = `
      <div class="empty-state" style="padding-top:80px;">
        <h3>Unable to load SplitTrip</h3>
        <p>${String(err)}</p>
      </div>
    `;
  }
}

void bootstrap();
