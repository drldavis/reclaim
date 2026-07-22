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
  imageRecord: ImageRecord;
};

export type LocalRoomPhoto = PendingRoomPhoto | ReadyRoomPhoto;

export type RoomPhoto = PendingRoomPhoto | (ReadyRoomPhoto & { viewerIndex: number });

export function selectViewerImageRecords(roomPhotos: RoomPhoto[]): ImageRecord[] {
  return roomPhotos.reduce<ImageRecord[]>((imageRecords, roomPhoto) => {
    if (roomPhoto.status === 'ready') {
      imageRecords[roomPhoto.viewerIndex] = roomPhoto.imageRecord;
    }
    return imageRecords;
  }, []);
}

function assignViewerIndexes(roomPhotos: LocalRoomPhoto[]): RoomPhoto[] {
  let viewerIndex = 0;
  return roomPhotos.map((roomPhoto) => {
    if (roomPhoto.status !== 'ready') return roomPhoto;
    return { ...roomPhoto, viewerIndex: viewerIndex++ };
  });
}

export type LocalRoomPhotoAction =
  | { type: 'photo-added'; localPhotoId: string; localUri: string }
  | { type: 'upload-started'; localPhotoId: string }
  | {
      type: 'upload-succeeded';
      localPhotoId: string;
      localUri: string;
      imageRecord: ImageRecord;
    }
  | { type: 'upload-failed'; localPhotoId: string }
  | { type: 'photo-deleted'; imageRecordId: string };

export function localRoomPhotosReducer(
  localRoomPhotos: LocalRoomPhoto[],
  action: LocalRoomPhotoAction,
): LocalRoomPhoto[] {
  switch (action.type) {
    case 'photo-added':
      return [
        ...localRoomPhotos,
        { key: action.localPhotoId, localUri: action.localUri, status: 'uploading' },
      ];
    case 'upload-started':
      return localRoomPhotos.map((roomPhoto) =>
        roomPhoto.key === action.localPhotoId && roomPhoto.status !== 'ready'
          ? { ...roomPhoto, status: 'uploading' }
          : roomPhoto,
      );
    case 'upload-succeeded':
      return localRoomPhotos.map((roomPhoto) =>
        roomPhoto.key === action.localPhotoId
          ? {
              key: action.localPhotoId,
              status: 'ready',
              localUri: action.localUri,
              imageRecord: action.imageRecord,
            }
          : roomPhoto,
      );
    case 'upload-failed':
      return localRoomPhotos.map((roomPhoto) =>
        roomPhoto.key === action.localPhotoId && roomPhoto.status !== 'ready'
          ? { ...roomPhoto, status: 'failed' }
          : roomPhoto,
      );
    case 'photo-deleted':
      return localRoomPhotos.filter(
        (roomPhoto) =>
          roomPhoto.status !== 'ready' || roomPhoto.imageRecord.id !== action.imageRecordId,
      );
  }
}

export function reconcileRoomPhotos(
  roomImageRecords: ImageRecord[],
  localRoomPhotos: LocalRoomPhoto[],
): RoomPhoto[] {
  const localReadyPhotoByImageId = new Map(
    localRoomPhotos.flatMap((roomPhoto) =>
      roomPhoto.status === 'ready' ? ([[roomPhoto.imageRecord.id, roomPhoto]] as const) : [],
    ),
  );
  const fetchedImageRecordIds = new Set(roomImageRecords.map((imageRecord) => imageRecord.id));
  const photosFromImageRecords: LocalRoomPhoto[] = roomImageRecords.map((imageRecord) => {
    const localRoomPhoto = localReadyPhotoByImageId.get(imageRecord.id);
    if (!localRoomPhoto) {
      return { key: imageRecord.id, status: 'ready', imageRecord };
    }
    return { ...localRoomPhoto, imageRecord };
  });
  const localOnlyRoomPhotos = localRoomPhotos.filter(
    (roomPhoto) =>
      roomPhoto.status !== 'ready' || !fetchedImageRecordIds.has(roomPhoto.imageRecord.id),
  );
  const reconciledRoomPhotos = [...photosFromImageRecords, ...localOnlyRoomPhotos];
  return assignViewerIndexes(reconciledRoomPhotos);
}
