package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// presignTTL is how long a returned PDF download link stays valid — enough for
// a mobile download-then-share flow without leaving long-lived public URLs around.
const presignTTL = 15 * time.Minute

// PDFRenderer converts an HTML document to PDF bytes (implemented by gotenberg.Client).
type PDFRenderer interface {
	Render(ctx context.Context, html string) ([]byte, error)
}

// ObjectStore stores rendered PDFs and mints presigned download URLs
// (implemented by objectstore.Client).
type ObjectStore interface {
	Upload(ctx context.Context, key string, body []byte, contentType string) error
	PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)
}

type PDFService struct {
	q        *store.Queries
	renderer PDFRenderer
	objects  ObjectStore
}

func NewPDFService(q *store.Queries, renderer PDFRenderer, objects ObjectStore) *PDFService {
	return &PDFService{q: q, renderer: renderer, objects: objects}
}

type PDFResult struct {
	URL         string    `json:"url"`
	GeneratedAt time.Time `json:"generated_at"`
}

// Generate renders the job's submission packet, stores it, and records the
// reference on the job. Regenerating overwrites the previous file — no history.
func (s *PDFService) Generate(ctx context.Context, jobID, tenantID string) (*PDFResult, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}

	job, err := s.q.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("get job %s: %w", jobID, err)
	}
	items, err := s.q.ListLineItemsByJob(ctx, &store.ListLineItemsByJobParams{JobID: jid, TenantID: tid})
	if err != nil {
		return nil, fmt.Errorf("list line items for job %s: %w", jobID, err)
	}

	generatedAt := time.Now().UTC()
	html, err := renderPDFHTML(job, items, generatedAt.Format("Jan 2, 2006 3:04 PM MST"))
	if err != nil {
		return nil, fmt.Errorf("render html for job %s: %w", jobID, err)
	}
	pdf, err := s.renderer.Render(ctx, html)
	if err != nil {
		return nil, fmt.Errorf("render pdf for job %s: %w", jobID, err)
	}

	key := pdfObjectKey(tenantID, jobID)
	if err := s.objects.Upload(ctx, key, pdf, "application/pdf"); err != nil {
		return nil, fmt.Errorf("upload pdf for job %s: %w", jobID, err)
	}

	if _, err := s.q.UpdateJobPDF(ctx, &store.UpdateJobPDFParams{
		ID:             jid,
		TenantID:       tid,
		PdfObjectKey:   pgtype.Text{String: key, Valid: true},
		PdfGeneratedAt: pgtype.Timestamptz{Time: generatedAt, Valid: true},
	}); err != nil {
		return nil, fmt.Errorf("record pdf for job %s: %w", jobID, err)
	}

	url, err := s.objects.PresignGet(ctx, key, presignTTL)
	if err != nil {
		return nil, fmt.Errorf("presign pdf for job %s: %w", jobID, err)
	}
	return &PDFResult{URL: url, GeneratedAt: generatedAt}, nil
}

// GetURL returns a fresh presigned URL for the job's most recently generated PDF.
func (s *PDFService) GetURL(ctx context.Context, jobID, tenantID string) (*PDFResult, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}

	job, err := s.q.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("get job %s: %w", jobID, err)
	}
	if !job.PdfObjectKey.Valid {
		return nil, fmt.Errorf("no pdf generated for job %s: %w", jobID, ErrNotFound)
	}

	url, err := s.objects.PresignGet(ctx, job.PdfObjectKey.String, presignTTL)
	if err != nil {
		return nil, fmt.Errorf("presign pdf for job %s: %w", jobID, err)
	}
	return &PDFResult{URL: url, GeneratedAt: job.PdfGeneratedAt.Time}, nil
}

func pdfObjectKey(tenantID, jobID string) string {
	return fmt.Sprintf("pdfs/%s/%s.pdf", tenantID, jobID)
}
