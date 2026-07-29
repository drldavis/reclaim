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
	tid, jid, job, err := s.getExportJob(ctx, tenantID, jobID)
	if err != nil {
		return nil, err
	}

	if !acknowledgePending {
		pendingCount, err := s.store.CountRecentPendingImagesByJob(ctx, &store.CountRecentPendingImagesByJobParams{
			JobID:    jid,
			TenantID: tid,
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
		JobID: jid, TenantID: tid,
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
	if err := json.Unmarshal(job.Rooms, &rooms); err != nil {
		return nil, fmt.Errorf("decode rooms for job %s: %w", jobID, err)
	}

	type exportBucket struct {
		name   string
		images []*store.Image
		orphan bool
	}

	buckets := make([]exportBucket, len(rooms))
	roomBucketByID := make(map[string]int, len(rooms))
	for i, room := range rooms {
		buckets[i].name = room.Name
		roomBucketByID[room.ID] = i
	}

	orphanImages := make([]*store.Image, 0)
	for _, image := range images {
		if bucketIndex, ok := roomBucketByID[image.RoomID]; ok {
			buckets[bucketIndex].images = append(buckets[bucketIndex].images, image)
			continue
		}
		orphanImages = append(orphanImages, image)
	}
	if len(orphanImages) > 0 {
		buckets = append(buckets, exportBucket{
			name: "Unassigned", images: orphanImages, orphan: true,
		})
	}

	survivingBuckets := buckets[:0]
	for _, bucket := range buckets {
		if len(bucket.images) > 0 {
			survivingBuckets = append(survivingBuckets, bucket)
		}
	}

	entries := make([]ExportEntry, 0, len(images))
	usedFolderNames := make(map[string]struct{}, len(survivingBuckets))
	for _, bucket := range survivingBuckets {
		baseName := "Unassigned"
		if !bucket.orphan {
			baseName = sanitizeExportName(bucket.name)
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

	rawName := strings.TrimSpace(job.InsuredFirstName.String + " " + job.InsuredLastName.String)
	filename := ""
	if strings.ContainsFunc(rawName, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsDigit(r)
	}) {
		filename = sanitizeExportName(rawName) + "-images.zip"
	}
	if filename == "" {
		filename = "job-" + uuid.UUID(jid.Bytes).String()[:8] + "-images.zip"
	}

	return &ExportPlan{Filename: filename, Entries: entries}, nil
}

func (s *ImageService) ExportStatus(
	ctx context.Context,
	tenantID string,
	jobID string,
) (*ExportStatus, error) {
	tid, jid, _, err := s.getExportJob(ctx, tenantID, jobID)
	if err != nil {
		return nil, err
	}

	photoCount, err := s.store.CountCompleteImagesByJob(ctx, &store.CountCompleteImagesByJobParams{
		JobID: jid, TenantID: tid,
	})
	if err != nil {
		return nil, fmt.Errorf("count complete images for job %s: %w", jobID, err)
	}
	pendingCount, err := s.store.CountRecentPendingImagesByJob(ctx, &store.CountRecentPendingImagesByJobParams{
		JobID:    jid,
		TenantID: tid,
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
	defer body.Close()

	if _, err := io.Copy(w, body); err != nil {
		return &ExportObjectError{ObjectKey: objectKey, Err: fmt.Errorf("stream: %w", err)}
	}
	return nil
}

func (s *ImageService) getExportJob(
	ctx context.Context,
	tenantID string,
	jobID string,
) (pgtype.UUID, pgtype.UUID, *store.Job, error) {
	tid, err := parseUUID(tenantID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	jid, err := parseUUID(jobID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}

	job, err := s.store.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pgtype.UUID{}, pgtype.UUID{}, nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return pgtype.UUID{}, pgtype.UUID{}, nil, fmt.Errorf("verify job %s: %w", jobID, err)
	}
	return tid, jid, job, nil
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
	if sanitized == "" {
		return "Room"
	}
	return sanitized
}
