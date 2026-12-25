import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { TripStorage } from '../src/main/storage';
import { createSeedTrip } from '../src/shared/seed';
import {
  canRemoveParticipant,
  computeBalances,
  computeEqualShares,
  computeMinimumTransfers,
  formatJPY,
  formatSettlementSummary,
  validateAndBuildExpense,
  validateParticipantName,
} from '../src/shared/settlement';
import type { BalanceEntry } from '../src/shared/types';

test('seed trip Kyoto Weekend has expected participants, 6 JPY expenses, and zero-sum balances', () => {
  const trip = createSeedTrip();
  assert.equal(trip.tripName, 'Kyoto Weekend');
  assert.equal(trip.currency, 'JPY');
  assert.deepEqual(
    trip.participants.map((p) => p.name),
    ['Ken', 'Yuki', 'Maya', 'Alex']
  );
  assert.equal(trip.expenses.length, 6);

  for (const exp of trip.expenses) {
    const shareSum = Object.values(exp.shares).reduce((a, b) => a + b, 0);
    assert.equal(shareSum, exp.amount, `Shares must sum to amount for ${exp.description}`);
  }

  const balances = computeBalances(trip);
  const byName = new Map(balances.map((b) => [b.name, b]));
  assert.equal(byName.get('Ken')?.paid, 50000);
  assert.equal(byName.get('Ken')?.share, 28300);
  assert.equal(byName.get('Ken')?.net, 21700);

  assert.equal(byName.get('Yuki')?.paid, 36800);
  assert.equal(byName.get('Yuki')?.share, 28300);
  assert.equal(byName.get('Yuki')?.net, 8500);

  assert.equal(byName.get('Maya')?.paid, 16800);
  assert.equal(byName.get('Maya')?.share, 27700);
  assert.equal(byName.get('Maya')?.net, -10900);

  assert.equal(byName.get('Alex')?.paid, 6400);
  assert.equal(byName.get('Alex')?.share, 25700);
  assert.equal(byName.get('Alex')?.net, -19300);

  const netSum = balances.reduce((sum, b) => sum + b.net, 0);
  assert.equal(netSum, 0);
});

test('computeEqualShares distributes indivisible JPY remainders strictly to total', () => {
  const shares = computeEqualShares(1000, ['a', 'b', 'c']);
  assert.deepEqual(shares, { a: 334, b: 333, c: 333 });
  assert.equal(
    Object.values(shares).reduce((sum, v) => sum + v, 0),
    1000
  );
});

test('validateParticipantName rejects empty and case-insensitive duplicates', () => {
  const trip = createSeedTrip();
  assert.ok(validateParticipantName('   ', trip.participants));
  assert.ok(validateParticipantName('ken', trip.participants));
  assert.ok(validateParticipantName(' MAYA ', trip.participants));
  assert.equal(validateParticipantName('Sora', trip.participants), null);
});

test('canRemoveParticipant blocks participants with expenses and allows unused ones', () => {
  const trip = createSeedTrip();
  assert.equal(canRemoveParticipant(trip, 'p_ken').allowed, false);
  assert.equal(canRemoveParticipant(trip, 'p_alex').allowed, false);

  trip.participants.push({ id: 'p_sora', name: 'Sora', color: '#888888' });
  assert.equal(canRemoveParticipant(trip, 'p_sora').allowed, true);
});

test('validateAndBuildExpense validates equal and custom split modes', () => {
  const trip = createSeedTrip();

  const missingDesc = validateAndBuildExpense(
    {
      description: '  ',
      amount: 1000,
      category: 'Food',
      payerId: 'p_ken',
      splitMode: 'equal',
      splitParticipantIds: ['p_ken', 'p_yuki'],
      customShares: {},
    },
    trip.participants,
    'exp_test_1'
  );
  assert.equal(missingDesc.valid, false);
  assert.ok(missingDesc.errors.description);

  const underAllocated = validateAndBuildExpense(
    {
      description: 'Custom Tea',
      amount: 3000,
      category: 'Food',
      payerId: 'p_yuki',
      splitMode: 'custom',
      splitParticipantIds: [],
      customShares: { p_ken: 1000, p_yuki: 1500, p_maya: 0, p_alex: 0 },
    },
    trip.participants,
    'exp_test_2'
  );
  assert.equal(underAllocated.valid, false);
  assert.match(underAllocated.errors.split ?? '', /Remaining ¥500/);

  const validCustom = validateAndBuildExpense(
    {
      description: 'Custom Tea',
      amount: 3000,
      category: 'Food',
      payerId: 'p_yuki',
      splitMode: 'custom',
      splitParticipantIds: [],
      customShares: { p_ken: 1000, p_yuki: 1500, p_maya: 500, p_alex: 0 },
    },
    trip.participants,
    'exp_test_3'
  );
  assert.equal(validCustom.valid, true);
  assert.deepEqual(validCustom.expense?.shares, {
    p_ken: 1000,
    p_yuki: 1500,
    p_maya: 500,
  });
});

