import { fetch as expoFetch } from 'expo/fetch';
import { File } from 'expo-file-system';
import { ApiError } from './api';

export type ImageRecord = {
  id: string;
  roomId: string;
  url: string;
  contentType: string;
  createdAt: string;
};

export type UploadAsset = {
  uri: string;
  mimeType?: string;
};

export type ImageUploadAttempt = {
  asset: UploadAsset;
  // Retained so a retry confirms an uncertain PUT before creating a new row.
  presignedImageId?: string;
};

type ApiClient = {
  get<T>(path: string): Promise<T>;
  post<T>(path: string, body: unknown): Promise<T>;
  del(path: string): Promise<void>;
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

function toImageRecord(image: ApiImage): ImageRecord {
  return {
    id: image.id,
    roomId: image.room_id,
    url: image.url,
    contentType: image.content_type,
    createdAt: image.created_at,
  };
}

function isReplaceableUploadError(error: unknown): error is ApiError {
  return error instanceof ApiError && (error.status === 404 || error.status === 409);
}

export async function fetchJobImageRecords(
  api: ApiClient,
  jobId: string,
): Promise<ImageRecord[]> {
  const records = await api.get<ApiImage[]>(`/jobs/${jobId}/images`);
  return records.map(toImageRecord);
}

export async function deleteStoredImage(api: ApiClient, imageId: string): Promise<void> {
  await api.del(`/images/${imageId}`);
}

export async function discardPendingImage(
  api: ApiClient,
  jobId: string,
  imageId: string,
): Promise<void> {
  await api.del(`/jobs/${jobId}/images/${imageId}/pending`);
}

export async function submitImageUpload(
  api: ApiClient,
  jobId: string,
  roomId: string,
  attempt: ImageUploadAttempt,
  onPendingCreated?: () => void,
): Promise<ImageRecord> {
  const confirmImage = async (imageId: string) => {
    const image = await api.post<ApiImage>(`/jobs/${jobId}/images/${imageId}/confirm`, {});
    return toImageRecord(image);
  };

  // A retry first checks whether an earlier PUT reached storage. Only a
  // definitive 404/409 allows this attempt to create a replacement row.
  if (attempt.presignedImageId) {
    const previousImageId = attempt.presignedImageId;
    try {
      return await confirmImage(previousImageId);
    } catch (error) {
      if (!isReplaceableUploadError(error)) throw error;
      if (error.status === 409) {
        try {
          await discardPendingImage(api, jobId, previousImageId);
        } catch (deleteError) {
          if (deleteError instanceof ApiError && deleteError.status === 409) {
            return await confirmImage(previousImageId);
          }
          if (!(deleteError instanceof ApiError) || deleteError.status !== 404) {
            throw deleteError;
          }
        }
      }
      attempt.presignedImageId = undefined;
    }
  }

  const file = new File(attempt.asset.uri);
  const contentType = attempt.asset.mimeType || file.type || 'image/jpeg';
  const presigned = await api.post<PresignedUpload>(`/jobs/${jobId}/images/presign`, {
    room_id: roomId,
    content_type: contentType,
    content_length: file.size,
  });

  // Keep the ID before the unauthenticated PUT so a retry can resolve an
  // uncertain network outcome through the idempotent confirm endpoint.
  attempt.presignedImageId = presigned.image_id;
  onPendingCreated?.();

  let uploadResponse: Response | undefined;
  try {
    // Expo fetch streams expo-file-system File bodies. Do not use the
    // authenticated API client: R2 must receive only the signed headers.
    uploadResponse = await expoFetch(presigned.upload_url, {
      method: 'PUT',
      headers: presigned.upload_headers,
      body: file,
    });
  } catch {
    // A network exception does not prove whether R2 committed the body.
  }
  if (uploadResponse && !uploadResponse.ok) {
    throw new Error(`Image upload failed with status ${uploadResponse.status}`);
  }

  return confirmImage(presigned.image_id);
}
