package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"io"
	"strings"

	"github.com/drldavis/reclaim/internal/objectstore"
)

// JobReportImageSource retrieves photo bytes for embedding in the Job Report PDF.
type JobReportImageSource interface {
	Get(ctx context.Context, key string) (io.ReadCloser, error)
}

// JobReportPDFRenderer converts HTML and a page-aware footer to PDF bytes.
type JobReportPDFRenderer interface {
	RenderWithFooter(ctx context.Context, html, footerHTML string) ([]byte, error)
}

// JobReportPDFService renders the unified Job Report PDF from a composition snapshot.
type JobReportPDFService struct {
	imageSource JobReportImageSource
	renderer    JobReportPDFRenderer
}

// JobReportPDFRenderResult is the rendered PDF bytes and authoritative filename.
type JobReportPDFRenderResult struct {
	Filename string
	PDF      []byte
}

// NewJobReportPDFService creates a JobReportPDFService.
func NewJobReportPDFService(imageSource JobReportImageSource, renderer JobReportPDFRenderer) *JobReportPDFService {
	return &JobReportPDFService{imageSource: imageSource, renderer: renderer}
}

// Render builds the HTML for the given composition, embeds photos, and renders a PDF.
func (s *JobReportPDFService) Render(ctx context.Context, composition *JobReportComposition) (*JobReportPDFRenderResult, error) {
	if composition == nil {
		return nil, fmt.Errorf("%w: composition is required", ErrValidation)
	}

	// A whitespace-only tenant name is blank: no branding may appear in the
	// report body or the footer.
	tenantName := strings.TrimSpace(composition.TenantName)

	data, err := s.buildJobReportPDFData(ctx, composition, tenantName)
	if err != nil {
		return nil, fmt.Errorf("build job report PDF data: %w", err)
	}

	html, err := renderJobReportPDFHTML(data)
	if err != nil {
		return nil, fmt.Errorf("render job report HTML: %w", err)
	}

	footerHTML, err := renderJobReportPDFFooter(tenantName)
	if err != nil {
		return nil, fmt.Errorf("render job report footer: %w", err)
	}

	pdf, err := s.renderer.RenderWithFooter(ctx, html, footerHTML)
	if err != nil {
		return nil, fmt.Errorf("render job report PDF: %w", err)
	}

	return &JobReportPDFRenderResult{Filename: composition.Filename, PDF: pdf}, nil
}

func (s *JobReportPDFService) buildJobReportPDFData(
	ctx context.Context,
	composition *JobReportComposition,
	tenantName string,
) (*jobReportPDFData, error) {
	data := &jobReportPDFData{
		TenantName:  tenantName,
		GeneratedAt: composition.GeneratedAtLocal,
		JobDetails:  jobReportPDFJobDetails(composition.JobDetails),
		DemoSheet:   buildJobReportPDFDemoSheet(composition.DemoSheet),
	}

	if composition.Photos != nil {
		photos, err := s.buildJobReportPDFPhotos(ctx, composition.Photos)
		if err != nil {
			return nil, err
		}
		data.Photos = photos
	}

	if composition.HumidityReadings != nil {
		data.Humidity = buildJobReportPDFHumidity(*composition.HumidityReadings)
	}

	return data, nil
}

func (s *JobReportPDFService) buildJobReportPDFPhotos(ctx context.Context, photos *JobReportPhotos) (*jobReportPDFPhotos, error) {
	embedded := make([]jobReportPDFPhoto, 0, photos.Count)
	for _, group := range photos.Groups {
		for _, photo := range group.Photos {
			src, err := s.embedPhoto(ctx, photo)
			if err != nil {
				return nil, fmt.Errorf("embed photo %s: %w", photo.ObjectKey, err)
			}
			embedded = append(embedded, jobReportPDFPhoto{
				Src:      template.URL(src),
				Sequence: photo.Sequence,
				Caption:  fmt.Sprintf("Photo %d", photo.Sequence),
				RoomName: group.RoomName,
				Date:     group.Date,
			})
		}
	}

	return &jobReportPDFPhotos{
		Count: photos.Count,
		Pages: chunkJobReportPhotos(embedded, jobReportPhotosPerPage),
	}, nil
}

