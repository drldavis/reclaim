import type { ImageRecord } from './imageApi';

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

export type LocalRoomPhoto = PendingRoomPhoto | ReadyRoomPhoto;

export type RoomPhoto = PendingRoomPhoto | (ReadyRoomPhoto & { viewerIndex: number });

export function getViewerImages(photos: RoomPhoto[]): ImageRecord[] {
  return photos.reduce<ImageRecord[]>((images, photo) => {
    if (photo.status === 'ready') images[photo.viewerIndex] = photo.image;
    return images;
  }, []);
}

export type LocalRoomPhotoAction =
  | { type: 'photo-added'; localPhotoId: string; localUri: string }
  | { type: 'upload-started'; localPhotoId: string }
  | { type: 'upload-succeeded'; localPhotoId: string; localUri: string; image: ImageRecord }
  | { type: 'upload-failed'; localPhotoId: string }
  | { type: 'photo-deleted'; imageId: string };

export function localRoomPhotosReducer(
  photos: LocalRoomPhoto[],
  action: LocalRoomPhotoAction,
): LocalRoomPhoto[] {
  switch (action.type) {
    case 'photo-added':
      return [
        ...photos,
        { key: action.localPhotoId, localUri: action.localUri, status: 'uploading' },
      ];
    case 'upload-started':
      return photos.map((photo) =>
        photo.key === action.localPhotoId && photo.status !== 'ready'
          ? { ...photo, status: 'uploading' }
          : photo,
      );
    case 'upload-succeeded':
      return photos.map((photo) =>
        photo.key === action.localPhotoId
          ? {
              key: action.localPhotoId,
              status: 'ready',
              localUri: action.localUri,
              image: action.image,
            }
          : photo,
      );
    case 'upload-failed':
      return photos.map((photo) =>
        photo.key === action.localPhotoId && photo.status !== 'ready'
          ? { ...photo, status: 'failed' }
          : photo,
      );
    case 'photo-deleted':
      return photos.filter(
        (photo) => photo.status !== 'ready' || photo.image.id !== action.imageId,
      );
  }
}

export function buildRoomPhotos(
  jobImageRecords: ImageRecord[],
  roomId: string,
  localPhotos: LocalRoomPhoto[],
): RoomPhoto[] {
  const localByImageId = new Map(
    localPhotos.flatMap((photo) =>
      photo.status === 'ready' ? ([[photo.image.id, photo]] as const) : [],
    ),
  );
  const refreshedLocalImageIds = new Set<string>();
  const serverPhotos: LocalRoomPhoto[] = jobImageRecords
    .filter((image) => image.roomId === roomId)
    .map((image) => {
      const local = localByImageId.get(image.id);
      if (!local) return { key: image.id, status: 'ready', image };

      refreshedLocalImageIds.add(image.id);
      return { ...local, image };
    });
  const mergedPhotos = [
    ...serverPhotos,
    ...localPhotos.filter(
      (photo) => photo.status !== 'ready' || !refreshedLocalImageIds.has(photo.image.id),
    ),
  ];
  let viewerIndex = 0;
  return mergedPhotos.map((photo) => {
    if (photo.status !== 'ready') return photo;
    return { ...photo, viewerIndex: viewerIndex++ };
  });
}
