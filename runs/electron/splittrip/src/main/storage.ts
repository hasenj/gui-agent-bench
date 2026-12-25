import fs from 'node:fs/promises';
import path from 'node:path';
import { createSeedTrip } from '../shared/seed';
import { EXPENSE_CATEGORIES, Expense, Participant, TripData } from '../shared/types';

function isValidTripData(value: unknown): value is TripData {
  if (!value || typeof value !== 'object') return false;
  const candidate = value as Record<string, unknown>;
  if (typeof candidate.tripName !== 'string') return false;
  if (!Array.isArray(candidate.participants) || !Array.isArray(candidate.expenses)) {
    return false;
  }
  const participantsValid = candidate.participants.every((p: unknown) => {
    if (!p || typeof p !== 'object') return false;
    const item = p as Partial<Participant>;
    return (
      typeof item.id === 'string' &&
      typeof item.name === 'string' &&
      typeof item.color === 'string'
    );
  });
  if (!participantsValid || candidate.participants.length === 0) return false;

  const expensesValid = candidate.expenses.every((e: unknown) => {
    if (!e || typeof e !== 'object') return false;
    const item = e as Partial<Expense>;
    return (
      typeof item.id === 'string' &&
      typeof item.description === 'string' &&
      typeof item.amount === 'number' &&
      Number.isInteger(item.amount) &&
      item.amount > 0 &&
      typeof item.category === 'string' &&
      (EXPENSE_CATEGORIES as readonly string[]).includes(item.category) &&
      typeof item.payerId === 'string' &&
      (item.splitMode === 'equal' || item.splitMode === 'custom') &&
      Array.isArray(item.splitParticipantIds) &&
      item.shares !== null &&
      typeof item.shares === 'object'
    );
  });

  return expensesValid;
}

export class TripStorage {
  private readonly filePath: string;

  constructor(filePath: string) {
    this.filePath = filePath;
  }

  getPath(): string {
    return this.filePath;
  }

  async load(): Promise<TripData> {
    try {
      const raw = await fs.readFile(this.filePath, 'utf8');
      const parsed: unknown = JSON.parse(raw);
      if (isValidTripData(parsed)) {
        return {
          ...parsed,
          version: parsed.version ?? 1,
          currency: 'JPY',
          theme: parsed.theme === 'dark' ? 'dark' : 'light',
        };
      }
    } catch {
      // Missing or invalid file — fall through to seed initialization
    }

    const seed = createSeedTrip('light');
    await this.save(seed);
    return seed;
  }

  async save(data: TripData): Promise<void> {
    const dir = path.dirname(this.filePath);
    await fs.mkdir(dir, { recursive: true });
    const tempPath = `${this.filePath}.tmp.${process.pid}.${Date.now()}`;
    const serialized = JSON.stringify(data, null, 2) + '\n';
    await fs.writeFile(tempPath, serialized, 'utf8');
    await fs.rename(tempPath, this.filePath);
  }

  async reset(preserveTheme?: 'light' | 'dark'): Promise<TripData> {
    let theme: 'light' | 'dark' = preserveTheme ?? 'light';
    if (!preserveTheme) {
      try {
        const raw = await fs.readFile(this.filePath, 'utf8');
        const parsed = JSON.parse(raw) as Partial<TripData>;
        if (parsed.theme === 'dark') {
          theme = 'dark';
        }
      } catch {
        // default to light
      }
    }
    const seed = createSeedTrip(theme);
    await this.save(seed);
    return seed;
  }
}
