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
	pendingImageAge        = 24 * time.Hour
	pendingImageBatchLimit = int32(100)
	pendingImageClaimLease = 30 * time.Minute
)

type imageReconcilerQueries interface {
	ListStalePendingImages(context.Context, *store.ListStalePendingImagesParams) ([]*store.Image, error)
	ClaimPendingImage(context.Context, *store.ClaimPendingImageParams) (*store.Image, error)
	CompleteClaimedPendingImage(context.Context, *store.CompleteClaimedPendingImageParams) (*store.Image, error)
	DeleteClaimedPendingImage(context.Context, *store.DeleteClaimedPendingImageParams) (int64, error)
	ReleasePendingImageClaim(context.Context, *store.ReleasePendingImageClaimParams) (int64, error)
}

type imageReconcilerObjectStore interface {
	Head(context.Context, string) (*objectstore.ObjectMetadata, error)
	Delete(context.Context, string) error
}

type ImageReconciler struct {
	q       imageReconcilerQueries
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

func NewImageReconciler(q *store.Queries, objects imageReconcilerObjectStore) *ImageReconciler {
	return &ImageReconciler{q: q, objects: objects, now: time.Now}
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
	cutoff := r.now().UTC().Add(-pendingImageAge)
	images, err := r.q.ListStalePendingImages(ctx, &store.ListStalePendingImagesParams{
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
		claimedAt := r.now().UTC()
		claimUUID := uuid.New()
		claimToken := pgtype.UUID{Bytes: claimUUID, Valid: true}
		claimed, claimErr := r.q.ClaimPendingImage(ctx, &store.ClaimPendingImageParams{
			ID:            img.ID,
			Token:         claimToken,
			ClaimedAt:     pgtype.Timestamptz{Time: claimedAt, Valid: true},
			ExpiredBefore: pgtype.Timestamptz{Time: claimedAt.Add(-pendingImageClaimLease), Valid: true},
		})
		if errors.Is(claimErr, pgx.ErrNoRows) {
			stats.Deferred++
			continue
		}
		if claimErr != nil {
			stats.Failed++
			slog.ErrorContext(ctx, "failed to claim pending image for reconciliation",
				"image_id", uuid.UUID(img.ID.Bytes).String(), "error", claimErr)
			continue
		}
		img = claimed

		imageID := uuid.UUID(img.ID.Bytes).String()
		attrs := []any{
			"image_id", imageID,
			"tenant_id", uuid.UUID(img.TenantID.Bytes).String(),
			"job_id", uuid.UUID(img.JobID.Bytes).String(),
			"key", img.ObjectKey,
			"claim_token", claimUUID.String(),
		}

		metadata, headErr := r.objects.Head(ctx, img.ObjectKey)
		if errors.Is(headErr, objectstore.ErrObjectNotFound) {
			r.removeClaimedRow(ctx, img.ID, claimToken, attrs, "missing", &stats)
			continue
		}
		if headErr != nil {
			r.deferClaim(ctx, img.ID, claimToken, attrs, headErr, &stats)
			continue
		}

		if imageMetadataMatches(img, metadata) {
			_, completeErr := r.q.CompleteClaimedPendingImage(ctx, &store.CompleteClaimedPendingImageParams{
				ID: img.ID, JobID: img.JobID, TenantID: img.TenantID, ReconcileToken: claimToken,
			})
			if completeErr == nil {
				stats.Recovered++
			} else if errors.Is(completeErr, pgx.ErrNoRows) {
				stats.Deferred++
			} else {
				stats.Failed++
				slog.ErrorContext(ctx, "failed to recover claimed pending image upload",
					append(attrs, "error", completeErr)...)
				r.releaseClaim(ctx, img.ID, claimToken, attrs)
			}
			continue
		}

		if deleteErr := r.objects.Delete(ctx, img.ObjectKey); deleteErr != nil {
			stats.Failed++
			slog.ErrorContext(ctx, "failed to delete invalid claimed pending image object",
				append(attrs,
					"expected_content_type", img.ContentType,
					"actual_content_type", metadata.ContentType,
					"expected_size", img.ExpectedSize.Int64,
					"actual_size", metadata.ContentLength,
					"error", deleteErr,
				)...)
			r.releaseClaim(ctx, img.ID, claimToken, attrs)
			continue
		}

		r.removeClaimedRow(ctx, img.ID, claimToken, attrs, "invalid", &stats)
	}

	r.logSummary(ctx, stats)
	return stats
}

func imageMetadataMatches(img *store.Image, metadata *objectstore.ObjectMetadata) bool {
	return img.ExpectedSize.Valid && metadata != nil &&
		metadata.ContentType == img.ContentType &&
		metadata.ContentLength == img.ExpectedSize.Int64
}

func (r *ImageReconciler) removeClaimedRow(
	ctx context.Context,
	imageID, claimToken pgtype.UUID,
	attrs []any,
	reason string,
	stats *ImageReconcileStats,
) {
	removed, err := r.q.DeleteClaimedPendingImage(ctx, &store.DeleteClaimedPendingImageParams{
		ID: imageID, ReconcileToken: claimToken,
	})
	if err != nil {
		stats.Failed++
		slog.ErrorContext(ctx, "failed to remove claimed pending image row",
			append(attrs, "reason", reason, "error", err)...)
		r.releaseClaim(ctx, imageID, claimToken, attrs)
	} else if removed == 1 {
		stats.Removed++
	} else {
		stats.Deferred++
	}
}

func (r *ImageReconciler) deferClaim(
	ctx context.Context,
	imageID, claimToken pgtype.UUID,
	attrs []any,
	reason error,
	stats *ImageReconcileStats,
) {
	if !r.releaseClaim(ctx, imageID, claimToken, attrs) {
		stats.Failed++
		return
	}
	stats.Deferred++
	slog.WarnContext(ctx, "deferred claimed pending image",
		append(attrs, "reason", reason)...)
}

func (r *ImageReconciler) releaseClaim(
	ctx context.Context,
	imageID, claimToken pgtype.UUID,
	attrs []any,
) bool {
	_, err := r.q.ReleasePendingImageClaim(ctx, &store.ReleasePendingImageClaimParams{
		ID: imageID, ReconcileToken: claimToken,
	})
	if err != nil {
		slog.ErrorContext(ctx, "failed to release pending image reconciliation claim",
			append(attrs, "error", err)...)
	}
	return err == nil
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