test('computeMinimumTransfers settles Kyoto Weekend and updated expenses to exact zero', () => {
  const trip = createSeedTrip();
  const balances = computeBalances(trip);
  const transfers = computeMinimumTransfers(balances);

  assert.equal(transfers.length, 3);

  // Apply transfers to balances and confirm every single net becomes 0
  const remaining = new Map(balances.map((b) => [b.participantId, b.net]));
  for (const t of transfers) {
    assert.ok(t.amount > 0);
    remaining.set(t.fromId, (remaining.get(t.fromId) ?? 0) + t.amount);
    remaining.set(t.toId, (remaining.get(t.toId) ?? 0) - t.amount);
  }
  for (const [pid, net] of remaining.entries()) {
    assert.equal(net, 0, `Expected ${pid} settled to 0, got ${net}`);
  }

  // Add a new expense and confirm settlement recalculates cleanly
  const added = validateAndBuildExpense(
    {
      description: 'Kamo River Coffee',
      amount: 2400,
      category: 'Food',
      payerId: 'p_alex',
      splitMode: 'equal',
      splitParticipantIds: ['p_ken', 'p_yuki', 'p_maya', 'p_alex'],
      customShares: {},
    },
    trip.participants,
    'exp_coffee'
  );
  assert.equal(added.valid, true);
  trip.expenses.push(added.expense!);

  const updatedBalances = computeBalances(trip);
  const updatedTransfers = computeMinimumTransfers(updatedBalances);
  const afterMap = new Map(updatedBalances.map((b) => [b.participantId, b.net]));
  for (const t of updatedTransfers) {
    afterMap.set(t.fromId, (afterMap.get(t.fromId) ?? 0) + t.amount);
    afterMap.set(t.toId, (afterMap.get(t.toId) ?? 0) - t.amount);
  }
  for (const net of afterMap.values()) {
    assert.equal(net, 0);
  }
});

test('computeMinimumTransfers finds exact minimum via zero-sum subset partitioning', () => {
  // Two independent zero-sum pairs: should take strictly 2 transfers, not 3!
  const balances: BalanceEntry[] = [
    { participantId: 'a', name: 'A', color: '#111', paid: 0, share: 1000, net: -1000, expenseCount: 0 },
    { participantId: 'b', name: 'B', color: '#222', paid: 1000, share: 0, net: 1000, expenseCount: 1 },
    { participantId: 'c', name: 'C', color: '#333', paid: 0, share: 2500, net: -2500, expenseCount: 0 },
    { participantId: 'd', name: 'D', color: '#444', paid: 2500, share: 0, net: 2500, expenseCount: 1 },
  ];
  const transfers = computeMinimumTransfers(balances);
  assert.equal(transfers.length, 2);
  assert.deepEqual(
    transfers.map((t) => `${t.fromName}->${t.toName}:${t.amount}`),
    ['C->D:2500', 'A->B:1000']
  );
});

test('formatJPY and formatSettlementSummary produce clean plain-text output', () => {
  assert.equal(formatJPY(6200), '¥6,200');
  assert.equal(formatJPY(6200, { signed: true }), '+¥6,200');
  assert.equal(formatJPY(-6200, { signed: true }), '-¥6,200');

  const trip = createSeedTrip();
  const balances = computeBalances(trip);
  const transfers = computeMinimumTransfers(balances);
  const text = formatSettlementSummary(trip, balances, transfers);

  assert.match(text, /Kyoto Weekend — Settlement Summary/);
  assert.match(text, /Total spent: ¥110,000/);
  assert.match(text, /Alex → Ken: ¥19,300/);
});

test('TripStorage seeds missing file, persists updates, and resets cleanly', async () => {
  const tmpDir = await fs.mkdtemp(path.join(os.tmpdir(), 'splittrip-test-'));
  const filePath = path.join(tmpDir, 'trip.json');
  try {
    const store = new TripStorage(filePath);
    const loaded = await store.load();
    assert.equal(loaded.tripName, 'Kyoto Weekend');
    assert.equal(loaded.expenses.length, 6);

    loaded.theme = 'dark';
    loaded.participants.push({ id: 'p_extra', name: 'Hana', color: '#999999' });
    await store.save(loaded);

    const reloaded = await store.load();
    assert.equal(reloaded.theme, 'dark');
    assert.equal(reloaded.participants.length, 5);

    const reset = await store.reset();
    assert.equal(reset.participants.length, 4);
    assert.equal(reset.theme, 'dark');
  } finally {
    await fs.rm(tmpDir, { recursive: true, force: true });
  }
});
