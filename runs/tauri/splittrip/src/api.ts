import { invoke } from "@tauri-apps/api/core";
import { writeText } from "@tauri-apps/plugin-clipboard-manager";
import type { AppSnapshot, ExpenseInput, Theme } from "./types";

export const api = {
  getSnapshot(): Promise<AppSnapshot> {
    return invoke<AppSnapshot>("get_snapshot");
  },

  addParticipant(name: string): Promise<AppSnapshot> {
    return invoke<AppSnapshot>("add_participant", { name });
  },

  removeParticipant(id: string): Promise<AppSnapshot> {
    return invoke<AppSnapshot>("remove_participant", { id });
  },

  addExpense(input: ExpenseInput): Promise<AppSnapshot> {
    return invoke<AppSnapshot>("add_expense", { input });
  },

  updateExpense(id: string, input: ExpenseInput): Promise<AppSnapshot> {
    return invoke<AppSnapshot>("update_expense", { id, input });
  },

  deleteExpense(id: string): Promise<AppSnapshot> {
    return invoke<AppSnapshot>("delete_expense", { id });
  },

  setTheme(theme: Theme): Promise<AppSnapshot> {
    return invoke<AppSnapshot>("set_theme", { theme });
  },

  resetSample(): Promise<AppSnapshot> {
    return invoke<AppSnapshot>("reset_sample");
  },

  async copyToClipboard(text: string): Promise<void> {
    try {
      await writeText(text);
    } catch {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(text);
      } else {
        throw new Error("Clipboard API is unavailable.");
      }
    }
  },
};
