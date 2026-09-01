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

type humidityReadingsPDFStore interface {
	GetJob(context.Context, *store.GetJobParams) (*store.Job, error)
	ListDailyHumidityReadingsByJob(
		context.Context,
		*store.ListDailyHumidityReadingsByJobParams,
	) ([]*store.DailyHumidityReading, error)
}

type HumidityReadingsPDFRenderer interface {
	RenderWithFooter(ctx context.Context, html, footerHTML string) ([]byte, error)
}

type HumidityReadingsPDFService struct {
	store    humidityReadingsPDFStore
	renderer HumidityReadingsPDFRenderer
	objects  ObjectStore
	clock    func() time.Time
}

func NewHumidityReadingsPDFService(
	store humidityReadingsPDFStore,
	renderer HumidityReadingsPDFRenderer,
	objects ObjectStore,
	clock func() time.Time,
) *HumidityReadingsPDFService {
	return &HumidityReadingsPDFService{
		store:    store,
		renderer: renderer,
		objects:  objects,
		clock:    clock,
	}
}

type HumidityReadingsPDFResult struct {
	URL         string    `json:"url"`
	Filename    string    `json:"filename"`
	GeneratedAt time.Time `json:"generated_at"`
}

func (s *HumidityReadingsPDFService) Generate(
	ctx context.Context,
	jobID string,
	tenantID string,
	timeZone string,
) (*HumidityReadingsPDFResult, error) {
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
		return nil, fmt.Errorf("get job %s for humidity readings PDF: %w", jobID, err)
	}

	storedEntries, err := s.store.ListDailyHumidityReadingsByJob(
		ctx,
		&store.ListDailyHumidityReadingsByJobParams{JobID: jid, TenantID: tid},
	)
	if err != nil {
		return nil, fmt.Errorf("list humidity readings for job %s PDF: %w", jobID, err)
	}
	if len(storedEntries) == 0 {
		return nil, fmt.Errorf("job %s has no humidity readings: %w", jobID, ErrConflict)
	}

	entries := make([]DailyHumidityReading, len(storedEntries))
	for index := range storedEntries {
		storedEntry := storedEntries[len(storedEntries)-1-index]
		entry, err := dailyHumidityReadingFromStore(storedEntry)
		if err != nil {
			return nil, fmt.Errorf("decode humidity reading for job %s PDF: %w", jobID, err)
		}
		entries[index] = entry
	}

	generatedAt := s.clock().UTC()
	data := buildHumidityReadingsPDFData(job, entries, generatedAt.In(location))
	html, err := renderHumidityReadingsPDFHTML(data)
	if err != nil {
		return nil, fmt.Errorf("render humidity readings HTML for job %s: %w", jobID, err)
	}
	footerHTML, err := renderHumidityReadingsPDFFooter()
	if err != nil {
		return nil, fmt.Errorf("render humidity readings footer for job %s: %w", jobID, err)
	}
	pdf, err := s.renderer.RenderWithFooter(ctx, html, footerHTML)
	if err != nil {
		return nil, fmt.Errorf("render humidity readings PDF for job %s: %w", jobID, err)
	}

	canonicalJobID := uuid.UUID(jid.Bytes).String()
	canonicalTenantID := uuid.UUID(tid.Bytes).String()
	key := humidityReadingsPDFObjectKey(canonicalTenantID, canonicalJobID)
	if err := s.objects.Upload(ctx, key, pdf, "application/pdf"); err != nil {
		return nil, fmt.Errorf("upload humidity readings PDF for job %s: %w", jobID, err)
	}
	url, err := s.objects.PresignGet(ctx, key, presignTTL)
	if err != nil {
		return nil, fmt.Errorf("presign humidity readings PDF for job %s: %w", jobID, err)
	}

	return &HumidityReadingsPDFResult{
		URL:         url,
		Filename:    humidityReadingsPDFFilename(job, canonicalJobID),
		GeneratedAt: generatedAt,
	}, nil
}

func humidityReadingsPDFObjectKey(tenantID, jobID string) string {
	return fmt.Sprintf("pdfs/%s/%s/humidity-readings.pdf", tenantID, jobID)
}
