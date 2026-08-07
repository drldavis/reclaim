import { formatDateHeader, localDateKey } from './photoDates';

describe('localDateKey', () => {
  it('uses the supplied timezone for an evening timestamp', () => {
    expect(localDateKey(new Date('2026-08-07T00:30:00Z'), 'America/Denver')).toBe(
      '2026-08-06',
    );
  });

  it('zero-pads single-digit months and days', () => {
    expect(localDateKey(new Date('2026-01-05T12:00:00Z'), 'UTC')).toBe('2026-01-05');
  });
});

describe('formatDateHeader', () => {
  it('formats an absolute date label', () => {
    expect(formatDateHeader('2026-08-06')).toBe('Aug 6, 2026');
  });

  it('does not shift a first-of-month date', () => {
    expect(formatDateHeader('2026-08-01')).toBe('Aug 1, 2026');
  });
});
