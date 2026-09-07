import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useReducer, useRef, useState } from 'react';
import { ApiError, useApiClient } from '../api';
import {
  deleteStoredImage,
  discardPendingImage,
  fetchJobImageRecords,
  submitImageUpload,
  type ImageRecord,
  type ImageUploadAttempt,
  type UploadAsset,
} from '../imageApi';
import { resolveDeviceTimeZone } from '../dates';
import {
  flattenPhotoGroups,
  groupRoomPhotosByDate,
  reconcileRoomPhotos,
  selectViewerImageRecords,
  sessionRoomPhotosReducer,
} from '../roomPhotos';

export type { UploadAsset } from '../imageApi';

// Produces the bytes to upload. Deliberately lazy: preparing a library pick
// means decoding and re-encoding a full-resolution image, and running that
// before the photo reaches state would hold the thumbnail off screen for the
// whole transcode — the exact delay the optimistic tile exists to cover.
type PrepareUploadAsset = () => Promise<UploadAsset>;

type PendingUpload = {
  // Shown in the tile immediately. Stays the source for the local preview even
  // after the upload succeeds, so the already-painted image is never swapped
  // for the transcoded copy and forced to decode again.
  previewUri: string;
  prepareUploadAsset: PrepareUploadAsset;
  // Created once the asset resolves, then reused: a retry must not pay for a
  // second transcode, and the attempt carries the presigned ID that makes
  // retrying safe.
  attempt?: ImageUploadAttempt;
};

