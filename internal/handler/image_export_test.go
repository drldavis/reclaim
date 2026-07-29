package handler

import (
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
			{RoomID: "room", ObjectKey: "one.jpg", ContentType: "image/jpeg"},
			{RoomID: "room", ObjectKey: "two.jpg", ContentType: "image/jpeg"},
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
