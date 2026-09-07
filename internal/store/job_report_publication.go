package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type jobReportPublicationPool interface {
	DBTX
	Begin(context.Context) (pgx.Tx, error)
}

// JobReportPublicationStore serializes current-report replacement per job so
// the caller can safely delete the exact object that was superseded.
type JobReportPublicationStore struct {
	pool jobReportPublicationPool
}

// NewJobReportPublicationStore creates a serialized report-publication store.
func NewJobReportPublicationStore(pool jobReportPublicationPool) *JobReportPublicationStore {
	return &JobReportPublicationStore{pool: pool}
}

type PublishJobReportParams struct {
	JobID       pgtype.UUID
	TenantID    pgtype.UUID
	ObjectKey   string
	Filename    string
	GeneratedAt pgtype.Timestamptz
}

type PublishedJobReport struct {
	Report            *JobReport
	PreviousObjectKey string
}

// GetJobReport returns the tenant-scoped current report.
func (s *JobReportPublicationStore) GetJobReport(ctx context.Context, params *GetJobReportParams) (*JobReport, error) {
	return New(s.pool).GetJobReport(ctx, params)
}

// PublishJobReport atomically replaces a job's current report and returns the
// object key that the caller may remove after publication succeeds.
func (s *JobReportPublicationStore) PublishJobReport(ctx context.Context, params *PublishJobReportParams) (*PublishedJobReport, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin report publication: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	queries := New(tx)
	if _, err := queries.LockJobForReportPublication(ctx, &LockJobForReportPublicationParams{
		ID: params.JobID, TenantID: params.TenantID,
	}); err != nil {
		return nil, err
	}

	previousObjectKey := ""
	previous, err := queries.GetJobReport(ctx, &GetJobReportParams{JobID: params.JobID, TenantID: params.TenantID})
	if err == nil {
		previousObjectKey = previous.ObjectKey
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("read current report before publication: %w", err)
	}

	published, err := queries.UpsertJobReport(ctx, &UpsertJobReportParams{
		JobID:       params.JobID,
		TenantID:    params.TenantID,
		ObjectKey:   params.ObjectKey,
		Filename:    params.Filename,
		GeneratedAt: params.GeneratedAt,
	})
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit report publication: %w", err)
	}
	return &PublishedJobReport{Report: published, PreviousObjectKey: previousObjectKey}, nil
}
