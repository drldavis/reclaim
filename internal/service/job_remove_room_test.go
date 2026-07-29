package service

import (
	"context"
	"errors"
	"testing"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type removeRoomFakeStore struct {
	job               *store.Job
	removeRoomError   error
	objectKeys        []string
	deleteImagesError error
	deleteImagesArgs  *store.DeleteImagesByRoomParams
}

func (*removeRoomFakeStore) ListJobsByTenant(context.Context, *store.ListJobsByTenantParams) ([]*store.Job, error) {
	panic("unexpected ListJobsByTenant")
}

func (*removeRoomFakeStore) InsertJob(context.Context, *store.InsertJobParams) (*store.Job, error) {
	panic("unexpected InsertJob")
}

func (*removeRoomFakeStore) GetJob(context.Context, *store.GetJobParams) (*store.Job, error) {
	panic("unexpected GetJob")
}

func (*removeRoomFakeStore) UpdateJobStatus(context.Context, *store.UpdateJobStatusParams) (*store.Job, error) {
	panic("unexpected UpdateJobStatus")
}

func (*removeRoomFakeStore) UpdateJobFields(context.Context, *store.UpdateJobFieldsParams) (*store.Job, error) {
	panic("unexpected UpdateJobFields")
}

func (*removeRoomFakeStore) AppendRoom(context.Context, *store.AppendRoomParams) (*store.Job, error) {
	panic("unexpected AppendRoom")
}

func (f *removeRoomFakeStore) RemoveRoom(context.Context, *store.RemoveRoomParams) (*store.Job, error) {
	if f.removeRoomError != nil {
		return nil, f.removeRoomError
	}
	return f.job, nil
}

func (*removeRoomFakeStore) DeleteJob(context.Context, *store.DeleteJobParams) (int64, error) {
	panic("unexpected DeleteJob")
}

func (f *removeRoomFakeStore) DeleteImagesByRoom(_ context.Context, arg *store.DeleteImagesByRoomParams) ([]string, error) {
	f.deleteImagesArgs = arg
	if f.deleteImagesError != nil {
		return nil, f.deleteImagesError
	}
	return f.objectKeys, nil
}

type removeRoomFakeObjects struct {
	deleted []string
	errors  map[string]error
}

func (f *removeRoomFakeObjects) Delete(_ context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	return f.errors[key]
}

func TestRemoveRoomDeletesImageRowsThenObjects(t *testing.T) {
	fakeStore := newRemoveRoomFakeStore()
	fakeStore.objectKeys = []string{"images/one.jpg", "images/two.png"}
	objects := &removeRoomFakeObjects{}
	svc := NewJobService(fakeStore, objects)

	job, err := svc.RemoveRoom(
		context.Background(), exportJobID, exportTenantID, "room-1",
	)

	require.NoError(t, err)
	assert.Same(t, fakeStore.job, job)
	require.NotNil(t, fakeStore.deleteImagesArgs)
	assert.Equal(t, "room-1", fakeStore.deleteImagesArgs.RoomID)
	assert.Equal(t, fakeStore.job.ID, fakeStore.deleteImagesArgs.JobID)
	assert.Equal(t, fakeStore.job.TenantID, fakeStore.deleteImagesArgs.TenantID)
	assert.Equal(t, fakeStore.objectKeys, objects.deleted)
}

func TestRemoveRoomKeepsImagesWhenRoomRemovalFails(t *testing.T) {
	fakeStore := newRemoveRoomFakeStore()
	fakeStore.removeRoomError = pgx.ErrNoRows
	objects := &removeRoomFakeObjects{}
	svc := NewJobService(fakeStore, objects)

	job, err := svc.RemoveRoom(
		context.Background(), exportJobID, exportTenantID, "room-1",
	)

	require.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, job)
	assert.Nil(t, fakeStore.deleteImagesArgs)
	assert.Empty(t, objects.deleted)
}

func TestRemoveRoomContinuesAfterObjectDeleteFailure(t *testing.T) {
	fakeStore := newRemoveRoomFakeStore()
	fakeStore.objectKeys = []string{"images/one.jpg", "images/two.png"}
	objects := &removeRoomFakeObjects{
		errors: map[string]error{"images/one.jpg": errors.New("delete failed")},
	}
	svc := NewJobService(fakeStore, objects)

	job, err := svc.RemoveRoom(
		context.Background(), exportJobID, exportTenantID, "room-1",
	)

	require.NoError(t, err)
	assert.Same(t, fakeStore.job, job)
	assert.Equal(t, fakeStore.objectKeys, objects.deleted)
}

func TestRemoveRoomKeepsSuccessfulRoomRemovalWhenImageRowDeleteFails(t *testing.T) {
	fakeStore := newRemoveRoomFakeStore()
	fakeStore.deleteImagesError = errors.New("delete rows failed")
	objects := &removeRoomFakeObjects{}
	svc := NewJobService(fakeStore, objects)

	job, err := svc.RemoveRoom(
		context.Background(), exportJobID, exportTenantID, "room-1",
	)

	require.NoError(t, err)
	assert.Same(t, fakeStore.job, job)
	assert.NotNil(t, fakeStore.deleteImagesArgs)
	assert.Empty(t, objects.deleted)
}

func newRemoveRoomFakeStore() *removeRoomFakeStore {
	jobID := uuid.MustParse(exportJobID)
	tenantID := uuid.MustParse(exportTenantID)
	return &removeRoomFakeStore{
		job: &store.Job{
			ID:       pgtype.UUID{Bytes: jobID, Valid: true},
			TenantID: pgtype.UUID{Bytes: tenantID, Valid: true},
		},
	}
}
