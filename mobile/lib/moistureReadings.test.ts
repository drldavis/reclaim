import {
  addMoistureReadingDraftRow,
  buildMoistureReadingDayRequest,
  removeMoistureReadingDraftRow,
  seedMoistureReadingDraft,
  updateMoistureReadingDraftRow,
  type MoistureReadingDraft,
  type MoistureReadingHistory,
} from './moistureReadings';

const ROW_ONE_ID = '11111111-1111-4111-8111-111111111111';
const ROW_TWO_ID = '22222222-2222-4222-8222-222222222222';
const ROW_THREE_ID = '33333333-3333-4333-8333-333333333333';
const ROW_FOUR_ID = '44444444-4444-4444-8444-444444444444';

function history(days: MoistureReadingHistory['days'] = []): MoistureReadingHistory {
  return {
    room_id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
    day_count: days.length,
    latest_logged_date: days[0]?.logged_date ?? null,
    days,
  };
}

function draft(overrides: Partial<MoistureReadingDraft> = {}): MoistureReadingDraft {
  return {
    loggedDate: '2026-08-17',
    readings: [{ id: ROW_ONE_ID, material: 'Drywall', percentage: '' }],
    ...overrides,
  };
}

const build = (
  value: MoistureReadingDraft,
  overrides: Partial<Parameters<typeof buildMoistureReadingDayRequest>[1]> = {},
) =>
  buildMoistureReadingDayRequest(value, {
    now: new Date('2026-08-18T05:30:00.000Z'),
    timeZone: 'America/Denver',
    ...overrides,
  });

describe('seedMoistureReadingDraft', () => {
  it('creates one blank UUID-backed row when history is empty', () => {
    expect(seedMoistureReadingDraft(history(), '2026-08-17', () => ROW_ONE_ID)).toEqual({
      draft: {
        loggedDate: '2026-08-17',
        readings: [{ id: ROW_ONE_ID, material: '', percentage: '' }],
      },
      existingDay: false,
    });
  });

  it('selects the closest earlier day independent of response order', () => {
    const ids = [ROW_ONE_ID, ROW_TWO_ID];
    const result = seedMoistureReadingDraft(
      history([
        {
          logged_date: '2026-08-10',
          readings: [{ id: 'old', material: 'Oldest', percentage: 5 }],
        },
        {
          logged_date: '2026-08-16',
          readings: [
            { id: 'source-1', material: 'Drywall', percentage: 12 },
            { id: 'source-2', material: 'Drywall', percentage: null },
          ],
        },
        {
          logged_date: '2026-08-14',
          readings: [{ id: 'middle', material: 'Stud', percentage: 9 }],
        },
      ]),
      '2026-08-17',
      () => ids.shift()!,
    );

    expect(result).toEqual({
      draft: {
        loggedDate: '2026-08-17',
        readings: [
          { id: ROW_ONE_ID, material: 'Drywall', percentage: '' },
          { id: ROW_TWO_ID, material: 'Drywall', percentage: '' },
        ],
      },
      existingDay: false,
    });
  });

  it('falls back to the earliest day when no earlier day exists', () => {
    const result = seedMoistureReadingDraft(
      history([
        {
          logged_date: '2026-08-16',
          readings: [{ id: 'later', material: 'Later', percentage: 10 }],
        },
        {
          logged_date: '2026-08-14',
          readings: [{ id: 'earliest', material: 'Earliest', percentage: 20 }],
        },
      ]),
      '2026-08-10',
      () => ROW_ONE_ID,
    );

    expect(result.draft.readings).toEqual([
      { id: ROW_ONE_ID, material: 'Earliest', percentage: '' },
    ]);
    expect(result.existingDay).toBe(false);
  });

  it('loads an existing day with stable IDs and values and locks its date', () => {
    const result = seedMoistureReadingDraft(
      history([
        {
          logged_date: '2026-08-17',
          readings: [
            { id: ROW_ONE_ID, material: 'Drywall', percentage: 0 },
            { id: ROW_TWO_ID, material: 'Stud', percentage: null },
          ],
        },
      ]),
      '2026-08-17',
      () => ROW_THREE_ID,
    );

    expect(result).toEqual({
      draft: {
        loggedDate: '2026-08-17',
        readings: [
          { id: ROW_ONE_ID, material: 'Drywall', percentage: '0' },
          { id: ROW_TWO_ID, material: 'Stud', percentage: '' },
        ],
      },
      existingDay: true,
    });
  });
});

