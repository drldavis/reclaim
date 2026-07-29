import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useReducer, useRef, useState } from 'react';
import { useApiClient } from '../api';
import {
  deleteStoredImage,
  fetchJobImageRecords,
  submitImageUpload,
  type ImageRecord,
  type ImageUploadAttempt,
  type UploadAsset,
} from '../imageApi';
import { reconcileRoomPhotos, sessionRoomPhotosReducer } from '../roomPhotos';

export type { UploadAsset } from '../imageApi';

export function useRoomPhotos(jobId: string, roomId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  const [sessionRoomPhotos, dispatchSessionRoomPhoto] = useReducer(sessionRoomPhotosReducer, []);
  // IDs deleted optimistically. reconcileRoomPhotos hides these so the thumbnail
  // disappears the instant the user taps delete; a failed delete drops the ID
  // back out and the photo reappears — no snapshot/restore of the sources.
  const [deletedImageRecordIds, setDeletedImageRecordIds] = useState<Set<string>>(new Set());

  const markImageDeleted = useCallback((imageRecordId: string) => {
    setDeletedImageRecordIds((current) => new Set(current).add(imageRecordId));
  }, []);

  const unmarkImageDeleted = useCallback((imageRecordId: string) => {
    setDeletedImageRecordIds((current) => {
      const next = new Set(current);
      next.delete(imageRecordId);
      return next;
    });
  }, []);
  // A ref keeps each retryable attempt and presigned image ID tied to its local
  // photo without coupling parallel uploads to React renders.
  const uploadAttemptsByLocalPhotoId = useRef(new Map<string, ImageUploadAttempt>());
  const localPhotoIdsBeingUploaded = useRef(new Set<string>());
  const nextLocalPhotoId = useRef(0);

  const jobImageRecordsQuery = useQuery<ImageRecord[]>({
    queryKey: ['jobs', jobId, 'images'],
    queryFn: () => fetchJobImageRecords(api, jobId),
    enabled: !!jobId,
  });

  const deleteMutation = useMutation({
    mutationFn: (imageRecordId: string) => deleteStoredImage(api, imageRecordId),
    // Hide the photo immediately; the server round-trip includes a synchronous
    // object-storage delete, so waiting for it to finish is what felt slow.
    onMutate: (imageRecordId) => markImageDeleted(imageRecordId),
    onError: (_error, imageRecordId) => unmarkImageDeleted(imageRecordId),
    onSuccess: (_, imageRecordId) => {
      dispatchSessionRoomPhoto({ type: 'photo-deleted', imageRecordId });
      // Drop the deleted record from the cache directly. Re-fetching would
      // re-presign every remaining image URL, and a changed URL makes
      // expo-image reload thumbnails that are already on screen (a flash).
      queryClient.setQueryData<ImageRecord[]>(['jobs', jobId, 'images'], (current) =>
        current?.filter((imageRecord) => imageRecord.id !== imageRecordId),
      );
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'export-status'] });
      // The photo is now gone from both sources, so it no longer needs hiding.
      unmarkImageDeleted(imageRecordId);
    },
  });

  const submitPhoto = useCallback(
    async (localPhotoId: string, attempt: ImageUploadAttempt) => {
      if (localPhotoIdsBeingUploaded.current.has(localPhotoId)) return;
      localPhotoIdsBeingUploaded.current.add(localPhotoId);
      dispatchSessionRoomPhoto({ type: 'upload-started', localPhotoId });
      try {
        const imageRecord = await submitImageUpload(api, jobId, roomId, attempt);
        dispatchSessionRoomPhoto({
          type: 'upload-succeeded',
          localPhotoId,
          localUri: attempt.asset.uri,
          imageRecord,
        });
        uploadAttemptsByLocalPhotoId.current.delete(localPhotoId);
        // The confirm response is the upload source of truth, so write it
        // straight into the cache. Re-fetching would re-presign every image
        // URL, and a changed URL makes expo-image reload thumbnails that are
        // already on screen (a visible flash).
        queryClient.setQueryData<ImageRecord[]>(['jobs', jobId, 'images'], (current) => {
          const imageRecords = current ?? [];
          if (imageRecords.some((record) => record.id === imageRecord.id)) return imageRecords;
          return [...imageRecords, imageRecord];
        });
        queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'export-status'] });
      } catch {
        dispatchSessionRoomPhoto({ type: 'upload-failed', localPhotoId });
      } finally {
        localPhotoIdsBeingUploaded.current.delete(localPhotoId);
      }
    },
    [api, jobId, queryClient, roomId],
  );

  const addPhoto = useCallback(
    (asset: UploadAsset) => {
      const localPhotoId = `local-${nextLocalPhotoId.current++}`;
      const attempt = { asset };
      uploadAttemptsByLocalPhotoId.current.set(localPhotoId, attempt);
      dispatchSessionRoomPhoto({ type: 'photo-added', localPhotoId, localUri: asset.uri });
      void submitPhoto(localPhotoId, attempt);
    },
    [submitPhoto],
  );

  const retryPhotoUpload = useCallback(
    (localPhotoId: string) => {
      const attempt = uploadAttemptsByLocalPhotoId.current.get(localPhotoId);
      if (!attempt) return;
      void submitPhoto(localPhotoId, attempt);
    },
    [submitPhoto],
  );

  const roomImageRecords = (jobImageRecordsQuery.data ?? []).filter(
    (imageRecord) => imageRecord.roomId === roomId,
  );
  const roomPhotos = reconcileRoomPhotos(roomImageRecords, sessionRoomPhotos, deletedImageRecordIds);

  return {
    roomPhotos,
    addPhoto,
    retryPhotoUpload,
    deletePhoto: deleteMutation.mutateAsync,
  };
}
