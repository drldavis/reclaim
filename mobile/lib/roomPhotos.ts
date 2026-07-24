import type { ImageRecord } from './imageApi';

type UploadRoomPhoto = {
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

export type RoomPhoto = UploadRoomPhoto | ReadyRoomPhoto;

export function selectViewerImageRecords(roomPhotos: RoomPhoto[]): ImageRecord[] {
  return roomPhotos.flatMap((roomPhoto) =>
    roomPhoto.status === 'ready' ? [roomPhoto.imageRecord] : [],
  );
}

type SessionRoomPhotoAction =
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

export function sessionRoomPhotosReducer(
  sessionRoomPhotos: RoomPhoto[],
  action: SessionRoomPhotoAction,
): RoomPhoto[] {
  switch (action.type) {
    case 'photo-added':
      return [
        ...sessionRoomPhotos,
        { key: action.localPhotoId, localUri: action.localUri, status: 'uploading' },
      ];
    case 'upload-started':
      return sessionRoomPhotos.map((roomPhoto) =>
        roomPhoto.key === action.localPhotoId && roomPhoto.status !== 'ready'
          ? { ...roomPhoto, status: 'uploading' }
          : roomPhoto,
      );
    case 'upload-succeeded':
      return sessionRoomPhotos.map((roomPhoto) =>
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
      return sessionRoomPhotos.map((roomPhoto) =>
        roomPhoto.key === action.localPhotoId && roomPhoto.status !== 'ready'
          ? { ...roomPhoto, status: 'failed' }
          : roomPhoto,
      );
    case 'photo-deleted':
      return sessionRoomPhotos.filter(
        (roomPhoto) =>
          roomPhoto.status !== 'ready' || roomPhoto.imageRecord.id !== action.imageRecordId,
      );
  }
}

export function reconcileRoomPhotos(
  roomImageRecords: ImageRecord[],
  sessionRoomPhotos: RoomPhoto[],
  // IDs the user has optimistically deleted. We hide them here rather than
  // removing them from either source, so a failed delete can reappear by
  // simply dropping the ID from this set — no state to snapshot or restore.
  deletedImageRecordIds: Set<string>,
): RoomPhoto[] {
  const visibleImageRecords = roomImageRecords.filter(
    (imageRecord) => !deletedImageRecordIds.has(imageRecord.id),
  );
  const visibleSessionRoomPhotos = sessionRoomPhotos.filter(
    (roomPhoto) =>
      roomPhoto.status !== 'ready' || !deletedImageRecordIds.has(roomPhoto.imageRecord.id),
  );
  const sessionReadyPhotoByImageRecordId = new Map(
    visibleSessionRoomPhotos.flatMap((roomPhoto) =>
      roomPhoto.status === 'ready' ? ([[roomPhoto.imageRecord.id, roomPhoto]] as const) : [],
    ),
  );
  const fetchedImageRecordIds = new Set(visibleImageRecords.map((imageRecord) => imageRecord.id));
  const photosFromImageRecords: RoomPhoto[] = visibleImageRecords.map((imageRecord) => {
    const sessionRoomPhoto = sessionReadyPhotoByImageRecordId.get(imageRecord.id);
    if (!sessionRoomPhoto) {
      return { key: imageRecord.id, status: 'ready', imageRecord };
    }
    return { ...sessionRoomPhoto, imageRecord };
  });
  const sessionOnlyRoomPhotos = visibleSessionRoomPhotos.filter(
    (roomPhoto) =>
      roomPhoto.status !== 'ready' || !fetchedImageRecordIds.has(roomPhoto.imageRecord.id),
  );
  return [...photosFromImageRecords, ...sessionOnlyRoomPhotos];
}
