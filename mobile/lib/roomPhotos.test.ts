import type { ImageRecord } from './imageApi';
import {
  flattenPhotoGroups,
  groupRoomPhotosByDate,
  selectViewerImageRecords,
  sessionRoomPhotosReducer,
  type RoomPhoto,
} from './roomPhotos';

const NOW = new Date('2026-08-06T18:00:00-06:00');
const TIME_ZONE = 'America/Denver';

function imageRecord(id: string, createdAt: string): ImageRecord {
  return {
    id,
    roomId: 'room',
    url: `https://example.com/${id}.jpg`,
    contentType: 'image/jpeg',
    createdAt,
  };
}

function readyPhoto(id: string, createdAt: string): RoomPhoto {
  return {
    key: id,
    status: 'ready',
    imageRecord: imageRecord(id, createdAt),
  };
}

function uploadingPhoto(id: string): RoomPhoto {
  return { key: id, status: 'uploading', localUri: `file://${id}.jpg` };
}

function failedPhoto(id: string): RoomPhoto {
  return { key: id, status: 'failed', localUri: `file://${id}.jpg` };
}

describe('groupRoomPhotosByDate', () => {
  it('orders three day groups newest first', () => {
    const groups = groupRoomPhotosByDate(
      [
        readyPhoto('oldest', '2026-08-04T16:00:00Z'),
        readyPhoto('newest', '2026-08-06T16:00:00Z'),
        readyPhoto('middle', '2026-08-05T16:00:00Z'),
      ],
      NOW,
      TIME_ZONE,
    );

    expect(groups.map((group) => group.calendarDay)).toEqual([
      '2026-08-06',
      '2026-08-05',
      '2026-08-04',
    ]);
  });

  it('orders ready photos within a group by ascending timestamps', () => {
    const groups = groupRoomPhotosByDate(
      [
        readyPhoto('third', '2026-08-06T18:00:00Z'),
        readyPhoto('first', '2026-08-06T16:00:00Z'),
        readyPhoto('second', '2026-08-06T17:00:00Z'),
      ],
      NOW,
      TIME_ZONE,
    );

    expect(groups[0].photos.map((photo) => photo.key)).toEqual(['first', 'second', 'third']);
  });

  it('flattens newest day first and ascending within each day', () => {
    const groups = groupRoomPhotosByDate(
      [
        readyPhoto('old-second', '2026-08-05T18:00:00Z'),
        readyPhoto('new-second', '2026-08-06T18:00:00Z'),
        readyPhoto('old-first', '2026-08-05T16:00:00Z'),
        readyPhoto('new-first', '2026-08-06T16:00:00Z'),
      ],
      NOW,
      TIME_ZONE,
    );

    expect(flattenPhotoGroups(groups).map((photo) => photo.key)).toEqual([
      'new-first',
      'new-second',
      'old-first',
      'old-second',
    ]);
  });

  it('keeps a labelled group when every photo is on one day', () => {
    const groups = groupRoomPhotosByDate(
      [readyPhoto('only', '2026-08-06T16:00:00Z')],
      NOW,
      TIME_ZONE,
    );

    expect(groups).toHaveLength(1);
    expect(groups[0]).toMatchObject({ calendarDay: '2026-08-06', label: 'Aug 6, 2026' });
  });

  it('places an uploading photo in today after ready photos', () => {
    const groups = groupRoomPhotosByDate(
      [uploadingPhoto('uploading'), readyPhoto('ready', '2026-08-06T16:00:00Z')],
      NOW,
      TIME_ZONE,
    );

    expect(groups[0].calendarDay).toBe('2026-08-06');
    expect(groups[0].photos.map((photo) => photo.key)).toEqual(['ready', 'uploading']);
  });

  it('places a failed photo in today after ready photos', () => {
    const groups = groupRoomPhotosByDate(
      [failedPhoto('failed'), readyPhoto('ready', '2026-08-06T16:00:00Z')],
      NOW,
      TIME_ZONE,
    );

    expect(groups[0].calendarDay).toBe('2026-08-06');
    expect(groups[0].photos.map((photo) => photo.key)).toEqual(['ready', 'failed']);
  });

  it('puts a ready photo created today in the same group as an in-flight photo', () => {
    const groups = groupRoomPhotosByDate(
      [readyPhoto('ready', '2026-08-06T16:00:00Z'), uploadingPhoto('uploading')],
      NOW,
      TIME_ZONE,
    );

    expect(groups).toHaveLength(1);
    expect(groups[0].photos.map((photo) => photo.key)).toEqual(['ready', 'uploading']);
  });

  it('composes the viewer index from ready tiles in grouped render order', () => {
    const groups = groupRoomPhotosByDate(
      [
        readyPhoto('middle-last', '2026-08-05T18:00:00Z'),
        uploadingPhoto('top-uploading'),
        readyPhoto('bottom', '2026-08-04T16:00:00Z'),
        readyPhoto('top-ready', '2026-08-06T16:00:00Z'),
        readyPhoto('middle-first', '2026-08-05T16:00:00Z'),
      ],
      NOW,
      TIME_ZONE,
    );
    const flattened = flattenPhotoGroups(groups);

    // Render order is: Aug 6 [top-ready, top-uploading], Aug 5 [middle-first,
    // middle-last], Aug 4 [bottom]. The viewer skips the in-flight tile, so
    // middle-last is the 3rd ready tile — index 2, not the 3 its position in
    // the grid would suggest. Asserting the literal is the point: deriving it
    // from `flattened` here would just restate whatever the code already did.
    expect(
      selectViewerImageRecords(flattened).findIndex((record) => record.id === 'middle-last'),
    ).toBe(2);
  });

  it('returns no groups for empty input', () => {
    expect(groupRoomPhotosByDate([], NOW, TIME_ZONE)).toEqual([]);
  });

  it('preserves the original image record object references', () => {
    const firstRecord = imageRecord('first', '2026-08-06T16:00:00Z');
    const secondRecord = imageRecord('second', '2026-08-05T16:00:00Z');
    const photos: RoomPhoto[] = [
      { key: firstRecord.id, status: 'ready', imageRecord: firstRecord },
      { key: secondRecord.id, status: 'ready', imageRecord: secondRecord },
    ];

    const groupedRecords = selectViewerImageRecords(
      flattenPhotoGroups(groupRoomPhotosByDate(photos, NOW, TIME_ZONE)),
    );

    expect(groupedRecords).toContain(firstRecord);
    expect(groupedRecords).toContain(secondRecord);
  });
});

describe('sessionRoomPhotosReducer', () => {
  it('removes a failed upload when the user discards it', () => {
    expect(
      sessionRoomPhotosReducer(
        [failedPhoto('discarded'), readyPhoto('kept', '2026-08-06T16:00:00Z')],
        { type: 'upload-discarded', localPhotoId: 'discarded' },
      ).map((photo) => photo.key),
    ).toEqual(['kept']);
  });
});
