import {
  HUMIDITY_READING_LOCATIONS,
  buildHumidityReadingRequest,
  createEmptyHumidityReadingDraft,
  humidityReadingToDraft,
  type HumidityReading,
  type HumidityReadingDraft,
} from './humidityReadings';

const build = (
  draft: HumidityReadingDraft,
  overrides: Partial<Parameters<typeof buildHumidityReadingRequest>[1]> = {},
) =>
  buildHumidityReadingRequest(draft, {
    now: new Date('2026-08-18T05:30:00.000Z'),
    timeZone: 'America/Denver',
    occupiedDates: [],
    ...overrides,
  });

describe('humidity reading drafts', () => {
  it('retains all six groups in an empty draft', () => {
    const draft = createEmptyHumidityReadingDraft('2026-08-17');

    expect(Object.keys(draft.readings)).toEqual(HUMIDITY_READING_LOCATIONS.map(({ key }) => key));
    expect(draft.readings.ac_unit).toEqual({
      relative_humidity: '',
      temperature: '',
      gpp: '',
    });
  });

  it('converts persisted zero and negative readings to strings', () => {
    const reading: HumidityReading = {
      id: 'reading-1',
      logged_date: '2026-08-17',
      readings: {
        affected_area: { relative_humidity: 0, temperature: -4.5 },
        unaffected_area: {},
        outdoors: {},
        dehumidifier_1: {},
        dehumidifier_2: {},
        ac_unit: { gpp: 0 },
      },
      created_at: '2026-08-17T12:00:00Z',
      updated_at: '2026-08-17T12:00:00Z',
    };

    const draft = humidityReadingToDraft(reading);

    expect(draft.readings.affected_area.relative_humidity).toBe('0');
    expect(draft.readings.affected_area.temperature).toBe('-4.5');
    expect(draft.readings.ac_unit.gpp).toBe('0');
  });
});

describe('buildHumidityReadingRequest', () => {
  it('builds a date-only payload with all six empty groups', () => {
    const draft = createEmptyHumidityReadingDraft('2026-08-17');
    draft.readings.affected_area.gpp = '   ';

    expect(build(draft)).toEqual({
      success: true,
      request: {
        logged_date: '2026-08-17',
        time_zone: 'America/Denver',
        readings: {
          affected_area: {},
          unaffected_area: {},
          outdoors: {},
          dehumidifier_1: {},
          dehumidifier_2: {},
          ac_unit: {},
        },
      },
    });
  });

  it('uses the injected timezone for the current calendar date around UTC midnight', () => {
    const denverDraft = createEmptyHumidityReadingDraft('2026-08-17');
    const tokyoDraft = createEmptyHumidityReadingDraft('2026-08-18');
    const instant = new Date('2026-08-18T01:00:00.000Z');

    expect(build(denverDraft, { now: instant, timeZone: 'America/Denver' }).success).toBe(true);
    expect(build(createEmptyHumidityReadingDraft('2026-08-18'), {
      now: instant,
      timeZone: 'America/Denver',
    })).toEqual({ success: false, errors: { loggedDate: 'Date cannot be in the future.' } });
    expect(build(tokyoDraft, { now: instant, timeZone: 'Asia/Tokyo' }).success).toBe(true);
    expect(build(createEmptyHumidityReadingDraft('2026-08-19'), {
      now: instant,
      timeZone: 'Asia/Tokyo',
    })).toEqual({ success: false, errors: { loggedDate: 'Date cannot be in the future.' } });
  });

  it.each([
    ['missing', '', 'Date is required.'],
    ['invalid', '2026-02-30', 'Enter a valid date.'],
  ])('rejects a %s date', (_case, value, message) => {
    expect(build(createEmptyHumidityReadingDraft(value))).toEqual({
      success: false,
      errors: { loggedDate: message },
    });
  });

  it('rejects occupied dates but lets a reading retain its own date', () => {
    const draft = createEmptyHumidityReadingDraft('2026-08-17');
    const occupiedDates = [{ readingId: 'reading-1', loggedDate: '2026-08-17' }];

    expect(build(draft, { occupiedDates })).toEqual({
      success: false,
      errors: { loggedDate: 'A reading already exists for this date.' },
    });
    expect(build(draft, { occupiedDates, currentReadingId: 'reading-1' }).success).toBe(true);
    expect(build(draft, { occupiedDates, currentReadingId: 'reading-2' }).success).toBe(false);
  });

  it('accepts valid decimals, zero, and negative temperatures', () => {
    const draft = createEmptyHumidityReadingDraft('2026-08-17');
    draft.readings.affected_area.relative_humidity = '0';
    draft.readings.affected_area.temperature = '-12.25';
    draft.readings.affected_area.gpp = '14.5';

    const result = build(draft);
    expect(result.success).toBe(true);
    if (result.success) {
      expect(result.request.readings.affected_area).toEqual({
        relative_humidity: 0,
        temperature: -12.25,
        gpp: 14.5,
      });
    }
  });

  it.each([
    ['relative_humidity', '-1', 'Relative humidity must be between 0 and 100.'],
    ['relative_humidity', '100.01', 'Relative humidity must be between 0 and 100.'],
    ['relative_humidity', '50.999', 'Enter a number with no more than two decimal places.'],
    ['gpp', '-0.1', 'GPP cannot be negative.'],
    ['gpp', '10.005', 'Enter a number with no more than two decimal places.'],
    ['temperature', '2.345', 'Enter a number with no more than two decimal places.'],
    ['temperature', '1e2', 'Enter a number with no more than two decimal places.'],
    ['temperature', 'Infinity', 'Enter a number with no more than two decimal places.'],
    ['temperature', 'warm', 'Enter a number with no more than two decimal places.'],
  ] as const)('rejects invalid %s value %s', (reading, value, message) => {
    const draft = createEmptyHumidityReadingDraft('2026-08-17');
    draft.readings.outdoors[reading] = value;

    expect(build(draft)).toEqual({
      success: false,
      errors: { [`readings.outdoors.${reading}`]: message },
    });
    expect(draft.readings.outdoors[reading]).toBe(value);
  });
});
