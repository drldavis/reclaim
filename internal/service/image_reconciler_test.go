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

type fakeImageReconcilerQueries struct {
	images         []*store.Image
	listErr        error
	listParams     *store.ListStalePendingImagesParams
	completeErr    error
	completeCalls  int
	deleteRows     int64
	deleteErr      error
	deleteRowCalls int
	rowRemoved     bool
}

func (f *fakeImageReconcilerQueries) ListStalePendingImages(_ context.Context, params *store.ListStalePendingImagesParams) ([]*store.Image, error) {
	f.listParams = params
	return f.images, f.listErr
}

func (f *fakeImageReconcilerQueries) CompleteImage(_ context.Context, _ *store.CompleteImageParams) (*store.Image, error) {
	f.completeCalls++
	if f.completeErr != nil {
		return nil, f.completeErr
	}
	return f.images[0], nil
}

func (f *fakeImageReconcilerQueries) DeletePendingImage(_ context.Context, _ *store.DeletePendingImageParams) (int64, error) {
	f.deleteRowCalls++
	if f.deleteErr == nil && f.deleteRows == 1 {
		f.rowRemoved = true
	}
	return f.deleteRows, f.deleteErr
}

type fakeHeadResult struct {
	metadata *objectstore.ObjectMetadata
	err      error
}

type fakeImageReconcilerObjects struct {
	heads       []fakeHeadResult
	headCalls   int
	deleteErr   error
	deleteCalls int
	copyErr     error
	copyCalls   int
}

func (f *fakeImageReconcilerObjects) Copy(context.Context, string, string) error {
	f.copyCalls++
	return f.copyErr
}

func (f *fakeImageReconcilerObjects) Head(context.Context, string) (*objectstore.ObjectMetadata, error) {
	call := f.headCalls
	f.headCalls++
	if call >= len(f.heads) {
		return nil, errors.New("unexpected head call")
	}
	return f.heads[call].metadata, f.heads[call].err
}

func (f *fakeImageReconcilerObjects) Delete(context.Context, string) error {
	f.deleteCalls++
	return f.deleteErr
}

func TestImageReconcilerRun(t *testing.T) {
	matching := &objectstore.ObjectMetadata{ContentType: "image/jpeg", ContentLength: 123}
	invalid := &objectstore.ObjectMetadata{ContentType: "image/png", ContentLength: 123}
	missing := fakeHeadResult{err: objectstore.ErrObjectNotFound}

	tests := []struct {
		name              string
		heads             []fakeHeadResult
		completeErr       error
		deleteRows        int64
		objectDeleteErr   error
		want              ImageReconcileStats
		wantCompleteCalls int
		wantDeleteObjects int
		wantDeleteRows    int
	}{
		{
			name:              "recovers matching object",
			heads:             []fakeHeadResult{{metadata: matching}},
			want:              ImageReconcileStats{Examined: 1, Recovered: 1},
			wantCompleteCalls: 1,
			wantDeleteObjects: 1,
		},
		{
			name:           "removes row when object is missing",
			heads:          []fakeHeadResult{missing},
			deleteRows:     1,
			want:           ImageReconcileStats{Examined: 1, Removed: 1},
			wantDeleteRows: 1,
		},
		{
			name:              "deletes invalid object before pending row",
			heads:             []fakeHeadResult{{metadata: invalid}},
			deleteRows:        1,
			want:              ImageReconcileStats{Examined: 1, Removed: 1},
			wantDeleteObjects: 1,
			wantDeleteRows:    1,
		},
		{
			name:              "retains row when invalid object deletion fails",
			heads:             []fakeHeadResult{{metadata: invalid}},
			objectDeleteErr:   errors.New("r2 unavailable"),
			want:              ImageReconcileStats{Examined: 1, Failed: 1},
			wantDeleteObjects: 1,
		},
		{
			name:  "defers transient head failure",
			heads: []fakeHeadResult{{err: errors.New("r2 unavailable")}},
			want:  ImageReconcileStats{Examined: 1, Deferred: 1},
		},
		{
			name:              "defers when another actor completes first",
			heads:             []fakeHeadResult{{metadata: matching}},
			completeErr:       pgx.ErrNoRows,
			want:              ImageReconcileStats{Examined: 1, Deferred: 1},
			wantCompleteCalls: 1,
		},
		{
			name:           "defers when another actor removes row first",
			heads:          []fakeHeadResult{missing},
			want:           ImageReconcileStats{Examined: 1, Deferred: 1},
			wantDeleteRows: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeImageReconcilerQueries{
				images:      []*store.Image{pendingImageFixture()},
				completeErr: tt.completeErr,
				deleteRows:  tt.deleteRows,
			}
			objects := &fakeImageReconcilerObjects{heads: tt.heads, deleteErr: tt.objectDeleteErr}
			reconciler := &ImageReconciler{store: queries, objects: objects, now: time.Now}

			got := reconciler.Run(context.Background())

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantCompleteCalls, queries.completeCalls)
			assert.Equal(t, tt.wantDeleteObjects, objects.deleteCalls)
			assert.Equal(t, tt.wantDeleteRows, queries.deleteRowCalls)
		})
	}
}

