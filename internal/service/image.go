package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// imagePresignTTL is how long a returned image URL stays valid — long enough
// for a review session without leaving long-lived public URLs around.
const imagePresignTTL = time.Hour

// allowedImageContentTypes maps accepted upload content types to their object
// key extension. Anything else is rejected with ErrValidation.
var allowedImageContentTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
}

// ImageObjectStore stores uploaded images, mints presigned download URLs, and
// deletes objects (implemented by objectstore.Client).
type ImageObjectStore interface {
	Upload(ctx context.Context, key string, body []byte, contentType string) error
	PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)
	Delete(ctx context.Context, key string) error
}

type ImageService struct {
	q       *store.Queries
	objects ImageObjectStore
}

func NewImageService(q *store.Queries, objects ImageObjectStore) *ImageService {
	return &ImageService{q: q, objects: objects}
}

type ImageResult struct {
	ID          string    `json:"id"`
	RoomID      string    `json:"room_id"`
	URL         string    `json:"url"`
	ContentType string    `json:"content_type"`
	CreatedAt   time.Time `json:"created_at"`
}

// Upload stores the image bytes in the object store and records the row.
// roomID is the client-generated room id from the job's rooms JSONB, or the
// sentinel "job" for job-level images — it is intentionally not validated
// against the job's rooms.
func (s *ImageService) Upload(ctx context.Context, tenantID, userID, jobID, roomID, contentType string, data []byte) (*ImageResult, error) {
	ext, ok := allowedImageContentTypes[contentType]
	if !ok {
		return nil, fmt.Errorf("%w: content type must be image/jpeg or image/png", ErrValidation)
	}
	if roomID == "" {
		return nil, fmt.Errorf("%w: room_id is required", ErrValidation)
	}

	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	uid, err := parseUUID(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid userID", ErrNotFound)
	}
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}

	// Verify the job belongs to this tenant
	if _, err := s.q.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("verify job %s: %w", jobID, err)
	}

	imageID := uuid.New()
	key := imageObjectKey(tenantID, jobID, imageID.String(), ext)

	if err := s.objects.Upload(ctx, key, data, contentType); err != nil {
		return nil, fmt.Errorf("upload image for job %s: %w", jobID, err)
	}

	img, err := s.q.InsertImage(ctx, &store.InsertImageParams{
		TenantID:    tid,
		JobID:       jid,
		RoomID:      roomID,
		ObjectKey:   key,
		ContentType: contentType,
		CreatedBy:   uid,
	})
	if err != nil {
		// Best-effort cleanup of the just-uploaded object so it doesn't orphan.
		if delErr := s.objects.Delete(ctx, key); delErr != nil {
			slog.ErrorContext(ctx, "failed to clean up image object after insert failure",
				"key", key, "error", delErr)
		}
		return nil, fmt.Errorf("insert image for job %s: %w", jobID, err)
	}

	return s.toResult(ctx, img)
}

// List returns all images for the job with fresh presigned URLs.
func (s *ImageService) List(ctx context.Context, tenantID, jobID string) ([]*ImageResult, error) {
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}

	// Verify the job belongs to this tenant
	if _, err := s.q.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("verify job %s: %w", jobID, err)
	}

	rows, err := s.q.ListImagesByJob(ctx, &store.ListImagesByJobParams{JobID: jid, TenantID: tid})
	if err != nil {
		return nil, fmt.Errorf("list images for job %s: %w", jobID, err)
	}

	results := make([]*ImageResult, 0, len(rows))
	for _, img := range rows {
		res, err := s.toResult(ctx, img)
		if err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, nil
}

// Delete removes the image row, then best-effort deletes the stored object —
// an orphaned object is accepted rather than failing the request.
func (s *ImageService) Delete(ctx context.Context, tenantID, imageID string) error {
	tid, err := parseUUID(tenantID)
	if err != nil {
		return fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	iid, err := parseUUID(imageID)
	if err != nil {
		return fmt.Errorf("%w: invalid imageID", ErrNotFound)
	}

	img, err := s.q.GetImage(ctx, &store.GetImageParams{ID: iid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("image %s: %w", imageID, ErrNotFound)
		}
		return fmt.Errorf("get image %s: %w", imageID, err)
	}

	if err := s.q.DeleteImage(ctx, &store.DeleteImageParams{ID: iid, TenantID: tid}); err != nil {
		return fmt.Errorf("delete image %s: %w", imageID, err)
	}

	if err := s.objects.Delete(ctx, img.ObjectKey); err != nil {
		slog.ErrorContext(ctx, "failed to delete image object",
			"key", img.ObjectKey, "error", err)
	}
	return nil
}

func (s *ImageService) toResult(ctx context.Context, img *store.Image) (*ImageResult, error) {
	url, err := s.objects.PresignGet(ctx, img.ObjectKey, imagePresignTTL)
	if err != nil {
		return nil, fmt.Errorf("presign image %s: %w", uuid.UUID(img.ID.Bytes).String(), err)
	}
	return &ImageResult{
		ID:          uuid.UUID(img.ID.Bytes).String(),
		RoomID:      img.RoomID,
		URL:         url,
		ContentType: img.ContentType,
		CreatedAt:   img.CreatedAt.Time,
	}, nil
}

func imageObjectKey(tenantID, jobID, imageID, ext string) string {
	return fmt.Sprintf("images/%s/%s/%s%s", tenantID, jobID, imageID, ext)
}
