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
  previewUri?: string;
  renderKey?: string;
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

export type PendingUpload = {
  localId: string;
  uri: string;
  status: 'uploading' | 'failed';
  imageId?: string;
};

export type UploadAsset = {
  uri: string;
  mimeType?: string;
};

type RetriableUpload = {
  asset: UploadAsset;
  // Kept until confirmation succeeds or the API says the attempt is absent or
  // unusable. A failed tile retries this ID before creating another row.
  imageId?: string;
};

function canReplaceUploadAttempt(error: unknown): error is ApiError {
  return error instanceof ApiError && (error.status === 404 || error.status === 409);
}

export function useRoomImages(jobId: string, roomId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  const [pending, setPending] = useState<PendingUpload[]>([]);
  // Upload attempts for retry, keyed by localId. A ref keeps each presigned
  // image ID available across renders without coupling parallel uploads.
  const pendingAttempts = useRef(new Map<string, RetriableUpload>());
  const uploadsInFlight = useRef(new Set<string>());
  // Keep the already-rendered local file available while the completed tile
  // loads its remote URL. Without it, swapping the pending tile for a new
  // remote Image component briefly renders an empty tile.
  const completedPreviews = useRef(new Map<string, { uri: string; renderKey: string }>());
  const nextLocalId = useRef(0);

  const imagesQuery = useQuery<ImageRecord[]>({
    queryKey: ['jobs', jobId, 'images'],
    queryFn: async () => {
      const raw = await api.get<ApiImage[]>(`/jobs/${jobId}/images`);
      return raw.map((img) => {
        const preview = completedPreviews.current.get(img.id);
        return {
          id: img.id,
          roomId: img.room_id,
          url: img.url,
          contentType: img.content_type,
          createdAt: img.created_at,
          previewUri: preview?.uri,
          renderKey: preview?.renderKey,
        };
      });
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
      if (upload.imageId) {
        try {
          return await confirm(upload.imageId);
        } catch (error) {
          if (!canReplaceUploadAttempt(error)) throw error;
          upload.imageId = undefined;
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
      upload.imageId = presigned.image_id;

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
        if (canReplaceUploadAttempt(error)) upload.imageId = undefined;
        throw error;
      }
    },
    [api, jobId, roomId],
  );

  const deleteMutation = useMutation({
    mutationFn: (imageId: string) => api.del(`/images/${imageId}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'images'] });
    },
  });

  const runUpload = useCallback(
    async (localId: string, upload: RetriableUpload) => {
      if (uploadsInFlight.current.has(localId)) return;
      uploadsInFlight.current.add(localId);
      setPending((prev) =>
        prev.map((p) => (p.localId === localId ? { ...p, status: 'uploading' as const } : p)),
      );
      try {
        const confirmed = await performUpload(upload);
        completedPreviews.current.set(confirmed.id, {
          uri: upload.asset.uri,
          renderKey: localId,
        });
        setPending((prev) =>
          prev.map((p) => (p.localId === localId ? { ...p, imageId: confirmed.id } : p)),
        );
        // Wait for the refetched list to include this image before dropping the
        // pending record. The completed tile inherits localId as its render key,
        // so React preserves the same tile and local image across the handoff.
        await queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'images'] });
        pendingAttempts.current.delete(localId);
        setPending((prev) => prev.filter((p) => p.localId !== localId));
      } catch {
        setPending((prev) =>
          prev.map((p) => (p.localId === localId ? { ...p, status: 'failed' as const } : p)),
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
      setPending((prev) => [...prev, { localId, uri: asset.uri, status: 'uploading' }]);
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

  const roomImages = (imagesQuery.data ?? []).filter((img) => img.roomId === roomId);

  return {
    images: roomImages,
    pending,
    isLoading: imagesQuery.isLoading,
    error: imagesQuery.error,
    uploadImage,
    retry,
    deleteImage: deleteMutation.mutateAsync,
    isDeleting: deleteMutation.isPending,
  };
}
