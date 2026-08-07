package handler

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/objectstore"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

const (
	handlerExportTenantID = "20000000-0000-0000-0000-000000000002"
	handlerExportJobID    = "30000000-0000-0000-0000-000000000003"
)

type handlerExportStore struct {
	job    *store.Job
	images []*store.Image
}

func (f *handlerExportStore) GetJob(context.Context, *store.GetJobParams) (*store.Job, error) {
	return f.job, nil
}

func (*handlerExportStore) InsertPendingImage(context.Context, *store.InsertPendingImageParams) (*store.Image, error) {
	panic("unexpected InsertPendingImage")
}

func (*handlerExportStore) DeletePendingImage(context.Context, *store.DeletePendingImageParams) (int64, error) {
	panic("unexpected DeletePendingImage")
}

func (*handlerExportStore) GetImageForJob(context.Context, *store.GetImageForJobParams) (*store.Image, error) {
	panic("unexpected GetImageForJob")
}

func (*handlerExportStore) CompleteImage(context.Context, *store.CompleteImageParams) (*store.Image, error) {
	panic("unexpected CompleteImage")
}

func (f *handlerExportStore) ListImagesByJob(context.Context, *store.ListImagesByJobParams) ([]*store.Image, error) {
	return f.images, nil
}

func (f *handlerExportStore) CountCompleteImagesByJob(context.Context, *store.CountCompleteImagesByJobParams) (int64, error) {
	return int64(len(f.images)), nil
}

func (*handlerExportStore) CountRecentPendingImagesByJob(context.Context, *store.CountRecentPendingImagesByJobParams) (int64, error) {
	return 0, nil
}

func (*handlerExportStore) GetImage(context.Context, *store.GetImageParams) (*store.Image, error) {
	panic("unexpected GetImage")
}

func (*handlerExportStore) DeleteImage(context.Context, *store.DeleteImageParams) error {
	panic("unexpected DeleteImage")
}

type handlerExportObjects struct {
	getCalls int
}

func (*handlerExportObjects) PresignPut(context.Context, string, string, int64, time.Duration) (string, map[string]string, error) {
	panic("unexpected PresignPut")
}

func (*handlerExportObjects) PresignGet(context.Context, string, time.Duration) (string, error) {
	panic("unexpected PresignGet")
}

func (*handlerExportObjects) Head(context.Context, string) (*objectstore.ObjectMetadata, error) {
	panic("unexpected Head")
}

func (f *handlerExportObjects) Get(context.Context, string) (io.ReadCloser, error) {
	f.getCalls++
	if f.getCalls == 2 {
		return nil, errors.New("second object failed")
	}
	return io.NopCloser(strings.NewReader("first")), nil
}

func (*handlerExportObjects) Delete(context.Context, string) error {
	panic("unexpected Delete")
}

func TestExportZipPanicsWithAbortHandlerOnStreamFailure(t *testing.T) {
	tenantID := uuid.MustParse(handlerExportTenantID)
	jobID := uuid.MustParse(handlerExportJobID)
	fakeStore := &handlerExportStore{
		job: &store.Job{
			ID:       pgtype.UUID{Bytes: jobID, Valid: true},
			TenantID: pgtype.UUID{Bytes: tenantID, Valid: true},
			Rooms:    []byte(`[{"id":"room","name":"Room"}]`),
		},
		images: []*store.Image{
			{
				RoomID:      "room",
				ObjectKey:   "one.jpg",
				ContentType: "image/jpeg",
				CreatedAt: pgtype.Timestamptz{
					Time: time.Date(2026, time.August, 5, 16, 0, 0, 0, time.UTC), Valid: true,
				},
			},
			{
				RoomID:      "room",
				ObjectKey:   "two.jpg",
				ContentType: "image/jpeg",
				CreatedAt: pgtype.Timestamptz{
					Time: time.Date(2026, time.August, 5, 17, 0, 0, 0, time.UTC), Valid: true,
				},
			},
		},
	}
	h := NewImageHandler(service.NewImageService(fakeStore, &handlerExportObjects{}))
	e := echo.New()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/"+handlerExportJobID+"/images.zip", nil)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	c.SetPath("/api/v1/jobs/:jobId/images.zip")
	c.SetParamNames("jobId")
	c.SetParamValues(handlerExportJobID)
	c.Set(middleware.ContextKeyTenantID, handlerExportTenantID)

	require.PanicsWithValue(t, http.ErrAbortHandler, func() {
		_ = h.ExportZip(c)
	})
	require.Equal(t, http.StatusOK, response.Code)
}

func TestExportZipTimeZone(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		wantPath string
	}{
		{
			name:     "valid timezone reaches export paths",
			query:    "?tz=America%2FDenver",
			wantPath: "Room/2026-08-06/Room-01.jpg",
		},
		{
			name:     "invalid timezone falls back to UTC",
			query:    "?tz=not%2Fa-zone",
			wantPath: "Room/2026-08-07/Room-01.jpg",
		},
		{
			// R14 enumerates absent, empty, and unparseable separately, so all three
			// are pinned even though absent and empty hit the same branch —
			// c.QueryParam returns "" for both. Caveat: this asserts the default is
			// UTC, but it cannot prove the handler names UTC explicitly, because CI
			// runs with TZ=UTC where time.Local == time.UTC. Catching that swap
			// would need a non-UTC TZ or an injected location.
			name:     "absent timezone falls back to UTC",
			query:    "",
			wantPath: "Room/2026-08-07/Room-01.jpg",
		},
		{
			name:     "empty timezone falls back to UTC",
			query:    "?tz=",
			wantPath: "Room/2026-08-07/Room-01.jpg",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tenantID := uuid.MustParse(handlerExportTenantID)
			jobID := uuid.MustParse(handlerExportJobID)
			fakeStore := &handlerExportStore{
				job: &store.Job{
					ID:       pgtype.UUID{Bytes: jobID, Valid: true},
					TenantID: pgtype.UUID{Bytes: tenantID, Valid: true},
					Rooms:    []byte(`[{"id":"room","name":"Room"}]`),
				},
				images: []*store.Image{
					{
						RoomID:      "room",
						ObjectKey:   "one.jpg",
						ContentType: "image/jpeg",
						CreatedAt: pgtype.Timestamptz{
							Time:  time.Date(2026, time.August, 7, 0, 30, 0, 0, time.UTC),
							Valid: true,
						},
					},
				},
			}
			h := NewImageHandler(service.NewImageService(fakeStore, &handlerExportObjects{}))
			e := echo.New()
			request := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/jobs/"+handlerExportJobID+"/images.zip"+test.query,
				nil,
			)
			response := httptest.NewRecorder()
			c := e.NewContext(request, response)
			c.SetPath("/api/v1/jobs/:jobId/images.zip")
			c.SetParamNames("jobId")
			c.SetParamValues(handlerExportJobID)
			c.Set(middleware.ContextKeyTenantID, handlerExportTenantID)

			require.NoError(t, h.ExportZip(c))
			require.Equal(t, http.StatusOK, response.Code)
			reader, err := zip.NewReader(
				bytes.NewReader(response.Body.Bytes()),
				int64(response.Body.Len()),
			)
			require.NoError(t, err)
			require.Len(t, reader.File, 1)
			require.Equal(t, test.wantPath, reader.File[0].Name)
		})
	}
}
