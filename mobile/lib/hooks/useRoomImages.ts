import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useRef, useState } from 'react';
import { useApiClient } from '../api';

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

export type PendingUpload = {
  localId: string;
  uri: string;
  status: 'uploading' | 'failed';
};

export type UploadAsset = {
  uri: string;
  mimeType?: string;
};

function extensionForMime(mime: string): string {
  return mime === 'image/png' ? 'png' : 'jpg';
}

export function useRoomImages(jobId: string, roomId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  const [pending, setPending] = useState<PendingUpload[]>([]);
  // Assets for retry, keyed by localId. A ref so retry always sees the latest
  // without re-creating callbacks.
  const pendingAssets = useRef(new Map<string, UploadAsset>());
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
    mutationFn: async (asset: UploadAsset) => {
      const type = asset.mimeType ?? 'image/jpeg';
      const form = new FormData();
      // React Native FormData file shape: { uri, name, type }.
      form.append('file', {
        uri: asset.uri,
        name: `photo.${extensionForMime(type)}`,
        type,
      } as unknown as Blob);
      form.append('room_id', roomId);
      return api.postForm<ApiImage>(`/jobs/${jobId}/images`, form);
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
    async (localId: string, asset: UploadAsset) => {
      setPending((prev) =>
        prev.map((p) => (p.localId === localId ? { ...p, status: 'uploading' as const } : p)),
      );
      try {
        await uploadMutation.mutateAsync(asset);
        pendingAssets.current.delete(localId);
        setPending((prev) => prev.filter((p) => p.localId !== localId));
      } catch {
        // Failure is surfaced in the grid via the failed tile; the user can
        // retry from there.
        setPending((prev) =>
          prev.map((p) => (p.localId === localId ? { ...p, status: 'failed' as const } : p)),
        );
      }
    },
    [uploadMutation],
  );

  const uploadImage = useCallback(
    (asset: UploadAsset) => {
      const localId = `local-${nextLocalId.current++}`;
      pendingAssets.current.set(localId, asset);
      setPending((prev) => [...prev, { localId, uri: asset.uri, status: 'uploading' }]);
      void runUpload(localId, asset);
    },
    [runUpload],
  );

  const retry = useCallback(
    (localId: string) => {
      const asset = pendingAssets.current.get(localId);
      if (!asset) return;
      void runUpload(localId, asset);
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
