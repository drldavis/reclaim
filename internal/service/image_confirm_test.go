package service

import (
	"context"
	"errors"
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
	reads       []*store.Image
	readErrs    []error
	readCalls   int
	completeErr error
}

func (f *confirmRaceQueries) GetImageForJob(context.Context, *store.GetImageForJobParams) (*store.Image, error) {
	call := f.readCalls
	f.readCalls++
	if call < len(f.readErrs) && f.readErrs[call] != nil {
		return nil, f.readErrs[call]
	}
	return f.reads[call], nil
}

func (f *confirmRaceQueries) CompletePendingImage(context.Context, *store.CompletePendingImageParams) (*store.Image, error) {
	return nil, f.completeErr
}

func (f *confirmRaceQueries) GetJob(context.Context, *store.GetJobParams) (*store.Job, error) {
	panic("unexpected GetJob")
}

func (f *confirmRaceQueries) InsertPendingImage(context.Context, *store.InsertPendingImageParams) (*store.Image, error) {
	panic("unexpected InsertPendingImage")
}

func (f *confirmRaceQueries) DeletePendingImage(context.Context, pgtype.UUID) (int64, error) {
	panic("unexpected DeletePendingImage")
}

func (f *confirmRaceQueries) ListImagesByJob(context.Context, *store.ListImagesByJobParams) ([]*store.Image, error) {
	panic("unexpected ListImagesByJob")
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
	return &objectstore.ObjectMetadata{ContentType: "image/jpeg", ContentLength: 123, ETag: `"matching"`}, nil
}

func (confirmRaceObjects) Delete(context.Context, string) error {
	panic("unexpected Delete")
}

func TestImageConfirmReturnsUnavailableWhenMatchingCompletionIsFenced(t *testing.T) {
	tests := []struct {
		name    string
		claimed bool
	}{
		{name: "active reconciliation claim", claimed: true},
		{name: "unclaimed completion race", claimed: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pending := confirmRaceImage("PENDING", tt.claimed)
			queries := &confirmRaceQueries{
				reads:       []*store.Image{pending, pending},
				completeErr: pgx.ErrNoRows,
			}
			svc := NewImageService(queries, confirmRaceObjects{})

			_, err := svc.Confirm(context.Background(), confirmTenantID, confirmJobID, confirmImageID)

			require.Error(t, err)
			assert.ErrorIs(t, err, ErrUnavailable)
			assert.NotErrorIs(t, err, ErrConflict)
			assert.Contains(t, err.Error(), "same image_id")
			assert.Equal(t, 2, queries.readCalls)
		})
	}
}

func TestImageConfirmRaceRereadOutcomes(t *testing.T) {
	t.Run("completed by reconciler is idempotent success", func(t *testing.T) {
		pending := confirmRaceImage("PENDING", false)
		complete := confirmRaceImage("COMPLETE", false)
		queries := &confirmRaceQueries{
			reads:       []*store.Image{pending, complete},
			completeErr: pgx.ErrNoRows,
		}
		svc := NewImageService(queries, confirmRaceObjects{})

		result, err := svc.Confirm(context.Background(), confirmTenantID, confirmJobID, confirmImageID)

		require.NoError(t, err)
		assert.Equal(t, confirmImageID, result.ID)
	})

	t.Run("deleted binding is not found", func(t *testing.T) {
		pending := confirmRaceImage("PENDING", true)
		queries := &confirmRaceQueries{
			reads:       []*store.Image{pending},
			readErrs:    []error{nil, pgx.ErrNoRows},
			completeErr: pgx.ErrNoRows,
		}
		svc := NewImageService(queries, confirmRaceObjects{})

		_, err := svc.Confirm(context.Background(), confirmTenantID, confirmJobID, confirmImageID)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrNotFound)
		assert.False(t, errors.Is(err, ErrUnavailable))
	})
}

const (
	confirmTenantID = "20000000-0000-0000-0000-000000000002"
	confirmJobID    = "30000000-0000-0000-0000-000000000003"
	confirmImageID  = "10000000-0000-0000-0000-000000000001"
)

func confirmRaceImage(status string, claimed bool) *store.Image {
	imageID := uuid.MustParse(confirmImageID)
	tenantID := uuid.MustParse(confirmTenantID)
	jobID := uuid.MustParse(confirmJobID)
	img := &store.Image{
		ID:           pgtype.UUID{Bytes: imageID, Valid: true},
		TenantID:     pgtype.UUID{Bytes: tenantID, Valid: true},
		JobID:        pgtype.UUID{Bytes: jobID, Valid: true},
		RoomID:       "room-1",
		ObjectKey:    "images/tenant/job/image.jpg",
		ContentType:  "image/jpeg",
		CreatedAt:    pgtype.Timestamptz{Time: time.Now(), Valid: true},
		UploadStatus: status,
		ExpectedSize: pgtype.Int8{Int64: 123, Valid: true},
	}
	if claimed {
		claimID := uuid.MustParse("40000000-0000-0000-0000-000000000004")
		img.ReconcileToken = pgtype.UUID{Bytes: claimID, Valid: true}
		img.ReconcileStartedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	}
	return img
}
