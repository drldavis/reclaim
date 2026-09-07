import type { ImageRecord } from './imageApi';
import { formatShortDate, resolveCalendarDay } from './dates';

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

export type RoomPhotoDateGroup = {
  calendarDay: string;
  label: string;
  photos: RoomPhoto[];
};

export function groupRoomPhotosByDate(
  roomPhotos: RoomPhoto[],
  now: Date,
  timeZone: string,
): RoomPhotoDateGroup[] {
  const todayCalendarDay = resolveCalendarDay(now, timeZone);
  const photosByCalendarDay = new Map<string, RoomPhoto[]>();

  for (const roomPhoto of roomPhotos) {
    const calendarDay =
      roomPhoto.status === 'ready'
        ? resolveCalendarDay(new Date(roomPhoto.imageRecord.createdAt), timeZone)
        : todayCalendarDay;
    const photos = photosByCalendarDay.get(calendarDay) ?? [];
    photos.push(roomPhoto);
    photosByCalendarDay.set(calendarDay, photos);
  }

  return [...photosByCalendarDay.entries()]
    // Plain comparison, not localeCompare: calendar days are fixed-width ISO
    // dates, so byte order is date order, and localeCompare would be an ICU
    // call per comparison for no gain.
    .sort(([leftDay], [rightDay]) => (leftDay < rightDay ? 1 : -1))
    .map(([calendarDay, photos]) => {
      const readyPhotos = photos
        .filter((photo): photo is ReadyRoomPhoto => photo.status === 'ready')
        .sort(
          (left, right) =>
            new Date(left.imageRecord.createdAt).getTime() -
            new Date(right.imageRecord.createdAt).getTime(),
        );
      const pendingPhotos = photos.filter((photo) => photo.status !== 'ready');

      return {
        calendarDay,
        label: formatShortDate(calendarDay),
        photos: [...readyPhotos, ...pendingPhotos],
      };
    });
}

export function flattenPhotoGroups(groups: RoomPhotoDateGroup[]): RoomPhoto[] {
  return groups.flatMap((group) => group.photos);
}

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
  | { type: 'upload-discarded'; localPhotoId: string }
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
    case 'upload-discarded':
      return sessionRoomPhotos.filter((roomPhoto) => roomPhoto.key !== action.localPhotoId);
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
