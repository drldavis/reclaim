package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/drldavis/reclaim/internal/objectstore"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	maxPendingImageAge     = 24 * time.Hour
	pendingImageBatchLimit = int32(100)
)

type imageReconcilerStore interface {
	ListStalePendingImages(context.Context, *store.ListStalePendingImagesParams) ([]*store.Image, error)
	CompleteImage(context.Context, *store.CompleteImageParams) (*store.Image, error)
	DeletePendingImage(context.Context, *store.DeletePendingImageParams) (int64, error)
}

type imageReconcilerObjectStore interface {
	Head(context.Context, string) (*objectstore.ObjectMetadata, error)
	Copy(context.Context, string, string) error
	Delete(context.Context, string) error
}

type ImageReconciler struct {
	store   imageReconcilerStore
	objects imageReconcilerObjectStore
	now     func() time.Time
}

type ImageReconcileStats struct {
	Examined  int
	Recovered int
	Removed   int
	Deferred  int
	Failed    int
}

func NewImageReconciler(imageStore *store.Queries, objects imageReconcilerObjectStore) *ImageReconciler {
	return &ImageReconciler{store: imageStore, objects: objects, now: time.Now}
}

// RunLoop reconciles immediately, then once per interval until ctx is canceled.
func (r *ImageReconciler) RunLoop(ctx context.Context, interval time.Duration) {
	r.Run(ctx)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.Run(ctx)
		}
	}
}

// Run processes one bounded batch of abandoned pending uploads. Every write is
// conditional on PENDING so concurrent confirmation and reconcilers are safe.
func (r *ImageReconciler) Run(ctx context.Context) ImageReconcileStats {
	stats := ImageReconcileStats{}
	cutoff := r.now().UTC().Add(-maxPendingImageAge)
	images, err := r.store.ListStalePendingImages(ctx, &store.ListStalePendingImagesParams{
		CreatedAt: pgtype.Timestamptz{Time: cutoff, Valid: true},
		Limit:     pendingImageBatchLimit,
	})
	if err != nil {
		stats.Failed++
		slog.ErrorContext(ctx, "failed to load pending image uploads for reconciliation",
			"cutoff", cutoff, "limit", pendingImageBatchLimit, "error", err)
		r.logSummary(ctx, stats)
		return stats
	}

	for _, img := range images {
		if ctx.Err() != nil {
			stats.Deferred += len(images) - stats.Examined
			break
		}
		stats.Examined++
		imageID := uuid.UUID(img.ID.Bytes).String()
		attrs := []any{
			"image_id", imageID,
			"tenant_id", uuid.UUID(img.TenantID.Bytes).String(),
			"job_id", uuid.UUID(img.JobID.Bytes).String(),
			"key", img.ObjectKey,
		}

		metadata, headErr := r.objects.Head(ctx, img.ObjectKey)
		if errors.Is(headErr, objectstore.ErrObjectNotFound) {
			r.removePendingRow(ctx, img.ID, img.TenantID, attrs, "missing", &stats)
			continue
		}
		if headErr != nil {
			stats.Deferred++
			slog.WarnContext(ctx, "deferred pending image reconciliation",
				append(attrs, "reason", headErr)...)
			continue
		}

		if imageMetadataMatches(img, metadata) {
			stagingObjectKey := img.ObjectKey
			completedObjectKey, finalizeErr := finalizePendingImage(ctx, r.objects, img)
			if finalizeErr != nil {
				stats.Failed++
				slog.ErrorContext(ctx, "failed to finalize pending image upload",
					append(attrs, "error", finalizeErr)...)
				continue
			}
			_, completeErr := r.store.CompleteImage(ctx, &store.CompleteImageParams{
				ID: img.ID, TenantID: img.TenantID, ObjectKey: completedObjectKey,
			})
			if completeErr == nil {
				stats.Recovered++
				if deleteErr := r.objects.Delete(ctx, stagingObjectKey); deleteErr != nil {
					slog.ErrorContext(ctx, "failed to delete recovered image staging object",
						append(attrs, "error", deleteErr)...)
				}
			} else if errors.Is(completeErr, pgx.ErrNoRows) {
				stats.Deferred++
			} else {
				stats.Failed++
				slog.ErrorContext(ctx, "failed to recover pending image upload",
					append(attrs, "error", completeErr)...)
			}
			continue
		}

		// The upload URL expired long before this row became eligible for
		// reconciliation. An object that still violates its signed metadata can
		// never be confirmed, so remove it before deleting the pending row.
		if deleteErr := r.objects.Delete(ctx, img.ObjectKey); deleteErr != nil {
			stats.Failed++
			slog.ErrorContext(ctx, "failed to delete invalid pending image object",
				append(attrs,
					"expected_content_type", img.ContentType,
					"actual_content_type", metadata.ContentType,
					"expected_size", img.ExpectedSize.Int64,
					"actual_size", metadata.ContentLength,
					"error", deleteErr,
				)...)
			continue
		}

		r.removePendingRow(ctx, img.ID, img.TenantID, attrs, "invalid", &stats)
	}

	r.logSummary(ctx, stats)
	return stats
}

func imageMetadataMatches(img *store.Image, metadata *objectstore.ObjectMetadata) bool {
	return img.ExpectedSize.Valid && metadata != nil &&
		metadata.ContentType == img.ContentType &&
		metadata.ContentLength == img.ExpectedSize.Int64
}

func (r *ImageReconciler) removePendingRow(
	ctx context.Context,
	imageID, tenantID pgtype.UUID,
	attrs []any,
	reason string,
	stats *ImageReconcileStats,
) {
	removed, err := r.store.DeletePendingImage(ctx, &store.DeletePendingImageParams{
		ID: imageID, TenantID: tenantID,
	})
	if err != nil {
		stats.Failed++
		slog.ErrorContext(ctx, "failed to remove pending image row",
			append(attrs, "reason", reason, "error", err)...)
	} else if removed == 1 {
		stats.Removed++
	} else {
		stats.Deferred++
	}
}

func (r *ImageReconciler) logSummary(ctx context.Context, stats ImageReconcileStats) {
	slog.InfoContext(ctx, "image upload reconciliation completed",
		"examined", stats.Examined,
		"recovered", stats.Recovered,
		"removed", stats.Removed,
		"deferred", stats.Deferred,
		"failed", stats.Failed,
	)
}
