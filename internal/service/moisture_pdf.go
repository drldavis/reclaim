package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type moisturePDFStore interface {
	GetJob(context.Context, *store.GetJobParams) (*store.Job, error)
	ListDailyMoistureEntriesByJob(
		context.Context,
		*store.ListDailyMoistureEntriesByJobParams,
	) ([]*store.DailyMoistureEntry, error)
}

type MoisturePDFRenderer interface {
	RenderWithFooter(ctx context.Context, html, footerHTML string) ([]byte, error)
}

type MoisturePDFService struct {
	store    moisturePDFStore
	renderer MoisturePDFRenderer
	objects  ObjectStore
	clock    func() time.Time
}

func NewMoisturePDFService(
	store moisturePDFStore,
	renderer MoisturePDFRenderer,
	objects ObjectStore,
	clock func() time.Time,
) *MoisturePDFService {
	return &MoisturePDFService{
		store:    store,
		renderer: renderer,
		objects:  objects,
		clock:    clock,
	}
}

type MoisturePDFResult struct {
	URL         string    `json:"url"`
	Filename    string    `json:"filename"`
	GeneratedAt time.Time `json:"generated_at"`
}

func (s *MoisturePDFService) Generate(
	ctx context.Context,
	jobID string,
	tenantID string,
	timeZone string,
) (*MoisturePDFResult, error) {
	jid, err := validateID(jobID, "jobID")
	if err != nil {
		return nil, err
	}
	tid, err := validateID(tenantID, "tenantID")
	if err != nil {
		return nil, err
	}
	if timeZone == "" || timeZone == "Local" {
		return nil, fmt.Errorf("%w: invalid time_zone", ErrValidation)
	}
	location, err := time.LoadLocation(timeZone)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid time_zone", ErrValidation)
	}

	job, err := s.store.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("get job %s for moisture PDF: %w", jobID, err)
	}

	storedEntries, err := s.store.ListDailyMoistureEntriesByJob(
		ctx,
		&store.ListDailyMoistureEntriesByJobParams{JobID: jid, TenantID: tid},
	)
	if err != nil {
		return nil, fmt.Errorf("list moisture entries for job %s PDF: %w", jobID, err)
	}
	if len(storedEntries) == 0 {
		return nil, fmt.Errorf("job %s has no moisture entries: %w", jobID, ErrConflict)
	}

	entries := make([]DailyMoistureEntry, len(storedEntries))
	for index := range storedEntries {
		storedEntry := storedEntries[len(storedEntries)-1-index]
		entry, err := dailyMoistureEntryFromStore(storedEntry)
		if err != nil {
			return nil, fmt.Errorf("decode moisture entry for job %s PDF: %w", jobID, err)
		}
		entries[index] = entry
	}

	generatedAt := s.clock().UTC()
	data := buildMoisturePDFData(job, entries, generatedAt.In(location))
	html, err := renderMoisturePDFHTML(data)
	if err != nil {
		return nil, fmt.Errorf("render moisture HTML for job %s: %w", jobID, err)
	}
	footerHTML, err := renderMoisturePDFFooter()
	if err != nil {
		return nil, fmt.Errorf("render moisture footer for job %s: %w", jobID, err)
	}
	pdf, err := s.renderer.RenderWithFooter(ctx, html, footerHTML)
	if err != nil {
		return nil, fmt.Errorf("render moisture PDF for job %s: %w", jobID, err)
	}

	canonicalJobID := uuid.UUID(jid.Bytes).String()
	canonicalTenantID := uuid.UUID(tid.Bytes).String()
	key := moisturePDFObjectKey(canonicalTenantID, canonicalJobID)
	if err := s.objects.Upload(ctx, key, pdf, "application/pdf"); err != nil {
		return nil, fmt.Errorf("upload moisture PDF for job %s: %w", jobID, err)
	}
	url, err := s.objects.PresignGet(ctx, key, presignTTL)
	if err != nil {
		return nil, fmt.Errorf("presign moisture PDF for job %s: %w", jobID, err)
	}

	return &MoisturePDFResult{
		URL:         url,
		Filename:    moisturePDFFilename(job, canonicalJobID),
		GeneratedAt: generatedAt,
	}, nil
}

func moisturePDFObjectKey(tenantID, jobID string) string {
	return fmt.Sprintf("pdfs/%s/%s/moisture-log.pdf", tenantID, jobID)
}
