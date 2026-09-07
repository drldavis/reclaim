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
	"github.com/jackc/pgx/v5/pgtype"
)

const jobReportPresignTTL = 15 * time.Minute

// JobReportObjectStore stores rendered reports and mints fresh download URLs.
type JobReportObjectStore interface {
	Upload(ctx context.Context, key string, body []byte, contentType string) error
	PresignDownload(ctx context.Context, key, filename string, ttl time.Duration) (string, error)
	Delete(ctx context.Context, key string) error
}

// jobReportComposer builds a Job Report composition from current job state
// (implemented by *JobReportService and JobReportSnapshotComposer).
type jobReportComposer interface {
	Compose(ctx context.Context, jobID, tenantID, timeZone string) (*JobReportComposition, error)
}

// jobReportRenderer renders a composition into PDF bytes under the
// server-authoritative filename (implemented by *JobReportPDFService).
type jobReportRenderer interface {
	Render(ctx context.Context, composition *JobReportComposition) (*JobReportPDFRenderResult, error)
}

// jobReportRecordStore reads the job behind a report and reads and writes the
// current-report record (implemented by *store.JobReportPublicationStore).
type jobReportRecordStore interface {
	GetJobReport(context.Context, *store.GetJobReportParams) (*store.JobReport, error)
	PublishJobReport(context.Context, *store.PublishJobReportParams) (*store.PublishedJobReport, error)
}

// JobReportPublicationService generates and publishes the current Job Report
// snapshot, and retrieves the current published report. It owns the pipeline
// order that makes publication atomic: composition, photo embedding, PDF
// rendering, upload, and presigning all happen before the current-report
// record is updated, so any of them failing leaves the prior report and its
// timestamp untouched.
type JobReportPublicationService struct {
	composer jobReportComposer
	renderer jobReportRenderer
	objects  JobReportObjectStore
	records  jobReportRecordStore
}

// NewJobReportPublicationService creates a JobReportPublicationService.
func NewJobReportPublicationService(
	composer jobReportComposer,
	renderer jobReportRenderer,
	objects JobReportObjectStore,
	records jobReportRecordStore,
) *JobReportPublicationService {
	return &JobReportPublicationService{
		composer: composer,
		renderer: renderer,
		objects:  objects,
		records:  records,
	}
}

// JobReportResult is the current Job Report's download URL, authoritative
// filename, and generation timestamp.
type JobReportResult struct {
	URL         string    `json:"url"`
	Filename    string    `json:"filename"`
	GeneratedAt time.Time `json:"generated_at"`
}

// Generate composes a report from a request-start snapshot, renders and
// uploads it, mints a signed URL, and publishes it as the current report. The
// record update is the last primary mutation; superseded-object cleanup is
// best-effort afterward. A composition, image-retrieval, rendering, upload, or
// presigning failure returns a contextual error and preserves the prior
// current report and its timestamp. When two generations of the same job
// complete concurrently, the one that publishes last becomes current.
func (s *JobReportPublicationService) Generate(
	ctx context.Context,
	jobID, tenantID, timeZone string,
) (*JobReportResult, error) {
	// Validate the request before opening a snapshot or doing any work.
	if _, err := jobReportLoadLocation(timeZone); err != nil {
		return nil, err
	}
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}

	composition, err := s.composer.Compose(ctx, jobID, tenantID, timeZone)
	if err != nil {
		return nil, err
	}

	rendered, err := s.renderer.Render(ctx, composition)
	if err != nil {
		return nil, fmt.Errorf("render job report for job %s: %w", jobID, err)
	}

	// Each generation writes to a fresh key so a failed or superseded attempt
	// can never overwrite the bytes behind the current report.
	objectKey := jobReportObjectKey(tid, jid)
	if err := s.objects.Upload(ctx, objectKey, rendered.PDF, "application/pdf"); err != nil {
		s.cleanupUnpublishedObject(ctx, jobID, objectKey)
		return nil, fmt.Errorf("upload job report for job %s: %w", jobID, err)
	}

	url, err := s.objects.PresignDownload(
		ctx, objectKey, rendered.Filename, jobReportPresignTTL,
	)
	if err != nil {
		s.cleanupUnpublishedObject(ctx, jobID, objectKey)
		return nil, fmt.Errorf("presign job report for job %s: %w", jobID, err)
	}

	publication, err := s.records.PublishJobReport(ctx, &store.PublishJobReportParams{
		JobID:       jid,
		TenantID:    tid,
		ObjectKey:   objectKey,
		Filename:    rendered.Filename,
		GeneratedAt: pgtype.Timestamptz{Time: composition.GeneratedAt, Valid: true},
	})
	if err != nil {
		s.cleanupUnpublishedObject(ctx, jobID, objectKey)
		if errors.Is(err, pgx.ErrNoRows) {
			// The upsert only matches the tenant's own job row; no match means
			// the job vanished mid-generation.
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("publish job report for job %s: %w", jobID, err)
	}
	if publication.PreviousObjectKey != "" && publication.PreviousObjectKey != objectKey {
		if err := s.objects.Delete(ctx, publication.PreviousObjectKey); err != nil {
			slog.ErrorContext(ctx, "failed to delete superseded job report object",
				"job_id", jobID, "key", publication.PreviousObjectKey, "error", err)
		}
	}

	return &JobReportResult{
		URL:         url,
		Filename:    rendered.Filename,
		GeneratedAt: publication.Report.GeneratedAt.Time,
	}, nil
}

func (s *JobReportPublicationService) cleanupUnpublishedObject(ctx context.Context, jobID, objectKey string) {
	if err := s.objects.Delete(ctx, objectKey); err != nil {
		slog.ErrorContext(ctx, "failed to delete unpublished job report object",
			"job_id", jobID, "key", objectKey, "error", err)
	}
}

// GetCurrent returns a fresh signed URL for the current published report
// without regenerating. Retrieval performs no writes, so a failed view cannot
// alter current-report metadata.
func (s *JobReportPublicationService) GetCurrent(
	ctx context.Context,
	jobID, tenantID string,
) (*JobReportResult, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}

	report, err := s.records.GetJobReport(ctx, &store.GetJobReportParams{JobID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no job report generated for job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("get job report for job %s: %w", jobID, err)
	}

	url, err := s.objects.PresignDownload(
		ctx, report.ObjectKey, report.Filename, jobReportPresignTTL,
	)
	if err != nil {
		return nil, fmt.Errorf("presign job report for job %s: %w", jobID, err)
	}

	return &JobReportResult{
		URL:         url,
		Filename:    report.Filename,
		GeneratedAt: report.GeneratedAt.Time,
	}, nil
}

// jobReportObjectKey returns the storage key for one generated report. The
// UUID suffix makes every generation's object distinct.
func jobReportObjectKey(tid, jid pgtype.UUID) string {
	return fmt.Sprintf("job-reports/%s/%s/%s.pdf",
		uuid.UUID(tid.Bytes).String(),
		uuid.UUID(jid.Bytes).String(),
		uuid.NewString(),
	)
}
