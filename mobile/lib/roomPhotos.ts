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
  serverImageRecords: ImageRecord[],
  sessionPhotos: RoomPhoto[],
  // IDs the user has optimistically deleted. We hide them here rather than
  // removing them from either source, so a failed delete can reappear by
  // simply dropping the ID from this set — no state to snapshot or restore.
  deletedImageRecordIds: Set<string>,
): RoomPhoto[] {
  const remainingServerRecords = serverImageRecords.filter(
    (imageRecord) => !deletedImageRecordIds.has(imageRecord.id),
  );
  const remainingSessionPhotos = sessionPhotos.filter(
    (sessionPhoto) =>
      sessionPhoto.status !== 'ready' || !deletedImageRecordIds.has(sessionPhoto.imageRecord.id),
  );
  const sessionPhotoByServerId = new Map(
    remainingSessionPhotos.flatMap((sessionPhoto) =>
      sessionPhoto.status === 'ready'
        ? ([[sessionPhoto.imageRecord.id, sessionPhoto]] as const)
        : [],
    ),
  );
  const serverRecordIds = new Set(remainingServerRecords.map((imageRecord) => imageRecord.id));
  const serverBackedPhotos: RoomPhoto[] = remainingServerRecords.map((imageRecord) => {
    const sessionPhoto = sessionPhotoByServerId.get(imageRecord.id);
    if (!sessionPhoto) {
      return { key: imageRecord.id, status: 'ready', imageRecord };
    }
    return { ...sessionPhoto, imageRecord };
  });
  const sessionOnlyPhotos = remainingSessionPhotos.filter(
    (sessionPhoto) =>
      sessionPhoto.status !== 'ready' || !serverRecordIds.has(sessionPhoto.imageRecord.id),
  );
  return [...serverBackedPhotos, ...sessionOnlyPhotos];
}
