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
	honorListLimit bool
	claimErr       error
	claimParams    *store.ClaimPendingImageParams
	claimCalls     int
	claimedIDs     []pgtype.UUID
	claimed        bool
	completeErr    error
	completeCalls  int
	deleteRows     int64
	deleteErr      error
	deleteRowCalls int
	rowRemoved     bool
	releaseErr     error
	releaseCalls   int
}

func (f *fakeImageReconcilerQueries) ListStalePendingImages(_ context.Context, params *store.ListStalePendingImagesParams) ([]*store.Image, error) {
	f.listParams = params
	if f.honorListLimit && len(f.images) > int(params.Limit) {
		return f.images[:params.Limit], f.listErr
	}
	return f.images, f.listErr
}

func (f *fakeImageReconcilerQueries) ClaimPendingImage(_ context.Context, params *store.ClaimPendingImageParams) (*store.Image, error) {
	f.claimCalls++
	f.claimParams = params
	f.claimedIDs = append(f.claimedIDs, params.ID)
	if f.claimErr != nil {
		return nil, f.claimErr
	}
	f.claimed = true
	var source *store.Image
	for _, candidate := range f.images {
		if candidate.ID.Bytes == params.ID.Bytes {
			source = candidate
			break
		}
	}
	if source == nil {
		return nil, pgx.ErrNoRows
	}
	img := *source
	img.ReconcileToken = params.Token
	img.ReconcileStartedAt = params.ClaimedAt
	return &img, nil
}

func (f *fakeImageReconcilerQueries) CompleteClaimedPendingImage(_ context.Context, _ *store.CompleteClaimedPendingImageParams) (*store.Image, error) {
	f.completeCalls++
	if f.completeErr != nil {
		return nil, f.completeErr
	}
	f.claimed = false
	return f.images[0], nil
}

func (f *fakeImageReconcilerQueries) DeleteClaimedPendingImage(_ context.Context, _ *store.DeleteClaimedPendingImageParams) (int64, error) {
	f.deleteRowCalls++
	if f.deleteErr == nil && f.deleteRows == 1 {
		f.claimed = false
		f.rowRemoved = true
	}
	return f.deleteRows, f.deleteErr
}

func (f *fakeImageReconcilerQueries) ReleasePendingImageClaim(_ context.Context, _ *store.ReleasePendingImageClaimParams) (int64, error) {
	f.releaseCalls++
	if f.releaseErr == nil {
		f.claimed = false
	}
	return 1, f.releaseErr
}

// attemptConfirm models CompletePendingImage's reconcile_token IS NULL guard.
func (f *fakeImageReconcilerQueries) attemptConfirm() bool {
	return !f.claimed
}

type fakeHeadResult struct {
	metadata *objectstore.ObjectMetadata
	err      error
}

type fakeImageReconcilerObjects struct {
	heads       []fakeHeadResult
	headCalls   int
	onHead      func(call int)
	deleteErr   error
	deleteCalls int
}

func (f *fakeImageReconcilerObjects) Head(context.Context, string) (*objectstore.ObjectMetadata, error) {
	call := f.headCalls
	f.headCalls++
	if f.onHead != nil {
		f.onHead(call)
	}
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
	matching := &objectstore.ObjectMetadata{ContentType: "image/jpeg", ContentLength: 123, ETag: `"match"`}
	invalid := &objectstore.ObjectMetadata{ContentType: "image/png", ContentLength: 123, ETag: `"invalid"`}
	missing := fakeHeadResult{err: objectstore.ErrObjectNotFound}

	tests := []struct {
		name              string
		heads             []fakeHeadResult
		completeErr       error
		deleteRows        int64
		deleteErr         error
		objectDeleteErr   error
		want              ImageReconcileStats
		wantCompleteCalls int
		wantDeleteObjects int
		wantDeleteRows    int
		wantReleaseCalls  int
	}{
		{
			name:              "recovers stable matching object",
			heads:             []fakeHeadResult{{metadata: matching}, {metadata: matching}},
			want:              ImageReconcileStats{Examined: 1, Recovered: 1},
			wantCompleteCalls: 1,
		},
		{
			name:           "removes row after object is missing twice",
			heads:          []fakeHeadResult{missing, missing},
			deleteRows:     1,
			want:           ImageReconcileStats{Examined: 1, Removed: 1},
			wantDeleteRows: 1,
		},
		{
			name:              "deletes stable invalid object before claimed row",
			heads:             []fakeHeadResult{{metadata: invalid}, {metadata: invalid}},
			deleteRows:        1,
			want:              ImageReconcileStats{Examined: 1, Removed: 1},
			wantDeleteObjects: 1,
			wantDeleteRows:    1,
		},
		{
			name:              "retains row and releases claim when invalid object deletion fails",
			heads:             []fakeHeadResult{{metadata: invalid}, {metadata: invalid}},
			objectDeleteErr:   errors.New("r2 unavailable"),
			want:              ImageReconcileStats{Examined: 1, Failed: 1},
			wantDeleteObjects: 1,
			wantReleaseCalls:  1,
		},
		{
			name:             "defers transient head failure and releases claim",
			heads:            []fakeHeadResult{{err: errors.New("r2 unavailable")}},
			want:             ImageReconcileStats{Examined: 1, Deferred: 1},
			wantReleaseCalls: 1,
		},
		{
			name:              "treats conditional claimed completion miss as a race",
			heads:             []fakeHeadResult{{metadata: matching}, {metadata: matching}},
			completeErr:       pgx.ErrNoRows,
			want:              ImageReconcileStats{Examined: 1, Deferred: 1},
			wantCompleteCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := pendingImageFixture()
			queries := &fakeImageReconcilerQueries{
				images:      []*store.Image{img},
				completeErr: tt.completeErr,
				deleteRows:  tt.deleteRows,
				deleteErr:   tt.deleteErr,
			}
			objects := &fakeImageReconcilerObjects{heads: tt.heads, deleteErr: tt.objectDeleteErr}
			reconciler := &ImageReconciler{q: queries, objects: objects, now: time.Now}

			got := reconciler.Run(context.Background())

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantCompleteCalls, queries.completeCalls)
			assert.Equal(t, tt.wantDeleteObjects, objects.deleteCalls)
			assert.Equal(t, tt.wantDeleteRows, queries.deleteRowCalls)
			assert.Equal(t, tt.wantReleaseCalls, queries.releaseCalls)
		})
	}
}