export function useRoomPhotos(jobId: string, roomId: string) {
  const api = useApiClient();
  const apiRef = useRef(api);
  apiRef.current = api;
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
  // A ref keeps each photo's in-flight upload state tied to its local photo ID
  // without coupling concurrent uploads to React renders.
  const pendingUploadsByLocalPhotoId = useRef(new Map<string, PendingUpload>());
  const localPhotoIdsBeingUploaded = useRef(new Set<string>());
  const nextLocalPhotoId = useRef(0);
  // Transcodes run one at a time. Each one decodes a full-resolution bitmap, so
  // a multi-photo selection running them in parallel is a memory spike for no
  // perceived gain — every thumbnail is already on screen by this point, and
  // only the upload is still outstanding.
  const transcodeQueue = useRef<Promise<unknown>>(Promise.resolve());
  const isMounted = useRef(true);

  useEffect(() => {
    isMounted.current = true;
    return () => {
      isMounted.current = false;
      for (const [localPhotoId, pendingUpload] of pendingUploadsByLocalPhotoId.current) {
        if (localPhotoIdsBeingUploaded.current.has(localPhotoId)) continue;
        const imageId = pendingUpload.attempt?.presignedImageId;
        if (imageId) void discardPendingImage(apiRef.current, jobId, imageId);
      }
    };
  }, [jobId]);

  const queueTranscode = useCallback((prepareUploadAsset: PrepareUploadAsset) => {
    // Chain onto both outcomes: one photo failing to transcode must not stall
    // the rest of the selection behind a rejected promise.
    const transcode = transcodeQueue.current.then(
      () => prepareUploadAsset(),
      () => prepareUploadAsset(),
    );
    transcodeQueue.current = transcode.catch(() => undefined);
    return transcode;
  }, []);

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
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'job-report-status'] });
      // The photo is now gone from both sources, so it no longer needs hiding.
      unmarkImageDeleted(imageRecordId);
    },
  });

  const submitPhoto = useCallback(
    async (localPhotoId: string) => {
      if (localPhotoIdsBeingUploaded.current.has(localPhotoId)) return;
      const pendingUpload = pendingUploadsByLocalPhotoId.current.get(localPhotoId);
      if (!pendingUpload) return;
      localPhotoIdsBeingUploaded.current.add(localPhotoId);
      dispatchSessionRoomPhoto({ type: 'upload-started', localPhotoId });
      try {
        if (!pendingUpload.attempt) {
          const uploadAsset = await queueTranscode(pendingUpload.prepareUploadAsset);
          pendingUpload.attempt = { asset: uploadAsset };
        }
        const imageRecord = await submitImageUpload(
          api,
          jobId,
          roomId,
          pendingUpload.attempt,
          () => {
            void queryClient.invalidateQueries({
              queryKey: ['jobs', jobId, 'job-report-status'],
            });
          },
        );
        dispatchSessionRoomPhoto({
          type: 'upload-succeeded',
          localPhotoId,
          localUri: pendingUpload.previewUri,
          imageRecord,
        });
        pendingUploadsByLocalPhotoId.current.delete(localPhotoId);
        // The confirm response is the upload source of truth, so write it
        // straight into the cache. Re-fetching would re-presign every image
        // URL, and a changed URL makes expo-image reload thumbnails that are
        // already on screen (a visible flash).
        queryClient.setQueryData<ImageRecord[]>(['jobs', jobId, 'images'], (current) => {
          const imageRecords = current ?? [];
          if (imageRecords.some((record) => record.id === imageRecord.id)) return imageRecords;
          return [...imageRecords, imageRecord];
        });
        queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'job-report-status'] });
      } catch {
        if (!isMounted.current) {
          if (pendingUpload.attempt?.presignedImageId) {
            try {
              await discardPendingImage(apiRef.current, jobId, pendingUpload.attempt.presignedImageId);
              pendingUploadsByLocalPhotoId.current.delete(localPhotoId);
            } catch {
              // The server reconciler remains the fallback for an offline cleanup.
            }
          }
          return;
        }
        dispatchSessionRoomPhoto({ type: 'upload-failed', localPhotoId });
        queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'job-report-status'] });
      } finally {
        localPhotoIdsBeingUploaded.current.delete(localPhotoId);
      }
    },
    [api, jobId, queryClient, queueTranscode, roomId],
  );

  // Takes a preview URI rather than the finished upload asset so the tile can
  // render on this tick. Everything expensive hangs off prepareUploadAsset,
  // which runs after the photo is already visible.
  const addPhoto = useCallback(
    (previewUri: string, prepareUploadAsset: PrepareUploadAsset) => {
      const localPhotoId = `local-${nextLocalPhotoId.current++}`;
      pendingUploadsByLocalPhotoId.current.set(localPhotoId, { previewUri, prepareUploadAsset });
      dispatchSessionRoomPhoto({ type: 'photo-added', localPhotoId, localUri: previewUri });
      void submitPhoto(localPhotoId);
    },
    [submitPhoto],
  );

  const retryPhotoUpload = useCallback(
    (localPhotoId: string) => {
      void submitPhoto(localPhotoId);
    },
    [submitPhoto],
  );

  const discardUploadMutation = useMutation({
    mutationFn: async (localPhotoId: string) => {
      const pendingUpload = pendingUploadsByLocalPhotoId.current.get(localPhotoId);
      const pendingImageId = pendingUpload?.attempt?.presignedImageId;
      if (pendingImageId) {
        try {
          await discardPendingImage(api, jobId, pendingImageId);
        } catch (error) {
          if (!(error instanceof ApiError) || (error.status !== 404 && error.status !== 409)) {
            throw error;
          }
        }
      }
      return localPhotoId;
    },
    onSuccess: (localPhotoId) => {
      pendingUploadsByLocalPhotoId.current.delete(localPhotoId);
      dispatchSessionRoomPhoto({ type: 'upload-discarded', localPhotoId });
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'job-report-status'] });
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'images'] });
    },
  });

  const roomImageRecords = (jobImageRecordsQuery.data ?? []).filter(
    (imageRecord) => imageRecord.roomId === roomId,
  );
  const roomPhotos = reconcileRoomPhotos(roomImageRecords, sessionRoomPhotos, deletedImageRecordIds);
  const photoGroups = groupRoomPhotosByDate(roomPhotos, new Date(), resolveDeviceTimeZone());
  const groupedRoomPhotos = flattenPhotoGroups(photoGroups);
  const viewerImageRecords = selectViewerImageRecords(groupedRoomPhotos);

  return {
    photoGroups,
    viewerImageRecords,
    photoCount: groupedRoomPhotos.length,
    addPhoto,
    retryPhotoUpload,
    discardFailedUpload: discardUploadMutation.mutateAsync,
    deletePhoto: deleteMutation.mutateAsync,
  };
}
