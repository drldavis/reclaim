import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { fetch as expoFetch } from 'expo/fetch';
import { File } from 'expo-file-system';
import { useCallback, useRef, useState } from 'react';
import { ApiError, useApiClient } from '../api';

export type ImageRecord = {
  id: string;
  roomId: string;
  url: string;
  contentType: string;
  createdAt: string;
};

// Wire shape returned by the Go API (snake_case per its JSON convention).
type ApiImage = {
  id: string;
  room_id: string;
  url: string;
  content_type: string;
  created_at: string;
};

type PresignedUpload = {
  image_id: string;
  upload_url: string;
  upload_headers: Record<string, string>;
};

type PendingRoomPhoto = {
  key: string;
  status: 'uploading' | 'failed';
  localUri: string;
};

type ReadyRoomPhoto = {
  key: string;
  // The API has supplied a confirmed remote image record. The remote bitmap
  // may still be loading, so ready does not mean it is already visible.
  status: 'ready';
  localUri?: string;
  image: ImageRecord;
};

type LocalRoomPhoto = PendingRoomPhoto | ReadyRoomPhoto;

export type RoomPhoto = PendingRoomPhoto | (ReadyRoomPhoto & { viewerIndex: number });

export type UploadAsset = {
  uri: string;
  mimeType?: string;
};

type PhotoUploadAttempt = {
  asset: UploadAsset;
  // Kept until the confirm endpoint succeeds or the API says the attempt is
  // absent or unusable. A failed tile retries this ID before creating a row.
  presignedImageId?: string;
};

function toImageRecord(image: ApiImage): ImageRecord {
  return {
    id: image.id,
    roomId: image.room_id,
    url: image.url,
    contentType: image.content_type,
    createdAt: image.created_at,
  };
}

function canReplaceUploadAttempt(error: unknown): error is ApiError {
  return error instanceof ApiError && (error.status === 404 || error.status === 409);
}

