package service

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/drldavis/reclaim/internal/objectstore"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type confirmRaceQueries struct {
	reads          []*store.Image
	readCalls      int
	completeResult *store.Image
	completeErr    error
}

func (f *confirmRaceQueries) GetImageForJob(context.Context, *store.GetImageForJobParams) (*store.Image, error) {
	call := f.readCalls
	f.readCalls++
	return f.reads[call], nil
}

func (f *confirmRaceQueries) CompleteImage(context.Context, *store.CompleteImageParams) (*store.Image, error) {
	return f.completeResult, f.completeErr
}

func (f *confirmRaceQueries) GetJob(context.Context, *store.GetJobParams) (*store.Job, error) {
	panic("unexpected GetJob")
}

func (f *confirmRaceQueries) InsertPendingImage(context.Context, *store.InsertPendingImageParams) (*store.Image, error) {
	panic("unexpected InsertPendingImage")
}

func (f *confirmRaceQueries) DeletePendingImage(context.Context, *store.DeletePendingImageParams) (int64, error) {
	panic("unexpected DeletePendingImage")
}

func (f *confirmRaceQueries) ListImagesByJob(context.Context, *store.ListImagesByJobParams) ([]*store.Image, error) {
	panic("unexpected ListImagesByJob")
}

func (f *confirmRaceQueries) CountCompleteImagesByJob(context.Context, *store.CountCompleteImagesByJobParams) (int64, error) {
	panic("unexpected CountCompleteImagesByJob")
}

func (f *confirmRaceQueries) CountRecentPendingImagesByJob(context.Context, *store.CountRecentPendingImagesByJobParams) (int64, error) {
	panic("unexpected CountRecentPendingImagesByJob")
}

func (f *confirmRaceQueries) GetImage(context.Context, *store.GetImageParams) (*store.Image, error) {
	panic("unexpected GetImage")
}

func (f *confirmRaceQueries) DeleteImage(context.Context, *store.DeleteImageParams) error {
	panic("unexpected DeleteImage")
}

type confirmRaceObjects struct{}

func (confirmRaceObjects) PresignPut(context.Context, string, string, int64, time.Duration) (string, map[string]string, error) {
	panic("unexpected PresignPut")
}

func (confirmRaceObjects) PresignGet(context.Context, string, time.Duration) (string, error) {
	return "https://example.test/image", nil
}

func (confirmRaceObjects) Head(context.Context, string) (*objectstore.ObjectMetadata, error) {
	return &objectstore.ObjectMetadata{ContentType: "image/jpeg", ContentLength: 123}, nil
}

func (confirmRaceObjects) Get(context.Context, string) (io.ReadCloser, error) {
	panic("unexpected Get")
}

func (confirmRaceObjects) Copy(context.Context, string, string) error {
	return nil
}

func (confirmRaceObjects) Delete(context.Context, string) error {
	return nil
}

func TestImageConfirmCompletionOutcomes(t *testing.T) {
	t.Run("completion is idempotent when another actor completes first", func(t *testing.T) {
		pending := confirmRaceImage("PENDING")
		complete := confirmRaceImage("COMPLETE")
		queries := &confirmRaceQueries{
			reads:          []*store.Image{pending},
			completeResult: complete,
		}
		svc := NewImageService(queries, confirmRaceObjects{})

		result, err := svc.Confirm(context.Background(), confirmTenantID, confirmJobID, confirmImageID)

		require.NoError(t, err)
		assert.Equal(t, confirmImageID, result.ID)
		assert.Equal(t, 1, queries.readCalls)
	})

	t.Run("deleted binding is not found", func(t *testing.T) {
		pending := confirmRaceImage("PENDING")
		queries := &confirmRaceQueries{
			reads:       []*store.Image{pending},
			completeErr: pgx.ErrNoRows,
		}
		svc := NewImageService(queries, confirmRaceObjects{})

		_, err := svc.Confirm(context.Background(), confirmTenantID, confirmJobID, confirmImageID)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrNotFound)
		assert.Equal(t, 1, queries.readCalls)
	})
}

const (
	confirmTenantID = "20000000-0000-0000-0000-000000000002"
	confirmJobID    = "30000000-0000-0000-0000-000000000003"
	confirmImageID  = "10000000-0000-0000-0000-000000000001"
)

func confirmRaceImage(status string) *store.Image {
	imageID := uuid.MustParse(confirmImageID)
	tenantID := uuid.MustParse(confirmTenantID)
	jobID := uuid.MustParse(confirmJobID)
	return &store.Image{
		ID:           pgtype.UUID{Bytes: imageID, Valid: true},
		TenantID:     pgtype.UUID{Bytes: tenantID, Valid: true},
		JobID:        pgtype.UUID{Bytes: jobID, Valid: true},
		RoomID:       pgtype.UUID{Bytes: uuid.MustParse("33333333-3333-3333-3333-333333333331"), Valid: true},
		ObjectKey:    "images/tenant/job/image.jpg",
		ContentType:  "image/jpeg",
		CreatedAt:    pgtype.Timestamptz{Time: time.Now(), Valid: true},
		UploadStatus: status,
		ExpectedSize: pgtype.Int8{Int64: 123, Valid: true},
	}
}
