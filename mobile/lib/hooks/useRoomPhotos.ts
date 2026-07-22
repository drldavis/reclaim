import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useReducer, useRef } from 'react';
import { useApiClient } from '../api';
import {
  deleteStoredImage,
  fetchJobImageRecords,
  submitImageUpload,
  type ImageRecord,
  type ImageUploadAttempt,
  type UploadAsset,
} from '../imageApi';
import { localRoomPhotosReducer, reconcileRoomPhotos } from '../roomPhotos';

export type { UploadAsset } from '../imageApi';

export function useRoomPhotos(jobId: string, roomId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  const [localRoomPhotos, dispatchLocalRoomPhoto] = useReducer(localRoomPhotosReducer, []);
  // A ref keeps each retryable attempt and presigned image ID tied to its local
  // photo without coupling parallel uploads to React renders.
  const uploadAttemptsByPhotoId = useRef(new Map<string, ImageUploadAttempt>());
  const activePhotoUploadIds = useRef(new Set<string>());
  const nextLocalPhotoId = useRef(0);

  const jobImageRecordsQuery = useQuery<ImageRecord[]>({
    queryKey: ['jobs', jobId, 'images'],
    queryFn: () => fetchJobImageRecords(api, jobId),
    enabled: !!jobId,
  });

  const deleteMutation = useMutation({
    mutationFn: (imageRecordId: string) => deleteStoredImage(api, imageRecordId),
    onSuccess: (_, imageRecordId) => {
      dispatchLocalRoomPhoto({ type: 'photo-deleted', imageRecordId });
      queryClient.setQueryData<ImageRecord[]>(['jobs', jobId, 'images'], (current) =>
        current?.filter((imageRecord) => imageRecord.id !== imageRecordId),
      );
      void queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'images'] });
    },
  });

  const submitPhoto = useCallback(
    async (localPhotoId: string, attempt: ImageUploadAttempt) => {
      if (activePhotoUploadIds.current.has(localPhotoId)) return;
      activePhotoUploadIds.current.add(localPhotoId);
      dispatchLocalRoomPhoto({ type: 'upload-started', localPhotoId });
      try {
        const imageRecord = await submitImageUpload(api, jobId, roomId, attempt);
        dispatchLocalRoomPhoto({
          type: 'upload-succeeded',
          localPhotoId,
          localUri: attempt.asset.uri,
          imageRecord,
        });
        uploadAttemptsByPhotoId.current.delete(localPhotoId);
        // A successful confirm response is the upload source of truth. Refresh
        // in the background; a failed refetch must not mark the upload failed.
        void queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'images'] });
      } catch {
        dispatchLocalRoomPhoto({ type: 'upload-failed', localPhotoId });
      } finally {
        activePhotoUploadIds.current.delete(localPhotoId);
      }
    },
    [api, jobId, queryClient, roomId],
  );

  const addPhoto = useCallback(
    (asset: UploadAsset) => {
      const localPhotoId = `local-${nextLocalPhotoId.current++}`;
      const attempt = { asset };
      uploadAttemptsByPhotoId.current.set(localPhotoId, attempt);
      dispatchLocalRoomPhoto({ type: 'photo-added', localPhotoId, localUri: asset.uri });
      void submitPhoto(localPhotoId, attempt);
    },
    [submitPhoto],
  );

  const retryPhotoUpload = useCallback(
    (localPhotoId: string) => {
      const attempt = uploadAttemptsByPhotoId.current.get(localPhotoId);
      if (!attempt) return;
      void submitPhoto(localPhotoId, attempt);
    },
    [submitPhoto],
  );

  const roomImageRecords = (jobImageRecordsQuery.data ?? []).filter(
    (imageRecord) => imageRecord.roomId === roomId,
  );
  const roomPhotos = reconcileRoomPhotos(roomImageRecords, localRoomPhotos);

  return {
    roomPhotos,
    addPhoto,
    retryPhotoUpload,
    deletePhoto: deleteMutation.mutateAsync,
  };
}
