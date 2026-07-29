package service

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type ExportEntry struct {
	ObjectKey string
	ZipPath   string
	CreatedAt time.Time
}

type ExportPlan struct {
	Filename string
	Entries  []ExportEntry
}

type ExportStatus struct {
	PhotoCount   int64 `json:"photo_count"`
	PendingCount int64 `json:"pending_count"`
}

type exportJobScope struct {
	tenantID pgtype.UUID
	jobID    pgtype.UUID
	job      *store.Job
}

// PendingUploadsError reports uploads still in flight.
type PendingUploadsError struct {
	Count int
}

func (e *PendingUploadsError) Error() string {
	return fmt.Sprintf("%d photo(s) are still uploading", e.Count)
}

func (e *PendingUploadsError) Unwrap() error {
	return ErrConflict
}

type ExportObjectError struct {
	ObjectKey string
	Err       error
}

func (e *ExportObjectError) Error() string {
	return fmt.Sprintf("export object %s: %v", e.ObjectKey, e.Err)
}

func (e *ExportObjectError) Unwrap() error {
	return e.Err
}

func (s *ImageService) PrepareExport(
	ctx context.Context,
	tenantID string,
	jobID string,
	acknowledgePending bool,
) (*ExportPlan, error) {
	jobScope, err := s.loadExportJob(ctx, tenantID, jobID)
	if err != nil {
		return nil, err
	}

	if !acknowledgePending {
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
		if pendingCount > 0 {
			return nil, &PendingUploadsError{Count: int(pendingCount)}
		}
	}

	images, err := s.store.ListImagesByJob(ctx, &store.ListImagesByJobParams{
		JobID: jobScope.jobID, TenantID: jobScope.tenantID,
	})
	if err != nil {
		return nil, fmt.Errorf("list images for job %s: %w", jobID, err)
	}
	if len(images) == 0 {
		return nil, fmt.Errorf("%w: job has no photos to export", ErrValidation)
	}

	var rooms []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(jobScope.job.Rooms, &rooms); err != nil {
		return nil, fmt.Errorf("decode rooms for job %s: %w", jobID, err)
	}

	type exportBucket struct {
		name   string
		images []*store.Image
	}

	knownRoomIDs := make(map[string]struct{}, len(rooms))
	for _, room := range rooms {
		knownRoomIDs[room.ID] = struct{}{}
	}

	imagesByRoomID := make(map[string][]*store.Image, len(rooms))
	orphanImages := make([]*store.Image, 0)
	for _, image := range images {
		if _, exists := knownRoomIDs[image.RoomID]; !exists {
			orphanImages = append(orphanImages, image)
		} else {
			imagesByRoomID[image.RoomID] = append(imagesByRoomID[image.RoomID], image)
		}
	}

	buckets := make([]exportBucket, 0, len(rooms)+1)
	for _, room := range rooms {
		if roomImages := imagesByRoomID[room.ID]; len(roomImages) > 0 {
			buckets = append(buckets, exportBucket{
				name: room.Name, images: roomImages,
			})
		}
	}
	if len(orphanImages) > 0 {
		buckets = append(buckets, exportBucket{
			name: "Unassigned", images: orphanImages,
		})
	}

	entries := make([]ExportEntry, 0, len(images))
	usedFolderNames := make(map[string]struct{}, len(buckets))
	for _, bucket := range buckets {
		baseName := sanitizeExportName(bucket.name)
		if baseName == "" {
			baseName = "Unnamed Room"
		}
		folderName := baseName
		for suffix := 2; ; suffix++ {
			if _, exists := usedFolderNames[folderName]; !exists {
				break
			}
			folderName = fmt.Sprintf("%s (%d)", baseName, suffix)
		}
		usedFolderNames[folderName] = struct{}{}

		for i, image := range bucket.images {
			ext, ok := allowedImageContentTypes[image.ContentType]
			if !ok {
				ext = filepath.Ext(image.ObjectKey)
			}
			entries = append(entries, ExportEntry{
				ObjectKey: image.ObjectKey,
				ZipPath:   fmt.Sprintf("%s/%s-%02d%s", folderName, folderName, i+1, ext),
				CreatedAt: image.CreatedAt.Time,
			})
		}
	}

	rawName := strings.TrimSpace(
		jobScope.job.InsuredFirstName.String + " " + jobScope.job.InsuredLastName.String,
	)
	var filename string
	if strings.ContainsFunc(rawName, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsDigit(r)
	}) {
		filename = sanitizeExportName(rawName) + "-images.zip"
	} else {
		filename = "job-" + uuid.UUID(jobScope.jobID.Bytes).String()[:8] + "-images.zip"
	}

	return &ExportPlan{Filename: filename, Entries: entries}, nil
}

func (s *ImageService) ExportStatus(
	ctx context.Context,
	tenantID string,
	jobID string,
) (*ExportStatus, error) {
	jobScope, err := s.loadExportJob(ctx, tenantID, jobID)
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

	return &ExportStatus{PhotoCount: photoCount, PendingCount: pendingCount}, nil
}

func (s *ImageService) WriteExportZip(
	ctx context.Context,
	plan *ExportPlan,
	w io.Writer,
) error {
	zw := zip.NewWriter(w)
	for _, entry := range plan.Entries {
		header := &zip.FileHeader{
			Name:     entry.ZipPath,
			Method:   zip.Store,
			Modified: entry.CreatedAt,
		}
		entryWriter, err := zw.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("create zip entry %s: %w", entry.ZipPath, err)
		}
		if err := s.writeExportEntry(ctx, entry.ObjectKey, entryWriter); err != nil {
			return err
		}
	}
	return zw.Close()
}

func (s *ImageService) writeExportEntry(
	ctx context.Context,
	objectKey string,
	w io.Writer,
) error {
	body, err := s.objects.Get(ctx, objectKey)
	if err != nil {
		return &ExportObjectError{ObjectKey: objectKey, Err: fmt.Errorf("get: %w", err)}
	}
	defer func() {
		// The body is fully consumed before cleanup; a close failure cannot
		// invalidate bytes already written to the archive.
		_ = body.Close()
	}()

	if _, err := io.Copy(w, body); err != nil {
		return &ExportObjectError{ObjectKey: objectKey, Err: fmt.Errorf("stream: %w", err)}
	}
	return nil
}

// loadExportJob parses the service inputs and verifies that the requested job
// belongs to the authenticated tenant.
func (s *ImageService) loadExportJob(
	ctx context.Context,
	tenantID string,
	jobID string,
) (*exportJobScope, error) {
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}

	job, err := s.store.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("verify job %s: %w", jobID, err)
	}
	return &exportJobScope{tenantID: tid, jobID: jid, job: job}, nil
}

func sanitizeExportName(name string) string {
	sanitized := strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '_'
		}
		if r >= 0 && r <= 0x1f {
			return '_'
		}
		return r
	}, name)

	runes := []rune(sanitized)
	if len(runes) > 60 {
		sanitized = string(runes[:60])
	}
	sanitized = strings.TrimFunc(sanitized, func(r rune) bool {
		return r == '.' || unicode.IsSpace(r)
	})
	return sanitized
}