func (s *JobReportPDFService) embedPhoto(ctx context.Context, photo JobReportPhoto) (string, error) {
	// Production compositions carry bytes captured while their image rows were
	// locked. The object lookup keeps the renderer usable with direct, already-
	// consistent compositions in focused tests and other callers.
	photoBytes := photo.SnapshotBytes
	if photoBytes != nil {
		encoded := base64.StdEncoding.EncodeToString(photoBytes)
		return fmt.Sprintf("data:%s;base64,%s", photo.ContentType, encoded), nil
	}

	body, err := s.imageSource.Get(ctx, photo.ObjectKey)
	if err != nil {
		if errors.Is(err, objectstore.ErrObjectNotFound) {
			return "", fmt.Errorf("photo %s not found: %w", photo.ObjectKey, ErrNotFound)
		}
		return "", fmt.Errorf("get photo %s: %w", photo.ObjectKey, err)
	}
	defer func() { _ = body.Close() }()

	photoBytes, err = io.ReadAll(body)
	if err != nil {
		return "", fmt.Errorf("read photo %s: %w", photo.ObjectKey, err)
	}

	encoded := base64.StdEncoding.EncodeToString(photoBytes)
	return fmt.Sprintf("data:%s;base64,%s", photo.ContentType, encoded), nil
}

func chunkJobReportPhotos(photos []jobReportPDFPhoto, size int) []jobReportPDFPhotoPage {
	if len(photos) == 0 {
		return nil
	}

	pageCount := (len(photos) + size - 1) / size
	pages := make([]jobReportPDFPhotoPage, 0, pageCount)
	for index := 0; index < len(photos); index += size {
		end := index + size
		if end > len(photos) {
			end = len(photos)
		}
		pages = append(pages, jobReportPDFPhotoPage{
			Photos:          photos[index:end],
			PageBreakBefore: index > 0,
		})
	}
	return pages
}

func buildJobReportPDFDemoSheet(demoSheet JobReportDemoSheet) jobReportPDFDemoSheet {
	jobLevelItems := make([]jobReportPDFLineItem, len(demoSheet.JobLevelItems))
	for index, item := range demoSheet.JobLevelItems {
		jobLevelItems[index] = jobReportPDFLineItem(item)
	}

	rooms := make([]jobReportPDFRoom, len(demoSheet.Rooms))
	for index, room := range demoSheet.Rooms {
		items := make([]jobReportPDFLineItem, len(room.Items))
		for itemIndex, item := range room.Items {
			items[itemIndex] = jobReportPDFLineItem(item)
		}
		rooms[index] = jobReportPDFRoom{
			Name:    room.Name,
			IsEmpty: room.IsEmpty,
			Items:   items,
		}
	}

	return jobReportPDFDemoSheet{
		IsEmpty:       demoSheet.IsEmpty,
		JobLevelItems: jobLevelItems,
		Rooms:         rooms,
	}
}

func buildJobReportPDFHumidity(readings JobReportHumidityReadings) *jobReportPDFHumidity {
	entries := make([]jobReportPDFHumidityEntry, len(readings.Entries))
	for index, entry := range readings.Entries {
		rows := make([]jobReportPDFHumidityRow, len(entry.Rows))
		for rowIndex, row := range entry.Rows {
			rows[rowIndex] = jobReportPDFHumidityRow(row)
		}
		entries[index] = jobReportPDFHumidityEntry{
			LoggedDate: entry.LoggedDate,
			Rows:       rows,
		}
	}
	return &jobReportPDFHumidity{Count: readings.Count, Entries: entries}
}