describe('moisture reading draft rows', () => {
  it('adds, updates, and removes only the requested stable row', () => {
    const original = draft();
    const added = addMoistureReadingDraftRow(original, ROW_TWO_ID);
    const updated = updateMoistureReadingDraftRow(added, ROW_TWO_ID, {
      material: 'Stud',
      percentage: '12.5',
    });
    const removed = removeMoistureReadingDraftRow(updated, ROW_ONE_ID);

    expect(original.readings).toEqual([{ id: ROW_ONE_ID, material: 'Drywall', percentage: '' }]);
    expect(updated.readings).toEqual([
      { id: ROW_ONE_ID, material: 'Drywall', percentage: '' },
      { id: ROW_TWO_ID, material: 'Stud', percentage: '12.5' },
    ]);
    expect(removed.readings).toEqual([
      { id: ROW_TWO_ID, material: 'Stud', percentage: '12.5' },
    ]);
  });
});

describe('buildMoistureReadingDayRequest', () => {
  it('builds a canonical ordered request with trimmed material and null blanks', () => {
    const result = build(
      draft({
        readings: [
          { id: ROW_ONE_ID, material: '  Drywall  ', percentage: '  ' },
          { id: ROW_TWO_ID, material: 'Stud', percentage: '12.25' },
          { id: ROW_THREE_ID, material: 'Concrete', percentage: '100' },
          { id: ROW_FOUR_ID, material: 'Wood', percentage: '0' },
        ],
      }),
    );

    expect(result).toEqual({
      success: true,
      loggedDate: '2026-08-17',
      request: {
        time_zone: 'America/Denver',
        readings: [
          { id: ROW_ONE_ID, material: 'Drywall', percentage: null },
          { id: ROW_TWO_ID, material: 'Stud', percentage: 12.25 },
          { id: ROW_THREE_ID, material: 'Concrete', percentage: 100 },
          { id: ROW_FOUR_ID, material: 'Wood', percentage: 0 },
        ],
      },
    });
  });

  it('uses the requester timezone at the UTC date boundary', () => {
    const instant = new Date('2026-08-18T01:00:00.000Z');

    expect(build(draft({ loggedDate: '2026-08-17' }), {
      now: instant,
      timeZone: 'America/Denver',
    }).success).toBe(true);
    expect(build(draft({ loggedDate: '2026-08-18' }), {
      now: instant,
      timeZone: 'America/Denver',
    })).toEqual({ success: false, errors: { loggedDate: 'Date cannot be in the future.' } });
    expect(build(draft({ loggedDate: '2026-08-18' }), {
      now: instant,
      timeZone: 'Asia/Tokyo',
    }).success).toBe(true);
  });

  it.each([
    ['missing date', draft({ loggedDate: '' }), 'loggedDate', 'Date is required.'],
    ['impossible date', draft({ loggedDate: '2026-02-30' }), 'loggedDate', 'Enter a valid date.'],
    ['empty rows', draft({ readings: [] }), 'readings', 'Add at least one material.'],
    [
      'blank material',
      draft({ readings: [{ id: ROW_ONE_ID, material: '  ', percentage: '' }] }),
      'readings.0.material',
      'Material is required.',
    ],
    [
      'malformed UUID',
      draft({ readings: [{ id: 'not-a-uuid', material: 'Drywall', percentage: '' }] }),
      'readings.0.id',
      'This material has an invalid identifier.',
    ],
    [
      'duplicate UUID',
      draft({
        readings: [
          { id: ROW_ONE_ID, material: 'Drywall', percentage: '' },
          { id: ROW_ONE_ID.toUpperCase(), material: 'Stud', percentage: '' },
        ],
      }),
      'readings.1.id',
      'This material has a duplicate identifier.',
    ],
    [
      'numeric exponent',
      draft({ readings: [{ id: ROW_ONE_ID, material: 'Drywall', percentage: '1e1' }] }),
      'readings.0.percentage',
      'Enter a number like 12 or 12.5, with no more than two decimal places.',
    ],
    [
      'excess precision',
      draft({ readings: [{ id: ROW_ONE_ID, material: 'Drywall', percentage: '12.345' }] }),
      'readings.0.percentage',
      'Enter a number like 12 or 12.5, with no more than two decimal places.',
    ],
    [
      'numeric string with leading zero',
      draft({ readings: [{ id: ROW_ONE_ID, material: 'Drywall', percentage: '01' }] }),
      'readings.0.percentage',
      'Enter a number like 12 or 12.5, with no more than two decimal places.',
    ],
    [
      'below range',
      draft({ readings: [{ id: ROW_ONE_ID, material: 'Drywall', percentage: '-0.01' }] }),
      'readings.0.percentage',
      'Enter a number like 12 or 12.5, with no more than two decimal places.',
    ],
    [
      'above range',
      draft({ readings: [{ id: ROW_ONE_ID, material: 'Drywall', percentage: '100.01' }] }),
      'readings.0.percentage',
      'Percentage must be between 0 and 100.',
    ],
  ] as const)('rejects %s', (_name, value, field, message) => {
    const result = build(value);

    expect(result.success).toBe(false);
    if (!result.success) {
      expect(result.errors[field]).toBe(message);
    }
  });
});
