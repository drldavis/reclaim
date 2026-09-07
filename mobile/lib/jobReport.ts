import { resolveDeviceTimeZone } from './dates';

export type JobReport = {
  url: string;
  filename: string;
  generated_at: string;
};

export type JobReportStatus = {
  photo_count: number;
  pending_count: number;
};

export function formatJobReportGeneratedAt(
  generatedAt: string,
  timeZone = resolveDeviceTimeZone(),
): string {
  return new Intl.DateTimeFormat('en-US', {
    timeZone,
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
    timeZoneName: 'short',
  }).format(new Date(generatedAt));
}

export function pendingPhotoUploadMessage(pendingCount: number): string | null {
  if (pendingCount < 1) return null;
  return `Waiting for ${pendingCount} photo upload${pendingCount === 1 ? '' : 's'}…`;
}

export function largeJobReportMessage(photoCount: number): string | null {
  if (photoCount < 10) return null;
  return `${photoCount} photos · Generation may take a few minutes`;
}
