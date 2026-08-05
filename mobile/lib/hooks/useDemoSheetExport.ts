import { useQueryClient } from '@tanstack/react-query';
import { File, Paths } from 'expo-file-system';
import * as Sharing from 'expo-sharing';
import { useState } from 'react';
import { Alert } from 'react-native';
import { useApiClient } from '../api';
import { logger } from '../logger';

type GeneratedPdf = { url: string; generated_at: string };

/** Generates the job's demo sheet PDF and hands it to the native share sheet. */
export function useDemoSheetExport(jobId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();
  const [isSharing, setIsSharing] = useState(false);

  async function share() {
    setIsSharing(true);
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
      logger.error('failed to share demo sheet', err);
      Alert.alert(
        'Error',
        err instanceof Error ? err.message : 'Failed to share the demo sheet.',
      );
    } finally {
      setIsSharing(false);
    }
  }

  return { share, isSharing };
}
