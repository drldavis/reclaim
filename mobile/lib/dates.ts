// Date helpers shared across screens. Dates the API returns come in two shapes:
// calendar-only strings like `2026-08-06` (a job's date of loss), and full
// timestamps like `2026-08-06T18:30:00Z` (a photo's upload time). Both are
// handled here so a screen never has to decide how to turn one into a label.

export function resolveDeviceTimeZone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
}

// Grouping calls resolveCalendarDay once per photo on every render of the room
// screen, and constructing an Intl.DateTimeFormat resolves through the
// platform's ICU bridge — expensive on Hermes. Caching by zone makes a
// 60-photo room cost one construction instead of sixty. This is why the
// function below doesn't use `toLocaleDateString` like its neighbours: that
// builds a formatter internally on every call, which is fine at two calls per
// render and not fine at sixty.
const calendarDayFormatters = new Map<string, Intl.DateTimeFormat>();

function calendarDayFormatter(timeZone: string): Intl.DateTimeFormat {
  const cached = calendarDayFormatters.get(timeZone);
  if (cached) return cached;
  const formatter = new Intl.DateTimeFormat('en-US', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  });
  calendarDayFormatters.set(timeZone, formatter);
  return formatter;
}

/** The calendar day a timestamp falls on in `timeZone`, as `YYYY-MM-DD`. */
export function resolveCalendarDay(date: Date, timeZone: string): string {
  const parts = calendarDayFormatter(timeZone).formatToParts(date);
  const partByType = new Map(parts.map((part) => [part.type, part.value]));
  return `${partByType.get('year')}-${partByType.get('month')}-${partByType.get('day')}`;
}

/** `2026-08-06` → `Aug 6, 2026`. */
export function formatShortDate(isoDate: string): string {
  // Build the Date from components rather than handing the string to
  // `new Date()`: `new Date('2026-08-06')` parses as UTC midnight and renders
  // as the previous day at any negative UTC offset.
  const [year, month, day] = isoDate.split('-').map(Number);
  return new Date(year, month - 1, day).toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  });
}
