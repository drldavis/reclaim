import { resolveCalendarDay } from './dates';

export const HUMIDITY_READING_LOCATIONS = [
  { key: 'affected_area', label: 'Affected Area' },
  { key: 'unaffected_area', label: 'Unaffected Area' },
  { key: 'outdoors', label: 'Outdoors' },
  { key: 'dehumidifier_1', label: 'Dehumidifier 1' },
  { key: 'dehumidifier_2', label: 'Dehumidifier 2' },
  { key: 'ac_unit', label: 'AC Unit' },
] as const;

export type HumidityReadingLocation = (typeof HUMIDITY_READING_LOCATIONS)[number]['key'];

export const HUMIDITY_READING_FIELDS = [
  { key: 'relative_humidity', label: 'Relative Humidity', shortLabel: 'RH' },
  { key: 'temperature', label: 'Temperature', shortLabel: 'Temperature' },
  { key: 'gpp', label: 'GPP', shortLabel: 'GPP' },
] as const;

export type HumidityReadingField = (typeof HUMIDITY_READING_FIELDS)[number]['key'];
export type HumidityReadingValues = Partial<Record<HumidityReadingField, number>>;
export type DailyHumidityReadings = Record<HumidityReadingLocation, HumidityReadingValues>;

export type HumidityReading = {
  id: string;
  logged_date: string;
  readings: DailyHumidityReadings;
  created_at: string;
  updated_at: string;
};

export type HumidityReadings = {
  job_id: string;
  latest_logged_date: string | null;
  entries: HumidityReading[];
};

export type HumidityReadingRequest = {
  logged_date: string;
  time_zone: string;
  readings: DailyHumidityReadings;
};

type HumidityReadingFieldDraft = Record<HumidityReadingField, string>;

export type HumidityReadingDraft = {
  loggedDate: string;
  readings: Record<HumidityReadingLocation, HumidityReadingFieldDraft>;
};

type HumidityReadingFieldPath =
  | 'loggedDate'
  | `readings.${HumidityReadingLocation}.${HumidityReadingField}`;

type HumidityReadingFieldErrors = Partial<Record<HumidityReadingFieldPath, string>>;

export type OccupiedHumidityReadingDate = {
  readingId: string;
  loggedDate: string;
};

type BuildHumidityReadingRequestResult =
  | { success: true; request: HumidityReadingRequest }
  | { success: false; errors: HumidityReadingFieldErrors };

const createEmptyHumidityReadingFieldDraft = (): HumidityReadingFieldDraft => ({
  relative_humidity: '',
  temperature: '',
  gpp: '',
});

export function createEmptyHumidityReadingDraft(loggedDate = ''): HumidityReadingDraft {
  return {
    loggedDate,
    readings: {
      affected_area: createEmptyHumidityReadingFieldDraft(),
      unaffected_area: createEmptyHumidityReadingFieldDraft(),
      outdoors: createEmptyHumidityReadingFieldDraft(),
      dehumidifier_1: createEmptyHumidityReadingFieldDraft(),
      dehumidifier_2: createEmptyHumidityReadingFieldDraft(),
      ac_unit: createEmptyHumidityReadingFieldDraft(),
    },
  };
}

export function humidityReadingToDraft(reading: HumidityReading): HumidityReadingDraft {
  const draft = createEmptyHumidityReadingDraft(reading.logged_date);

  for (const { key: location } of HUMIDITY_READING_LOCATIONS) {
    for (const { key: readingField } of HUMIDITY_READING_FIELDS) {
      const value = reading.readings[location][readingField];
      draft.readings[location][readingField] = value === undefined ? '' : String(value);
    }
  }

  return draft;
}

type BuildHumidityReadingRequestOptions = {
  now: Date;
  timeZone: string;
  occupiedDates: OccupiedHumidityReadingDate[];
  currentReadingId?: string;
};

const ISO_CALENDAR_DATE = /^(\d{4})-(\d{2})-(\d{2})$/;
const ORDINARY_DECIMAL = /^-?\d+(?:\.\d{1,2})?$/;

function isValidCalendarDate(value: string): boolean {
  const match = ISO_CALENDAR_DATE.exec(value);
  if (!match) return false;

  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  const date = new Date(Date.UTC(year, month - 1, day));

  return (
    date.getUTCFullYear() === year &&
    date.getUTCMonth() === month - 1 &&
    date.getUTCDate() === day
  );
}

function validateReading(
  reading: HumidityReadingField,
  rawValue: string,
): { value?: number; error?: string } {
  const value = rawValue.trim();
  if (!value) return {};

  if (!ORDINARY_DECIMAL.test(value)) {
    return { error: 'Enter a number with no more than two decimal places.' };
  }

  const number = Number(value);
  if (!Number.isFinite(number)) {
    return { error: 'Enter a valid number.' };
  }

  if (reading === 'relative_humidity' && (number < 0 || number > 100)) {
    return { error: 'Relative humidity must be between 0 and 100.' };
  }
  if (reading === 'gpp' && number < 0) {
    return { error: 'GPP cannot be negative.' };
  }

  return { value: number };
}

export function buildHumidityReadingRequest(
  draft: HumidityReadingDraft,
  options: BuildHumidityReadingRequestOptions,
): BuildHumidityReadingRequestResult {
  const errors: HumidityReadingFieldErrors = {};
  const loggedDate = draft.loggedDate.trim();

  if (!loggedDate) {
    errors.loggedDate = 'Date is required.';
  } else if (!isValidCalendarDate(loggedDate)) {
    errors.loggedDate = 'Enter a valid date.';
  } else if (loggedDate > resolveCalendarDay(options.now, options.timeZone)) {
    errors.loggedDate = 'Date cannot be in the future.';
  } else if (
    options.occupiedDates.some(
      ({ readingId, loggedDate: occupiedDate }) =>
        occupiedDate === loggedDate && readingId !== options.currentReadingId,
    )
  ) {
    errors.loggedDate = 'A reading already exists for this date.';
  }

  const readings = {} as DailyHumidityReadings;
  for (const { key: location } of HUMIDITY_READING_LOCATIONS) {
    const group: HumidityReadingValues = {};
    readings[location] = group;

    for (const { key: reading } of HUMIDITY_READING_FIELDS) {
      const result = validateReading(reading, draft.readings[location][reading]);
      if (result.error) {
        errors[`readings.${location}.${reading}`] = result.error;
      } else if (result.value !== undefined) {
        group[reading] = result.value;
      }
    }
  }

  if (Object.keys(errors).length > 0) {
    return { success: false, errors };
  }

  return {
    success: true,
    request: {
      logged_date: loggedDate,
      time_zone: options.timeZone,
      readings,
    },
  };
}