export function useRoomImages(jobId: string, roomId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  const [localPhotos, setLocalPhotos] = useState<LocalRoomPhoto[]>([]);
  // A ref keeps each retryable attempt and presigned image ID tied to its local
  // photo without coupling parallel uploads to React renders.
  const uploadAttemptsByPhotoId = useRef(new Map<string, PhotoUploadAttempt>());
  const activePhotoUploadIds = useRef(new Set<string>());
  const nextLocalPhotoId = useRef(0);

  const jobImagesQuery = useQuery<ImageRecord[]>({
    queryKey: ['jobs', jobId, 'images'],
    queryFn: async () => {
      const raw = await api.get<ApiImage[]>(`/jobs/${jobId}/images`);
      return raw.map(toImageRecord);
    },
    enabled: !!jobId,
  });

  const uploadAndConfirmImage = useCallback(
    async (attempt: PhotoUploadAttempt) => {
      const confirmImage = (imageId: string) =>
        api.post<ApiImage>(`/jobs/${jobId}/images/${imageId}/confirm`, {});

      // A retry always resolves the previous attempt first. Transient failures
      // preserve the presigned image ID; 404/409 establish that it is safe to
      // request a replacement presign.
      if (attempt.presignedImageId) {
        try {
          return await confirmImage(attempt.presignedImageId);
        } catch (error) {
          if (!canReplaceUploadAttempt(error)) throw error;
          attempt.presignedImageId = undefined;
        }
      }

      const file = new File(attempt.asset.uri);
      const contentType = attempt.asset.mimeType || file.type || 'image/jpeg';
      const presigned = await api.post<PresignedUpload>(`/jobs/${jobId}/images/presign`, {
        room_id: roomId,
        content_type: contentType,
        content_length: file.size,
      });

      // Store the ID before starting the unauthenticated request. Even if the
      // PUT outcome is uncertain, the confirm endpoint (now or on tile retry)
      // can recover an object that reached R2.
      attempt.presignedImageId = presigned.image_id;

      try {
        // Expo fetch understands expo-file-system File bodies and streams their
        // bytes. Bypassing useApiClient also ensures R2 receives only the exact
        // signed headers, never the Clerk bearer token.
        await expoFetch(presigned.upload_url, {
          method: 'PUT',
          headers: presigned.upload_headers,
          body: file,
        });
      } catch {
        // A network exception does not tell us whether R2 committed the body.
        // The confirm endpoint below is the source of truth.
      }

      try {
        return await confirmImage(presigned.image_id);
      } catch (error) {
        if (canReplaceUploadAttempt(error)) attempt.presignedImageId = undefined;
        throw error;
      }
    },
    [api, jobId, roomId],
  );

  const deleteMutation = useMutation({
    mutationFn: (imageId: string) => api.del(`/images/${imageId}`),
    onSuccess: (_, imageId) => {
      setLocalPhotos((current) =>
        current.filter((photo) => photo.status !== 'ready' || photo.image.id !== imageId),
      );
      queryClient.setQueryData<ImageRecord[]>(['jobs', jobId, 'images'], (current) =>
        current?.filter((image) => image.id !== imageId),
      );
      void queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'images'] });
    },
  });

  const uploadPhotoAndTrackStatus = useCallback(
    async (localPhotoId: string, attempt: PhotoUploadAttempt) => {
      if (activePhotoUploadIds.current.has(localPhotoId)) return;
      activePhotoUploadIds.current.add(localPhotoId);
      setLocalPhotos((current) =>
        current.map((photo) =>
          photo.key === localPhotoId && photo.status !== 'ready'
            ? { ...photo, status: 'uploading' as const }
            : photo,
        ),
      );
      try {
        const confirmedImage = await uploadAndConfirmImage(attempt);
        setLocalPhotos((current) =>
          current.map((photo) =>
            photo.key === localPhotoId
              ? {
                  key: localPhotoId,
                  status: 'ready' as const,
                  localUri: attempt.asset.uri,
                  image: toImageRecord(confirmedImage),
                }
              : photo,
          ),
        );
        uploadAttemptsByPhotoId.current.delete(localPhotoId);
        // A successful confirm response is the upload source of truth. Refresh
        // in the background; a failed refetch must not mark the upload failed.
        void queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'images'] });
      } catch {
        setLocalPhotos((current) =>
          current.map((photo) =>
            photo.key === localPhotoId && photo.status !== 'ready'
              ? { ...photo, status: 'failed' as const }
              : photo,
          ),
        );
      } finally {
        activePhotoUploadIds.current.delete(localPhotoId);
      }
    },
    [jobId, queryClient, uploadAndConfirmImage],
  );

  const addPhoto = useCallback(
    (asset: UploadAsset) => {
      const localPhotoId = `local-${nextLocalPhotoId.current++}`;
      const attempt = { asset };
      uploadAttemptsByPhotoId.current.set(localPhotoId, attempt);
      setLocalPhotos((current) => [
        ...current,
        { key: localPhotoId, localUri: asset.uri, status: 'uploading' },
      ]);
      void uploadPhotoAndTrackStatus(localPhotoId, attempt);
    },
    [uploadPhotoAndTrackStatus],
  );

  const retryPhotoUpload = useCallback(
    (localPhotoId: string) => {
      const attempt = uploadAttemptsByPhotoId.current.get(localPhotoId);
      if (!attempt) return;
      void uploadPhotoAndTrackStatus(localPhotoId, attempt);
    },
    [uploadPhotoAndTrackStatus],
  );

  const localByImageId = new Map(
    localPhotos.flatMap((photo) =>
      photo.status === 'ready' ? ([[photo.image.id, photo]] as const) : [],
    ),
  );
  const refreshedLocalImageIds = new Set<string>();
  const serverPhotos: LocalRoomPhoto[] = (jobImagesQuery.data ?? [])
    .filter((image) => image.roomId === roomId)
    .map((image) => {
      const local = localByImageId.get(image.id);
      if (!local) return { key: image.id, status: 'ready', image };

      refreshedLocalImageIds.add(image.id);
      return { ...local, image };
    });
  const photoStates = [
    ...serverPhotos,
    ...localPhotos.filter(
      (photo) => photo.status !== 'ready' || !refreshedLocalImageIds.has(photo.image.id),
    ),
  ];
  const readyImages: ImageRecord[] = [];
  const photos: RoomPhoto[] = photoStates.map((photo) => {
    if (photo.status !== 'ready') return photo;

    const viewerIndex = readyImages.length;
    readyImages.push(photo.image);
    return { ...photo, viewerIndex };
  });

  return {
    photos,
    readyImages,
    isLoading: jobImagesQuery.isLoading,
    error: jobImagesQuery.error,
    addPhoto,
    retryPhotoUpload,
    deletePhoto: deleteMutation.mutateAsync,
    isDeletingPhoto: deleteMutation.isPending,
  };
}