func TestImageReconcilerDoesNotDeleteObjectReplacedAfterHead(t *testing.T) {
	queries := &fakeImageReconcilerQueries{images: []*store.Image{pendingImageFixture()}}
	objects := &fakeImageReconcilerObjects{heads: []fakeHeadResult{
		{metadata: &objectstore.ObjectMetadata{ContentType: "image/png", ContentLength: 123, ETag: `"old-invalid"`}},
		{metadata: &objectstore.ObjectMetadata{ContentType: "image/jpeg", ContentLength: 123, ETag: `"new-matching"`}},
	}}
	reconciler := &ImageReconciler{q: queries, objects: objects, now: time.Now}

	stats := reconciler.Run(context.Background())

	assert.Equal(t, ImageReconcileStats{Examined: 1, Deferred: 1}, stats)
	assert.Zero(t, objects.deleteCalls, "the replacement object must not be deleted")
	assert.Equal(t, 1, queries.releaseCalls)
}

func TestImageReconcilerClaimBlocksConfirmInterleaving(t *testing.T) {
	queries := &fakeImageReconcilerQueries{images: []*store.Image{pendingImageFixture()}, deleteRows: 1}
	invalid := &objectstore.ObjectMetadata{ContentType: "image/png", ContentLength: 123, ETag: `"invalid"`}
	confirmSucceeded := true
	objects := &fakeImageReconcilerObjects{
		heads: []fakeHeadResult{{metadata: invalid}, {metadata: invalid}},
		onHead: func(call int) {
			if call == 1 {
				confirmSucceeded = queries.attemptConfirm()
			}
		},
	}
	reconciler := &ImageReconciler{q: queries, objects: objects, now: time.Now}

	stats := reconciler.Run(context.Background())

	assert.False(t, confirmSucceeded, "confirmation cannot complete while reconciliation owns the row")
	assert.Equal(t, ImageReconcileStats{Examined: 1, Removed: 1}, stats)
	assert.Equal(t, 1, objects.deleteCalls)
	assert.Equal(t, 1, queries.deleteRowCalls)
}

func TestImageReconcilerRunUsesOldestHundredCutoffAndClaimLease(t *testing.T) {
	now := time.Date(2026, time.July, 17, 12, 0, 0, 0, time.UTC)
	queries := &fakeImageReconcilerQueries{}
	reconciler := &ImageReconciler{
		q:       queries,
		objects: &fakeImageReconcilerObjects{},
		now:     func() time.Time { return now },
	}

	stats := reconciler.Run(context.Background())

	require.NotNil(t, queries.listParams)
	assert.Equal(t, pendingImageBatchLimit, queries.listParams.Limit)
	assert.Equal(t, now.Add(-pendingImageAge), queries.listParams.CreatedAt.Time)
	assert.Equal(t, ImageReconcileStats{}, stats)

	queries.images = []*store.Image{pendingImageFixture()}
	queries.claimErr = pgx.ErrNoRows
	reconciler.Run(context.Background())
	require.NotNil(t, queries.claimParams)
	assert.Equal(t, now, queries.claimParams.ClaimedAt.Time)
	assert.Equal(t, now.Add(-pendingImageClaimLease), queries.claimParams.ExpiredBefore.Time)
}

