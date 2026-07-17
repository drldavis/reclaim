package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/drldavis/reclaim/internal/objectstore"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	imageDownloadPresignTTL = time.Hour
	imageUploadPresignTTL   = 15 * time.Minute
	maxImageUploadSize      = 15 * 1024 * 1024
)

// allowedImageContentTypes maps accepted upload content types to their object
// key extension. Anything else is rejected with ErrValidation.
var allowedImageContentTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
}

// ImageObjectStore mints direct-upload and download URLs, verifies uploaded
// objects, and deletes objects (implemented by objectstore.Client).
type ImageObjectStore interface {
	PresignPut(ctx context.Context, key, contentType string, contentLength int64, ttl time.Duration) (string, map[string]string, error)
	PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)
	Head(ctx context.Context, key string) (*objectstore.ObjectMetadata, error)
	Delete(ctx context.Context, key string) error
}

type imageQueries interface {
	GetJob(context.Context, *store.GetJobParams) (*store.Job, error)
	InsertPendingImage(context.Context, *store.InsertPendingImageParams) (*store.Image, error)
	DeletePendingImage(context.Context, pgtype.UUID) (int64, error)
	GetImageForJob(context.Context, *store.GetImageForJobParams) (*store.Image, error)
	CompletePendingImage(context.Context, *store.CompletePendingImageParams) (*store.Image, error)
	ListImagesByJob(context.Context, *store.ListImagesByJobParams) ([]*store.Image, error)
	GetImage(context.Context, *store.GetImageParams) (*store.Image, error)
	DeleteImage(context.Context, *store.DeleteImageParams) error
}

type ImageService struct {
	q       imageQueries
	objects ImageObjectStore
}

func NewImageService(q imageQueries, objects ImageObjectStore) *ImageService {
	return &ImageService{q: q, objects: objects}
}

type ImageResult struct {
	ID          string    `json:"id"`
	RoomID      string    `json:"room_id"`
	URL         string    `json:"url"`
	ContentType string    `json:"content_type"`
	CreatedAt   time.Time `json:"created_at"`
}

type ImagePresignResult struct {
	ImageID       string            `json:"image_id"`
	UploadURL     string            `json:"upload_url"`
	UploadHeaders map[string]string `json:"upload_headers"`
}

// Presign creates the tenant-, job-, and user-bound pending row before minting
// a direct PUT URL for its permanent object key.
// roomID is the client-generated room id from the job's rooms JSONB, or the
// sentinel "job" for job-level images — it is intentionally not validated
// against the job's rooms.
func (s *ImageService) Presign(ctx context.Context, tenantID, userID, jobID, roomID, contentType string, contentLength int64) (*ImagePresignResult, error) {
	ext, ok := allowedImageContentTypes[contentType]
	if !ok {
		return nil, fmt.Errorf("%w: content type must be image/jpeg or image/png", ErrValidation)
	}
	if strings.TrimSpace(roomID) == "" {
		return nil, fmt.Errorf("%w: room_id is required", ErrValidation)
	}
	if contentLength < 1 || contentLength > maxImageUploadSize {
		return nil, fmt.Errorf("%w: content_length must be between 1 and %d bytes", ErrValidation, maxImageUploadSize)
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
	key := imageObjectKey(
		uuid.UUID(tid.Bytes).String(),
		uuid.UUID(jid.Bytes).String(),
		imageID.String(),
		ext,
	)

	_, err = s.q.InsertPendingImage(ctx, &store.InsertPendingImageParams{
		ID:           pgtype.UUID{Bytes: imageID, Valid: true},
		TenantID:     tid,
		JobID:        jid,
		RoomID:       roomID,
		ObjectKey:    key,
		ContentType:  contentType,
		CreatedBy:    uid,
		ExpectedSize: pgtype.Int8{Int64: contentLength, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("insert pending image for job %s: %w", jobID, err)
	}

	uploadURL, uploadHeaders, err := s.objects.PresignPut(ctx, key, contentType, contentLength, imageUploadPresignTTL)
	if err != nil {
		if _, deleteErr := s.q.DeletePendingImage(ctx, pgtype.UUID{Bytes: imageID, Valid: true}); deleteErr != nil {
			slog.ErrorContext(ctx, "failed to remove pending image after presign failure",
				"image_id", imageID.String(), "job_id", jobID, "key", key, "error", deleteErr)
		}
		return nil, fmt.Errorf("presign image upload for job %s: %w", jobID, err)
	}

	return &ImagePresignResult{
		ImageID:       imageID.String(),
		UploadURL:     uploadURL,
		UploadHeaders: uploadHeaders,
	}, nil
}

// Confirm verifies a direct upload against the pending row and conditionally
// makes it visible. An already-complete image is returned idempotently.
func (s *ImageService) Confirm(ctx context.Context, tenantID, jobID, imageID string) (*ImageResult, error) {
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	iid, err := parseUUID(imageID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid imageID", ErrNotFound)
	}

	params := &store.GetImageForJobParams{ID: iid, JobID: jid, TenantID: tid}
	img, err := s.q.GetImageForJob(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("image %s for job %s: %w", imageID, jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("get image %s for job %s: %w", imageID, jobID, err)
	}
	if img.UploadStatus == "COMPLETE" {
		return s.toResult(ctx, img)
	}
	if img.UploadStatus != "PENDING" || !img.ExpectedSize.Valid {
		return nil, fmt.Errorf("image %s has invalid upload state: %w", imageID, ErrConflict)
	}

	metadata, err := s.objects.Head(ctx, img.ObjectKey)
	if err != nil {
		if errors.Is(err, objectstore.ErrObjectNotFound) {
			return nil, fmt.Errorf("image upload is not available: %w", ErrConflict)
		}
		return nil, fmt.Errorf("verify image upload %s: %w", imageID, err)
	}
	if metadata.ContentType != img.ContentType || metadata.ContentLength != img.ExpectedSize.Int64 {
		return nil, fmt.Errorf("image upload metadata does not match: %w", ErrConflict)
	}

	img, err = s.q.CompletePendingImage(ctx, &store.CompletePendingImageParams{
		ID: iid, JobID: jid, TenantID: tid,
	})
	if err == nil {
		return s.toResult(ctx, img)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("complete image %s: %w", imageID, err)
	}

	// Confirmation may race another confirmer or the reconciler. Re-read the
	// exact binding and return success when that actor completed it first.
	img, getErr := s.q.GetImageForJob(ctx, params)
	if getErr == nil && img.UploadStatus == "COMPLETE" {
		return s.toResult(ctx, img)
	}
	if errors.Is(getErr, pgx.ErrNoRows) {
		return nil, fmt.Errorf("image %s for job %s: %w", imageID, jobID, ErrNotFound)
	}
	if getErr != nil {
		return nil, fmt.Errorf("re-read image %s: %w", imageID, getErr)
	}
	if img.UploadStatus == "PENDING" {
		return nil, fmt.Errorf("image %s confirmation is temporarily fenced; retry with the same image_id: %w", imageID, ErrUnavailable)
	}
	return nil, fmt.Errorf("image %s has unexpected upload state after confirmation: %w", imageID, ErrUnavailable)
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
	url, err := s.objects.PresignGet(ctx, img.ObjectKey, imageDownloadPresignTTL)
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
