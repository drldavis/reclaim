import { formatShortDate, resolveCalendarDay } from './dates';

describe('resolveCalendarDay', () => {
  it('uses the supplied timezone for an evening timestamp', () => {
    expect(resolveCalendarDay(new Date('2026-08-07T00:30:00Z'), 'America/Denver')).toBe(
      '2026-08-06',
    );
  });

  it('zero-pads single-digit months and days', () => {
    expect(resolveCalendarDay(new Date('2026-01-05T12:00:00Z'), 'UTC')).toBe('2026-01-05');
  });
});

describe('formatShortDate', () => {
  it('formats an absolute date label', () => {
    expect(formatShortDate('2026-08-06')).toBe('Aug 6, 2026');
  });

  it('does not shift a first-of-month date', () => {
    expect(formatShortDate('2026-08-01')).toBe('Aug 1, 2026');
  });
});
