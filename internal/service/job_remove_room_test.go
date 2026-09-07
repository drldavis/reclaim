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

const (
	removeRoomJobID    = "30000000-0000-0000-0000-000000000001"
	removeRoomTenantID = "10000000-0000-0000-0000-000000000001"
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

func (*removeRoomFakeStore) UpdateJobWaterCategory(context.Context, *store.UpdateJobWaterCategoryParams) (pgtype.Text, error) {
	panic("unexpected UpdateJobWaterCategory")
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

func (*removeRoomFakeStore) DeleteJob(context.Context, *store.DeleteJobParams) (pgtype.Text, error) {
	panic("unexpected DeleteJob")
}

func (f *removeRoomFakeStore) DeleteImagesByRoom(_ context.Context, arg *store.DeleteImagesByRoomParams) ([]string, error) {
	f.deleteImagesArgs = arg
	if f.deleteImagesError != nil {
		return nil, f.deleteImagesError
	}
	return f.objectKeys, nil
}

type recordingObjectDeleter struct {
	deletedKeys []string
	errorsByKey map[string]error
}

func (f *recordingObjectDeleter) Delete(_ context.Context, key string) error {
	f.deletedKeys = append(f.deletedKeys, key)
	return f.errorsByKey[key]
}

func newRemoveRoomFakeStore() *removeRoomFakeStore {
	jobID := uuid.MustParse(removeRoomJobID)
	tenantID := uuid.MustParse(removeRoomTenantID)
	return &removeRoomFakeStore{
		job: &store.Job{
			ID:       pgtype.UUID{Bytes: jobID, Valid: true},
			TenantID: pgtype.UUID{Bytes: tenantID, Valid: true},
		},
	}
}

func TestRemoveRoomDeletesImageRowsThenObjects(t *testing.T) {
	fakeStore := newRemoveRoomFakeStore()
	fakeStore.objectKeys = []string{"images/one.jpg", "images/two.png"}
	objectDeleter := &recordingObjectDeleter{}
	svc := NewJobService(fakeStore, objectDeleter)

	job, err := svc.RemoveRoom(
		context.Background(), removeRoomJobID, removeRoomTenantID, "room-1",
	)

	require.NoError(t, err)
	assert.Same(t, fakeStore.job, job)
	require.NotNil(t, fakeStore.deleteImagesArgs)
	assert.Equal(t, "room-1", fakeStore.deleteImagesArgs.RoomID)
	assert.Equal(t, fakeStore.job.ID, fakeStore.deleteImagesArgs.JobID)
	assert.Equal(t, fakeStore.job.TenantID, fakeStore.deleteImagesArgs.TenantID)
	assert.Equal(t, fakeStore.objectKeys, objectDeleter.deletedKeys)
}

func TestRemoveRoomKeepsImagesWhenRoomRemovalFails(t *testing.T) {
	fakeStore := newRemoveRoomFakeStore()
	fakeStore.removeRoomError = pgx.ErrNoRows
	objectDeleter := &recordingObjectDeleter{}
	svc := NewJobService(fakeStore, objectDeleter)

	job, err := svc.RemoveRoom(
		context.Background(), removeRoomJobID, removeRoomTenantID, "room-1",
	)

	require.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, job)
	assert.Nil(t, fakeStore.deleteImagesArgs)
	assert.Empty(t, objectDeleter.deletedKeys)
}

func TestRemoveRoomContinuesAfterObjectDeleteFailure(t *testing.T) {
	fakeStore := newRemoveRoomFakeStore()
	fakeStore.objectKeys = []string{"images/one.jpg", "images/two.png"}
	objectDeleter := &recordingObjectDeleter{
		errorsByKey: map[string]error{"images/one.jpg": errors.New("delete failed")},
	}
	svc := NewJobService(fakeStore, objectDeleter)

	job, err := svc.RemoveRoom(
		context.Background(), removeRoomJobID, removeRoomTenantID, "room-1",
	)

	require.NoError(t, err)
	assert.Same(t, fakeStore.job, job)
	assert.Equal(t, fakeStore.objectKeys, objectDeleter.deletedKeys)
}

func TestRemoveRoomKeepsSuccessfulRoomRemovalWhenImageRowDeleteFails(t *testing.T) {
	fakeStore := newRemoveRoomFakeStore()
	fakeStore.deleteImagesError = errors.New("delete rows failed")
	objectDeleter := &recordingObjectDeleter{}
	svc := NewJobService(fakeStore, objectDeleter)

	job, err := svc.RemoveRoom(
		context.Background(), removeRoomJobID, removeRoomTenantID, "room-1",
	)

	require.NoError(t, err)
	assert.Same(t, fakeStore.job, job)
	assert.NotNil(t, fakeStore.deleteImagesArgs)
	assert.Empty(t, objectDeleter.deletedKeys)
}