func TestImageReconcilerTransientDatabaseFailuresRetainWork(t *testing.T) {
	matching := &objectstore.ObjectMetadata{ContentType: "image/jpeg", ContentLength: 123, ETag: `"match"`}
	missing := fakeHeadResult{err: objectstore.ErrObjectNotFound}
	transient := errors.New("database temporarily unavailable")

	tests := []struct {
		name               string
		configure          func(*fakeImageReconcilerQueries)
		heads              []fakeHeadResult
		want               ImageReconcileStats
		wantHeadCalls      int
		wantDeleteCalls    int
		wantDeleteRowCalls int
		wantReleaseCalls   int
		wantClaimed        bool
	}{
		{
			name: "list failure leaves every row untouched",
			configure: func(q *fakeImageReconcilerQueries) {
				q.listErr = transient
			},
			want:        ImageReconcileStats{Failed: 1},
			wantClaimed: false,
		},
		{
			name: "claim failure leaves row and object untouched",
			configure: func(q *fakeImageReconcilerQueries) {
				q.claimErr = transient
			},
			want:        ImageReconcileStats{Examined: 1, Failed: 1},
			wantClaimed: false,
		},
		{
			name: "completion failure releases claim for retry",
			configure: func(q *fakeImageReconcilerQueries) {
				q.completeErr = transient
			},
			heads:            []fakeHeadResult{{metadata: matching}, {metadata: matching}},
			want:             ImageReconcileStats{Examined: 1, Failed: 1},
			wantHeadCalls:    2,
			wantReleaseCalls: 1,
			wantClaimed:      false,
		},
		{
			name: "row deletion failure releases claim and retains missing row",
			configure: func(q *fakeImageReconcilerQueries) {
				q.deleteErr = transient
			},
			heads:              []fakeHeadResult{missing, missing},
			want:               ImageReconcileStats{Examined: 1, Failed: 1},
			wantHeadCalls:      2,
			wantDeleteRowCalls: 1,
			wantReleaseCalls:   1,
			wantClaimed:        false,
		},
		{
			name: "claim release failure retains leased row and object",
			configure: func(q *fakeImageReconcilerQueries) {
				q.releaseErr = transient
			},
			heads:            []fakeHeadResult{{err: errors.New("r2 temporarily unavailable")}},
			want:             ImageReconcileStats{Examined: 1, Failed: 1},
			wantHeadCalls:    1,
			wantReleaseCalls: 1,
			wantClaimed:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeImageReconcilerQueries{images: []*store.Image{pendingImageFixture()}}
			tt.configure(queries)
			objects := &fakeImageReconcilerObjects{heads: tt.heads}
			reconciler := &ImageReconciler{q: queries, objects: objects, now: time.Now}

			stats := reconciler.Run(context.Background())

			assert.Equal(t, tt.want, stats)
			assert.Equal(t, tt.wantHeadCalls, objects.headCalls)
			assert.Equal(t, tt.wantDeleteCalls, objects.deleteCalls)
			assert.Equal(t, tt.wantDeleteRowCalls, queries.deleteRowCalls)
			assert.Equal(t, tt.wantReleaseCalls, queries.releaseCalls)
			assert.Equal(t, tt.wantClaimed, queries.claimed)
			assert.False(t, queries.rowRemoved, "a transient database failure must leave the row for retry")
		})
	}
}

func TestImageReconcilerProcessesAtMostOldestHundredRows(t *testing.T) {
	baseTime := time.Date(2026, time.July, 15, 0, 0, 0, 0, time.UTC)
	images := make([]*store.Image, 101)
	for i := range images {
		img := pendingImageFixture()
		img.ID.Bytes[15] = byte(i + 1)
		img.CreatedAt = pgtype.Timestamptz{Time: baseTime.Add(time.Duration(i) * time.Minute), Valid: true}
		images[i] = img
	}
	queries := &fakeImageReconcilerQueries{images: images, honorListLimit: true}
	matching := &objectstore.ObjectMetadata{ContentType: "image/jpeg", ContentLength: 123, ETag: `"match"`}
	heads := make([]fakeHeadResult, 2*int(pendingImageBatchLimit))
	for i := range heads {
		heads[i] = fakeHeadResult{metadata: matching}
	}
	objects := &fakeImageReconcilerObjects{heads: heads}
	reconciler := &ImageReconciler{q: queries, objects: objects, now: time.Now}

	stats := reconciler.Run(context.Background())

	assert.Equal(t, ImageReconcileStats{Examined: 100, Recovered: 100}, stats)
	assert.Equal(t, 100, queries.claimCalls)
	assert.Equal(t, 100, queries.completeCalls)
	assert.Equal(t, 200, objects.headCalls)
	require.Len(t, queries.claimedIDs, 100)
	assert.Equal(t, images[0].ID.Bytes, queries.claimedIDs[0].Bytes)
	assert.Equal(t, images[99].ID.Bytes, queries.claimedIDs[99].Bytes)
	for _, claimedID := range queries.claimedIDs {
		assert.NotEqual(t, images[100].ID.Bytes, claimedID.Bytes, "newest row must remain for the next batch")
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
