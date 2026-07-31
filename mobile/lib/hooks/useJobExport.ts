import { useQueryClient } from '@tanstack/react-query';
import { Directory, File, Paths } from 'expo-file-system';
import * as Sharing from 'expo-sharing';
import { useState } from 'react';
import { Alert } from 'react-native';
import { ApiError, useApiClient } from '../api';
import { logger } from '../logger';
import { useJobExportStatus } from './useJobExportStatus';

const SLOW_PHOTO_EXPORT_THRESHOLD = 10;

type GeneratedPdf = { url: string; generated_at: string };

export type JobExportArtifact = 'pdf' | 'photos';

function pendingExportMessage(pendingCount: number | null) {
  if (pendingCount === null || pendingCount < 1) {
    return 'Photos are still uploading. Export anyway?';
  }

  const noun = pendingCount === 1 ? 'photo' : 'photos';
  const verb = pendingCount === 1 ? 'is' : 'are';
  return `${pendingCount} ${noun} ${verb} still uploading. Export anyway?`;
}

export function useJobExport(jobId: string): {
  sharePdf: () => Promise<void>;
  sharePhotos: () => Promise<void>;
  busyArtifact: JobExportArtifact | null;
  photoCount: number;
  isPhotoExportSlow: boolean;
} {
  const api = useApiClient();
  const queryClient = useQueryClient();
  const exportStatus = useJobExportStatus(jobId);
  const [busyArtifact, setBusyArtifact] = useState<JobExportArtifact | null>(
    null,
  );
  const photoCount = exportStatus.data?.photo_count ?? 0;

  function confirmPendingExport(pendingCount: number | null) {
    return new Promise<boolean>((resolve) => {
      Alert.alert(
        'Photos Still Uploading',
        pendingExportMessage(pendingCount),
        [
          {
            text: 'Cancel',
            style: 'cancel',
            onPress: () => resolve(false),
          },
          {
            text: 'Export Anyway',
            onPress: () => resolve(true),
          },
        ],
        { onDismiss: () => resolve(false) },
      );
    });
  }

  function downloadPhotoExport(acknowledgePending = false) {
    const acknowledgement = acknowledgePending
      ? '?acknowledge_pending=true'
      : '';
    return api.downloadFile(
      `/jobs/${jobId}/images.zip${acknowledgement}`,
      new Directory(Paths.cache),
    );
  }

  async function refreshPendingPhotoCount() {
    try {
      const refreshedStatus = await exportStatus.refetch();
      if (refreshedStatus.error) {
        logger.error(
          'failed to fetch pending photo count',
          refreshedStatus.error,
        );
        return null;
      }
      return refreshedStatus.data?.pending_count ?? null;
    } catch (statusError) {
      logger.error('failed to fetch pending photo count', statusError);
      return null;
    }
  }

  async function downloadConfirmedPhotoExport() {
    try {
      return await downloadPhotoExport();
    } catch (err) {
      if (!(err instanceof ApiError) || err.status !== 409) throw err;

      const pendingCount = await refreshPendingPhotoCount();
      if (!(await confirmPendingExport(pendingCount))) return null;
      return downloadPhotoExport(true);
    }
  }

  async function shareDownloadedPhotos(file: File) {
    try {
      // Opens the native share sheet and waits until the user finishes or
      // dismisses it, so the downloaded archive remains available throughout.
      await Sharing.shareAsync(file.uri, {
        mimeType: 'application/zip',
        UTI: 'public.zip-archive',
      });
    } finally {
      // The zip is named after the insured, not the export, so idempotent
      // downloads only ever overwrite the same job's file — exporting several
      // jobs would otherwise leave a cached zip per job, each potentially
      // hundreds of MB. iOS copies the file during the share itself, so it is
      // safe to drop once shareAsync settles.
      if (file.exists) file.delete();
    }
  }

  async function sharePhotos() {
    setBusyArtifact('photos');
    try {
      const file = await downloadConfirmedPhotoExport();
      if (file) await shareDownloadedPhotos(file);
    } catch (err) {
      logger.error('failed to export photos', err);
      Alert.alert(
        'Error',
        err instanceof Error ? err.message : 'Failed to export photos.',
      );
    } finally {
      setBusyArtifact(null);
    }
  }

  async function sharePdf() {
    setBusyArtifact('pdf');
    try {
      // The demo sheet is derived from the job's rooms and line items, so it is
      // rebuilt on every share. Reusing the stored PDF would mean shipping a
      // sheet that silently predates the latest edits, and there is no
      // server-side signal for when a job's contents last changed. Generate
      // already responds with a fresh presigned URL, so this stays one request.
      //
      // Posted directly rather than through a useMutation: the app-wide
      // MutationCache alerts on every mutation failure, which would stack a
      // second dialog on top of the one this function's catch already shows.
      const { url } = await api.post<GeneratedPdf>(`/jobs/${jobId}/pdf`, {});

      // The sheet now exists server-side even if sharing fails below, so the
      // job's pdf_generated_at is refreshed here rather than after the share.
      // Exact: regenerating a PDF changes neither line items nor photos, so a
      // prefix match would only refetch those for nothing.
      void queryClient.invalidateQueries({
        queryKey: ['jobs', jobId],
        exact: true,
      });

      const file = new File(Paths.cache, `demo-sheet-${jobId}.pdf`);
      if (file.exists) file.delete();
      await File.downloadFileAsync(url, file);
      await Sharing.shareAsync(file.uri, {
        mimeType: 'application/pdf',
        UTI: 'com.adobe.pdf',
      });
    } catch (err) {
      logger.error('failed to share pdf', err);
      Alert.alert(
        'Error',
        err instanceof Error ? err.message : 'Failed to share PDF.',
      );
    } finally {
      setBusyArtifact(null);
    }
  }

  return {
    sharePdf,
    sharePhotos,
    busyArtifact,
    photoCount,
    isPhotoExportSlow: photoCount >= SLOW_PHOTO_EXPORT_THRESHOLD,
  };
}
