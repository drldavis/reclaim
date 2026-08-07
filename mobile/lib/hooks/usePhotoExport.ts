import { Directory, File, Paths } from 'expo-file-system';
import * as Sharing from 'expo-sharing';
import { useState } from 'react';
import { Alert } from 'react-native';
import { ApiError, useApiClient } from '../api';
import { logger } from '../logger';
import { resolveDeviceTimeZone } from '../dates';
import { useJobExportStatus } from './useJobExportStatus';

// Below this count the archive builds fast enough that warning about the wait
// is more alarming than useful.
const SLOW_EXPORT_PHOTO_THRESHOLD = 10;

function pendingExportMessage(pendingCount: number | null) {
  if (pendingCount === null || pendingCount < 1) {
    return 'Photos are still uploading. Export anyway?';
  }

  const noun = pendingCount === 1 ? 'photo' : 'photos';
  const verb = pendingCount === 1 ? 'is' : 'are';
  return `${pendingCount} ${noun} ${verb} still uploading. Export anyway?`;
}

/**
 * Downloads the job's photos as a zip and hands it to the native share sheet,
 * negotiating with the server when uploads are still in flight.
 */
export function usePhotoExport(jobId: string) {
  const api = useApiClient();
  const exportStatus = useJobExportStatus(jobId);
  const [isSharing, setIsSharing] = useState(false);
  const photoCount = exportStatus.data?.photo_count ?? 0;

  function confirmPendingExport(pendingCount: number | null) {
    return new Promise<boolean>((resolve) => {
      Alert.alert(
        'Photos Still Uploading',
        pendingExportMessage(pendingCount),
        [
          { text: 'Cancel', style: 'cancel', onPress: () => resolve(false) },
          { text: 'Export Anyway', onPress: () => resolve(true) },
        ],
        { onDismiss: () => resolve(false) },
      );
    });
  }

  function download(acknowledgePending = false) {
    const params = new URLSearchParams({ tz: resolveDeviceTimeZone() });
    if (acknowledgePending) params.set('acknowledge_pending', 'true');
    return api.downloadFile(
      `/jobs/${jobId}/images.zip?${params.toString()}`,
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

  // A 409 means uploads are still in flight; the server only builds the archive
  // once the user has explicitly accepted an incomplete one.
  async function downloadConfirmed() {
    try {
      return await download();
    } catch (err) {
      if (!(err instanceof ApiError) || err.status !== 409) throw err;

      const pendingCount = await refreshPendingPhotoCount();
      if (!(await confirmPendingExport(pendingCount))) return null;
      return download(true);
    }
  }

  async function shareArchive(file: File) {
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

  async function share() {
    setIsSharing(true);
    try {
      const file = await downloadConfirmed();
      if (file) await shareArchive(file);
    } catch (err) {
      logger.error('failed to export photos', err);
      Alert.alert(
        'Error',
        err instanceof Error ? err.message : 'Failed to export photos.',
      );
    } finally {
      setIsSharing(false);
    }
  }

  return {
    share,
    isSharing,
    photoCount,
    isSlowExport: photoCount >= SLOW_EXPORT_PHOTO_THRESHOLD,
  };
}
