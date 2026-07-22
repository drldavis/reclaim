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

type RetriableUpload = {
  asset: UploadAsset;
  // Kept until confirmation succeeds or the API says the attempt is absent or
  // unusable. A failed tile retries this ID before creating another row.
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
  // Upload attempts for retry, keyed by localId. A ref keeps each presigned
  // image ID available across renders without coupling parallel uploads.
  const pendingAttempts = useRef(new Map<string, RetriableUpload>());
  const uploadsInFlight = useRef(new Set<string>());
  const nextLocalId = useRef(0);

  const imagesQuery = useQuery<ImageRecord[]>({
    queryKey: ['jobs', jobId, 'images'],
    queryFn: async () => {
      const raw = await api.get<ApiImage[]>(`/jobs/${jobId}/images`);
      return raw.map(toImageRecord);
    },
    enabled: !!jobId,
  });

  const performUpload = useCallback(
    async (upload: RetriableUpload) => {
      const confirm = (imageId: string) =>
        api.post<ApiImage>(`/jobs/${jobId}/images/${imageId}/confirm`, {});

      // A retry always resolves the previous attempt first. Transient failures
      // leave imageId intact; 404/409 authoritatively establish that it is safe
      // to request a replacement presign.
      if (upload.presignedImageId) {
        try {
          return await confirm(upload.presignedImageId);
        } catch (error) {
          if (!canReplaceUploadAttempt(error)) throw error;
          upload.presignedImageId = undefined;
        }
      }

      const file = new File(upload.asset.uri);
      const contentType = upload.asset.mimeType || file.type || 'image/jpeg';
      const presigned = await api.post<PresignedUpload>(`/jobs/${jobId}/images/presign`, {
        room_id: roomId,
        content_type: contentType,
        content_length: file.size,
      });

      // Store the ID before starting the unauthenticated request. Even if the
      // PUT outcome is uncertain, confirmation (now or on tile retry) can
      // recover an object that reached R2.
      upload.presignedImageId = presigned.image_id;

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
        // Confirmation below is the source of truth.
      }

      try {
        return await confirm(presigned.image_id);
      } catch (error) {
        if (canReplaceUploadAttempt(error)) upload.presignedImageId = undefined;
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

  const runUpload = useCallback(
    async (localId: string, upload: RetriableUpload) => {
      if (uploadsInFlight.current.has(localId)) return;
      uploadsInFlight.current.add(localId);
      setLocalPhotos((current) =>
        current.map((photo) =>
          photo.key === localId && photo.status !== 'ready'
            ? { ...photo, status: 'uploading' as const }
            : photo,
        ),
      );
      try {
        const confirmed = await performUpload(upload);
        setLocalPhotos((current) =>
          current.map((photo) =>
            photo.key === localId
              ? {
                  key: localId,
                  status: 'ready' as const,
                  localUri: upload.asset.uri,
                  image: toImageRecord(confirmed),
                }
              : photo,
          ),
        );
        pendingAttempts.current.delete(localId);
        // Confirmation is the upload source of truth. Refresh the server list in
        // the background; a failed refetch must not turn a completed upload into
        // a failed tile.
        void queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'images'] });
      } catch {
        setLocalPhotos((current) =>
          current.map((photo) =>
            photo.key === localId && photo.status !== 'ready'
              ? { ...photo, status: 'failed' as const }
              : photo,
          ),
        );
      } finally {
        uploadsInFlight.current.delete(localId);
      }
    },
    [jobId, performUpload, queryClient],
  );

  const uploadImage = useCallback(
    (asset: UploadAsset) => {
      const localId = `local-${nextLocalId.current++}`;
      const upload = { asset };
      pendingAttempts.current.set(localId, upload);
      setLocalPhotos((current) => [
        ...current,
        { key: localId, localUri: asset.uri, status: 'uploading' },
      ]);
      void runUpload(localId, upload);
    },
    [runUpload],
  );

  const retry = useCallback(
    (localId: string) => {
      const upload = pendingAttempts.current.get(localId);
      if (!upload) return;
      void runUpload(localId, upload);
    },
    [runUpload],
  );

  const localByImageId = new Map(
    localPhotos.flatMap((photo) =>
      photo.status === 'ready' ? ([[photo.image.id, photo]] as const) : [],
    ),
  );
  const refreshedLocalImageIds = new Set<string>();
  const serverPhotos: LocalRoomPhoto[] = (imagesQuery.data ?? [])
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
    isLoading: imagesQuery.isLoading,
    error: imagesQuery.error,
    uploadImage,
    retry,
    deleteImage: deleteMutation.mutateAsync,
    isDeleting: deleteMutation.isPending,
  };
}
