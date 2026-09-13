import { resolveCalendarDay } from './dates';

export type MoistureReading = {
  id: string;
  material: string;
  percentage: number | null;
};

export type MoistureReadingDay = {
  logged_date: string;
  readings: MoistureReading[];
};

export type MoistureReadingHistory = {
  room_id: string;
  day_count: number;
  latest_logged_date: string | null;
  days: MoistureReadingDay[];
};

export type MoistureReadingDayRequest = {
  time_zone: string;
  readings: MoistureReading[];
};

type MoistureReadingDraftRow = {
  id: string;
  material: string;
  percentage: string;
};

export type MoistureReadingDraft = {
  loggedDate: string;
  readings: MoistureReadingDraftRow[];
};

type MoistureReadingDraftSeed = {
  draft: MoistureReadingDraft;
  existingDay: boolean;
};

type MoistureReadingIDFactory = () => string;

type MoistureReadingDraftField =
  | 'loggedDate'
  | 'readings'
  | `readings.${number}.id`
  | `readings.${number}.material`
  | `readings.${number}.percentage`;

type MoistureReadingDraftErrors = Partial<Record<MoistureReadingDraftField, string>>;

type BuildMoistureReadingDayRequestOptions = {
  now: Date;
  timeZone: string;
};

type BuildMoistureReadingDayRequestResult =
  | { success: true; loggedDate: string; request: MoistureReadingDayRequest }
  | { success: false; errors: MoistureReadingDraftErrors };

const ISO_CALENDAR_DATE = /^(\d{4})-(\d{2})-(\d{2})$/;
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const ORDINARY_PERCENTAGE = /^(?:0|[1-9]\d*)(?:\.\d{1,2})?$/;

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

function readingToDraft(reading: MoistureReading): MoistureReadingDraftRow {
  return {
    id: reading.id,
    material: reading.material,
    percentage: reading.percentage === null ? '' : String(reading.percentage),
  };
}

export function moistureReadingDayToDraft(day: MoistureReadingDay): MoistureReadingDraft {
  return {
    loggedDate: day.logged_date,
    readings: day.readings.map(readingToDraft),
  };
}

function carriedReadingToDraft(
  reading: MoistureReading,
  createID: MoistureReadingIDFactory,
): MoistureReadingDraftRow {
  return { id: createID(), material: reading.material, percentage: '' };
}

function carryForwardSource(
  days: MoistureReadingDay[],
  loggedDate: string,
): MoistureReadingDay | undefined {
  const earlierDays = days
    .filter((day) => day.logged_date < loggedDate)
    .sort((left, right) => right.logged_date.localeCompare(left.logged_date));
  if (earlierDays[0]) return earlierDays[0];

  return [...days].sort((left, right) => left.logged_date.localeCompare(right.logged_date))[0];
}

export function seedMoistureReadingDraft(
  history: MoistureReadingHistory,
  loggedDate: string,
  createID: MoistureReadingIDFactory,
): MoistureReadingDraftSeed {
  const existingDay = history.days.find((day) => day.logged_date === loggedDate);
  if (existingDay) {
    return {
      draft: moistureReadingDayToDraft(existingDay),
      existingDay: true,
    };
  }

  const source = carryForwardSource(history.days, loggedDate);
  return {
    draft: {
      loggedDate,
      readings: source
        ? source.readings.map((reading) => carriedReadingToDraft(reading, createID))
        : [{ id: createID(), material: '', percentage: '' }],
    },
    existingDay: false,
  };
}

export function addMoistureReadingDraftRow(
  draft: MoistureReadingDraft,
  id: string,
): MoistureReadingDraft {
  return {
    ...draft,
    readings: [...draft.readings, { id, material: '', percentage: '' }],
  };
}

export function updateMoistureReadingDraftRow(
  draft: MoistureReadingDraft,
  rowID: string,
  changes: Partial<Pick<MoistureReadingDraftRow, 'material' | 'percentage'>>,
): MoistureReadingDraft {
  return {
    ...draft,
    readings: draft.readings.map((reading) =>
      reading.id === rowID ? { ...reading, ...changes } : reading,
    ),
  };
}

export function removeMoistureReadingDraftRow(
  draft: MoistureReadingDraft,
  rowID: string,
): MoistureReadingDraft {
  return {
    ...draft,
    readings: draft.readings.filter((reading) => reading.id !== rowID),
  };
}

export function buildMoistureReadingDayRequest(
  draft: MoistureReadingDraft,
  options: BuildMoistureReadingDayRequestOptions,
): BuildMoistureReadingDayRequestResult {
  const errors: MoistureReadingDraftErrors = {};
  const loggedDate = draft.loggedDate.trim();

  if (!loggedDate) {
    errors.loggedDate = 'Date is required.';
  } else if (!isValidCalendarDate(loggedDate)) {
    errors.loggedDate = 'Enter a valid date.';
  } else if (loggedDate > resolveCalendarDay(options.now, options.timeZone)) {
    errors.loggedDate = 'Date cannot be in the future.';
  }

  if (draft.readings.length === 0) {
    errors.readings = 'Add at least one material.';
  }

  const seenIDs = new Set<string>();
  const readings = draft.readings.map((reading, index): MoistureReading => {
    if (!UUID.test(reading.id)) {
      errors[`readings.${index}.id`] = 'This material has an invalid identifier.';
    } else if (seenIDs.has(reading.id.toLowerCase())) {
      errors[`readings.${index}.id`] = 'This material has a duplicate identifier.';
    }
    seenIDs.add(reading.id.toLowerCase());

    const material = reading.material.trim();
    if (!material) {
      errors[`readings.${index}.material`] = 'Material is required.';
    }

    const rawPercentage = reading.percentage.trim();
    let percentage: number | null = null;
    if (rawPercentage) {
      if (!ORDINARY_PERCENTAGE.test(rawPercentage)) {
        errors[`readings.${index}.percentage`] =
          'Enter a number like 12 or 12.5, with no more than two decimal places.';
      } else {
        percentage = Number(rawPercentage);
        if (!Number.isFinite(percentage) || percentage < 0 || percentage > 100) {
          errors[`readings.${index}.percentage`] = 'Percentage must be between 0 and 100.';
        }
      }
    }

    return { id: reading.id, material, percentage };
  });

  if (Object.keys(errors).length > 0) {
    return { success: false, errors };
  }

  return {
    success: true,
    loggedDate,
    request: {
      time_zone: options.timeZone,
      readings,
    },
  };
}
