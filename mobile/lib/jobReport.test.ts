import {
  formatJobReportGeneratedAt,
  largeJobReportMessage,
  pendingPhotoUploadMessage,
} from './jobReport';

describe('Job Report presentation', () => {
  it('formats the precise local generation time with its time-zone abbreviation', () => {
    expect(
      formatJobReportGeneratedAt('2026-09-03T16:21:00Z', 'America/Denver'),
    ).toBe('Sep 3, 2026, 10:21 AM MDT');
  });

  it('describes pending uploads with singular and plural wording', () => {
    expect(pendingPhotoUploadMessage(0)).toBeNull();
    expect(pendingPhotoUploadMessage(1)).toBe('Waiting for 1 photo upload…');
    expect(pendingPhotoUploadMessage(2)).toBe('Waiting for 2 photo uploads…');
  });

  it('shows long-generation guidance starting at ten completed photos', () => {
    expect(largeJobReportMessage(9)).toBeNull();
    expect(largeJobReportMessage(10)).toBe(
      '10 photos · Generation may take a few minutes',
    );
  });
});
