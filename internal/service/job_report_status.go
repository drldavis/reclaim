package service

import (
	"context"
	"fmt"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5/pgtype"
)

// JobReportStatus is the photo state that affects Job Report controls.
type JobReportStatus struct {
	PhotoCount   int64 `json:"photo_count"`
	PendingCount int64 `json:"pending_count"`
}

// JobReportStatus returns completed and recent pending photo counts for a
// tenant-scoped job. Recent pending uploads block report generation.
func (s *ImageService) JobReportStatus(
	ctx context.Context,
	tenantID string,
	jobID string,
) (*JobReportStatus, error) {
	jobScope, err := s.loadImageJob(ctx, tenantID, jobID)
	if err != nil {
		return nil, err
	}

	photoCount, err := s.store.CountCompleteImagesByJob(ctx, &store.CountCompleteImagesByJobParams{
		JobID: jobScope.jobID, TenantID: jobScope.tenantID,
	})
	if err != nil {
		return nil, fmt.Errorf("count complete images for job %s: %w", jobID, err)
	}
	pendingCount, err := s.store.CountRecentPendingImagesByJob(ctx, &store.CountRecentPendingImagesByJobParams{
		JobID:    jobScope.jobID,
		TenantID: jobScope.tenantID,
		CreatedAt: pgtype.Timestamptz{
			Time:  time.Now().UTC().Add(-imageUploadPresignTTL),
			Valid: true,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("count pending images for job %s: %w", jobID, err)
	}

	return &JobReportStatus{PhotoCount: photoCount, PendingCount: pendingCount}, nil
}
