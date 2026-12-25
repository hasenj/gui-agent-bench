import { TripData } from './types';

export const PARTICIPANT_PALETTE = [
  '#C85A32', // terracotta
  '#2E7D6B', // deep jade
  '#5A6BA8', // indigo slate
  '#B67A28', // warm ochre
  '#8B5A8E', // plum
  '#3D7A99', // river teal
  '#A6535A', // persimmon rose
  '#6B7B42', // moss olive
] as const;

export function pickParticipantColor(existingCount: number): string {
  return PARTICIPANT_PALETTE[existingCount % PARTICIPANT_PALETTE.length] ?? '#C85A32';
}

export function createSeedTrip(theme: 'light' | 'dark' = 'light'): TripData {
  return {
    version: 1,
    tripName: 'Kyoto Weekend',
    currency: 'JPY',
    theme,
    participants: [
      { id: 'p_ken', name: 'Ken', color: PARTICIPANT_PALETTE[0] },
      { id: 'p_yuki', name: 'Yuki', color: PARTICIPANT_PALETTE[1] },
      { id: 'p_maya', name: 'Maya', color: PARTICIPANT_PALETTE[2] },
      { id: 'p_alex', name: 'Alex', color: PARTICIPANT_PALETTE[3] },
    ],
    expenses: [
      {
        id: 'exp_1',
        description: 'Ryokan Guesthouse (2 nights)',
        amount: 44000,
        category: 'Lodging',
        payerId: 'p_ken',
        splitMode: 'equal',
        splitParticipantIds: ['p_ken', 'p_yuki', 'p_maya', 'p_alex'],
        shares: { p_ken: 11000, p_yuki: 11000, p_maya: 11000, p_alex: 11000 },
        date: '2026-11-14',
      },
      {
        id: 'exp_2',
        description: 'Shinkansen & ICOCA Passes',
        amount: 32000,
        category: 'Transit',
        payerId: 'p_yuki',
        splitMode: 'equal',
        splitParticipantIds: ['p_ken', 'p_yuki', 'p_maya', 'p_alex'],
        shares: { p_ken: 8000, p_yuki: 8000, p_maya: 8000, p_alex: 8000 },
        date: '2026-11-14',
      },
      {
        id: 'exp_3',
        description: 'Pontocho Izakaya Dinner',
        amount: 16800,
        category: 'Food',
        payerId: 'p_maya',
        splitMode: 'equal',
        splitParticipantIds: ['p_ken', 'p_yuki', 'p_maya', 'p_alex'],
        shares: { p_ken: 4200, p_yuki: 4200, p_maya: 4200, p_alex: 4200 },
        date: '2026-11-14',
      },
      {
        id: 'exp_4',
        description: 'Kiyomizu-dera & Temple Passes',
        amount: 6400,
        category: 'Tickets',
        payerId: 'p_alex',
        splitMode: 'equal',
        splitParticipantIds: ['p_ken', 'p_yuki', 'p_maya', 'p_alex'],
        shares: { p_ken: 1600, p_yuki: 1600, p_maya: 1600, p_alex: 1600 },
        date: '2026-11-15',
      },
      {
        id: 'exp_5',
        description: 'Nishiki Market Matcha & Snacks',
        amount: 6000,
        category: 'Food',
        payerId: 'p_ken',
        splitMode: 'equal',
        splitParticipantIds: ['p_ken', 'p_yuki', 'p_maya'],
        shares: { p_ken: 2000, p_yuki: 2000, p_maya: 2000 },
        date: '2026-11-15',
      },
      {
        id: 'exp_6',
        description: 'Arashiyama Riverside Bike Rental',
        amount: 4800,
        category: 'Other',
        payerId: 'p_yuki',
        splitMode: 'custom',
        splitParticipantIds: ['p_ken', 'p_yuki', 'p_maya', 'p_alex'],
        shares: { p_ken: 1500, p_yuki: 1500, p_maya: 900, p_alex: 900 },
        date: '2026-11-15',
      },
    ],
  };
}