func TestImageReconcilerRunUsesOldestHundredCutoff(t *testing.T) {
	now := time.Date(2026, time.July, 17, 12, 0, 0, 0, time.UTC)
	queries := &fakeImageReconcilerQueries{}
	reconciler := &ImageReconciler{
		store:   queries,
		objects: &fakeImageReconcilerObjects{},
		now:     func() time.Time { return now },
	}

	stats := reconciler.Run(context.Background())

	require.NotNil(t, queries.listParams)
	assert.Equal(t, pendingImageBatchLimit, queries.listParams.Limit)
	assert.Equal(t, now.Add(-maxPendingImageAge), queries.listParams.CreatedAt.Time)
	assert.Equal(t, ImageReconcileStats{}, stats)
}

func TestImageReconcilerTransientDatabaseFailuresRetainWork(t *testing.T) {
	matching := &objectstore.ObjectMetadata{ContentType: "image/jpeg", ContentLength: 123}
	missing := fakeHeadResult{err: objectstore.ErrObjectNotFound}
	transient := errors.New("database temporarily unavailable")

	tests := []struct {
		name               string
		configure          func(*fakeImageReconcilerQueries)
		heads              []fakeHeadResult
		want               ImageReconcileStats
		wantHeadCalls      int
		wantDeleteRowCalls int
	}{
		{
			name: "list failure leaves every row untouched",
			configure: func(q *fakeImageReconcilerQueries) {
				q.listErr = transient
			},
			want: ImageReconcileStats{Failed: 1},
		},
		{
			name: "completion failure leaves row for retry",
			configure: func(q *fakeImageReconcilerQueries) {
				q.completeErr = transient
			},
			heads:         []fakeHeadResult{{metadata: matching}},
			want:          ImageReconcileStats{Examined: 1, Failed: 1},
			wantHeadCalls: 1,
		},
		{
			name: "row deletion failure leaves missing row for retry",
			configure: func(q *fakeImageReconcilerQueries) {
				q.deleteErr = transient
			},
			heads:              []fakeHeadResult{missing},
			want:               ImageReconcileStats{Examined: 1, Failed: 1},
			wantHeadCalls:      1,
			wantDeleteRowCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeImageReconcilerQueries{images: []*store.Image{pendingImageFixture()}}
			tt.configure(queries)
			objects := &fakeImageReconcilerObjects{heads: tt.heads}
			reconciler := &ImageReconciler{store: queries, objects: objects, now: time.Now}

			stats := reconciler.Run(context.Background())

			assert.Equal(t, tt.want, stats)
			assert.Equal(t, tt.wantHeadCalls, objects.headCalls)
			assert.Equal(t, tt.wantDeleteRowCalls, queries.deleteRowCalls)
			assert.False(t, queries.rowRemoved, "a transient database failure must leave the row for retry")
		})
	}
}

func pendingImageFixture() *store.Image {
	imageID := uuid.MustParse("10000000-0000-0000-0000-000000000001")
	tenantID := uuid.MustParse("20000000-0000-0000-0000-000000000002")
	jobID := uuid.MustParse("30000000-0000-0000-0000-000000000003")
	return &store.Image{
		ID:           pgtype.UUID{Bytes: imageID, Valid: true},
		TenantID:     pgtype.UUID{Bytes: tenantID, Valid: true},
		JobID:        pgtype.UUID{Bytes: jobID, Valid: true},
		ObjectKey:    "images/tenant/job/image.jpg",
		ContentType:  "image/jpeg",
		UploadStatus: "PENDING",
		ExpectedSize: pgtype.Int8{Int64: 123, Valid: true},
	}
}
