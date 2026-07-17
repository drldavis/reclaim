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

export type PendingUpload = {
  localId: string;
  uri: string;
  status: 'uploading' | 'failed';
};

export type UploadAsset = {
  uri: string;
  mimeType?: string;
};

type UploadAttempt = {
  asset: UploadAsset;
  // Kept until confirmation succeeds or the API says the attempt is absent or
  // unusable. A failed tile retries this ID before creating another row.
  imageId?: string;
};

function isUnavailableUpload(error: unknown): error is ApiError {
  return error instanceof ApiError && (error.status === 404 || error.status === 409);
}

export function useRoomImages(jobId: string, roomId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  const [pending, setPending] = useState<PendingUpload[]>([]);
  // Upload attempts for retry, keyed by localId. A ref keeps each presigned
  // image ID available across renders without coupling parallel uploads.
  const pendingAttempts = useRef(new Map<string, UploadAttempt>());
  const uploadsInFlight = useRef(new Set<string>());
  const nextLocalId = useRef(0);

  const imagesQuery = useQuery<ImageRecord[]>({
    queryKey: ['jobs', jobId, 'images'],
    queryFn: async () => {
      const raw = await api.get<ApiImage[]>(`/jobs/${jobId}/images`);
      return raw.map((img) => ({
        id: img.id,
        roomId: img.room_id,
        url: img.url,
        contentType: img.content_type,
        createdAt: img.created_at,
      }));
    },
    enabled: !!jobId,
  });

  const uploadMutation = useMutation({
    mutationFn: async ({ localId, attempt }: { localId: string; attempt: UploadAttempt }) => {
      const confirm = (imageId: string) =>
        api.post<ApiImage>(`/jobs/${jobId}/images/${imageId}/confirm`, {});

      // A retry always resolves the previous attempt first. Transient failures
      // leave imageId intact; 404/409 authoritatively establish that it is safe
      // to request a replacement presign.
      if (attempt.imageId) {
        try {
          return await confirm(attempt.imageId);
        } catch (error) {
          if (!isUnavailableUpload(error)) throw error;
          attempt.imageId = undefined;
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
      // PUT outcome is uncertain, confirmation (now or on tile retry) can
      // recover an object that reached R2.
      attempt.imageId = presigned.image_id;
      pendingAttempts.current.set(localId, attempt);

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
        if (isUnavailableUpload(error)) attempt.imageId = undefined;
        throw error;
      }
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'images'] });
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (imageId: string) => api.del(`/images/${imageId}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'images'] });
    },
  });

  const runUpload = useCallback(
    async (localId: string, attempt: UploadAttempt) => {
      if (uploadsInFlight.current.has(localId)) return;
      uploadsInFlight.current.add(localId);
      setPending((prev) =>
        prev.map((p) => (p.localId === localId ? { ...p, status: 'uploading' as const } : p)),
      );
      try {
        await uploadMutation.mutateAsync({ localId, attempt });
        pendingAttempts.current.delete(localId);
        setPending((prev) => prev.filter((p) => p.localId !== localId));
      } catch {
        // Failure is surfaced in the grid via the failed tile; the user can
        // retry from there.
        setPending((prev) =>
          prev.map((p) => (p.localId === localId ? { ...p, status: 'failed' as const } : p)),
        );
      } finally {
        uploadsInFlight.current.delete(localId);
      }
    },
    [uploadMutation],
  );

  const uploadImage = useCallback(
    (asset: UploadAsset) => {
      const localId = `local-${nextLocalId.current++}`;
      const attempt = { asset };
      pendingAttempts.current.set(localId, attempt);
      setPending((prev) => [...prev, { localId, uri: asset.uri, status: 'uploading' }]);
      void runUpload(localId, attempt);
    },
    [runUpload],
  );

  const retry = useCallback(
    (localId: string) => {
      const attempt = pendingAttempts.current.get(localId);
      if (!attempt) return;
      void runUpload(localId, attempt);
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
