const MONTH_LABELS = [
  'Jan',
  'Feb',
  'Mar',
  'Apr',
  'May',
  'Jun',
  'Jul',
  'Aug',
  'Sep',
  'Oct',
  'Nov',
  'Dec',
] as const;

export function deviceTimeZone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
}

// Constructing an Intl.DateTimeFormat resolves through the platform's ICU
// bridge, which is expensive on Hermes — and grouping calls localDateKey once
// per photo, on every render of the room screen. Cache by zone so a 60-photo
// room costs one construction instead of sixty.
const dateKeyFormatters = new Map<string, Intl.DateTimeFormat>();

function dateKeyFormatter(timeZone: string): Intl.DateTimeFormat {
  const cached = dateKeyFormatters.get(timeZone);
  if (cached) return cached;
  const formatter = new Intl.DateTimeFormat('en-US', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  });
  dateKeyFormatters.set(timeZone, formatter);
  return formatter;
}

export function localDateKey(date: Date, timeZone: string): string {
  const parts = dateKeyFormatter(timeZone).formatToParts(date);
  const partByType = new Map(parts.map((part) => [part.type, part.value]));
  return `${partByType.get('year')}-${partByType.get('month')}-${partByType.get('day')}`;
}

export function formatDateHeader(dateKey: string): string {
  const [year, month, day] = dateKey.split('-').map(Number);
  return `${MONTH_LABELS[month - 1]} ${day}, ${year}`;
}
