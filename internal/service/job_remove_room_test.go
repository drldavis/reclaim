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
	removeRoomID       = "33333333-3333-3333-3333-333333333331"
)

type removeRoomFakeStore struct {
	job *store.Job
}

func (*removeRoomFakeStore) ListJobsByTenant(context.Context, *store.ListJobsByTenantParams) ([]*store.Job, error) {
	panic("unexpected ListJobsByTenant")
}
func (*removeRoomFakeStore) InsertJob(context.Context, *store.InsertJobParams) (*store.Job, error) {
	panic("unexpected InsertJob")
}
func (f *removeRoomFakeStore) GetJob(context.Context, *store.GetJobParams) (*store.Job, error) {
	return f.job, nil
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
func (*removeRoomFakeStore) DeleteJob(context.Context, *store.DeleteJobParams) (pgtype.Text, error) {
	panic("unexpected DeleteJob")
}

func (*removeRoomFakeStore) ListRoomsByJob(context.Context, *store.ListRoomsByJobParams) ([]*store.ListRoomsByJobRow, error) {
	return nil, nil
}

func (*removeRoomFakeStore) ListRoomsByJobs(context.Context, *store.ListRoomsByJobsParams) ([]*store.ListRoomsByJobsRow, error) {
	panic("unexpected ListRoomsByJobs")
}

type removeRoomFakeMutator struct {
	objectKeys []string
	err        error
	jobID      pgtype.UUID
	roomID     pgtype.UUID
}

func (f *removeRoomFakeMutator) CreateRoom(context.Context, pgtype.UUID, pgtype.UUID, string) error {
	panic("unexpected CreateRoom")
}

func (f *removeRoomFakeMutator) DeleteRoom(_ context.Context, jobID, _ pgtype.UUID, roomID pgtype.UUID) ([]string, error) {
	f.jobID = jobID
	f.roomID = roomID
	return f.objectKeys, f.err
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
	return &removeRoomFakeStore{job: &store.Job{
		ID: pgtype.UUID{Bytes: jobID, Valid: true}, TenantID: pgtype.UUID{Bytes: tenantID, Valid: true},
	}}
}

func newRemoveRoomService(mutator *removeRoomFakeMutator, objects JobObjectStore) *JobService {
	return NewJobService(newRemoveRoomFakeStore(), mutator, objects)
}

func TestRemoveRoomDeletesRelationalRowsThenObjects(t *testing.T) {
	mutator := &removeRoomFakeMutator{objectKeys: []string{"images/one.jpg", "images/two.png"}}
	objectDeleter := &recordingObjectDeleter{}
	svc := newRemoveRoomService(mutator, objectDeleter)

	job, err := svc.RemoveRoom(context.Background(), removeRoomJobID, removeRoomTenantID, removeRoomID)

	require.NoError(t, err)
	assert.Equal(t, removeRoomJobID, uuid.UUID(mutator.jobID.Bytes).String())
	assert.Equal(t, removeRoomID, uuid.UUID(mutator.roomID.Bytes).String())
	assert.Equal(t, mutator.objectKeys, objectDeleter.deletedKeys)
	assert.NotNil(t, job)
	assert.Empty(t, job.Rooms)
}

func TestRemoveRoomReturnsNotFoundWhenMutationFails(t *testing.T) {
	mutator := &removeRoomFakeMutator{err: pgx.ErrNoRows}
	objectDeleter := &recordingObjectDeleter{}
	svc := newRemoveRoomService(mutator, objectDeleter)

	job, err := svc.RemoveRoom(context.Background(), removeRoomJobID, removeRoomTenantID, removeRoomID)

	require.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, job)
	assert.Empty(t, objectDeleter.deletedKeys)
}

func TestRemoveRoomContinuesAfterObjectDeleteFailure(t *testing.T) {
	mutator := &removeRoomFakeMutator{objectKeys: []string{"images/one.jpg", "images/two.png"}}
	objectDeleter := &recordingObjectDeleter{errorsByKey: map[string]error{"images/one.jpg": errors.New("delete failed")}}
	svc := newRemoveRoomService(mutator, objectDeleter)

	job, err := svc.RemoveRoom(context.Background(), removeRoomJobID, removeRoomTenantID, removeRoomID)

	require.NoError(t, err)
	assert.NotNil(t, job)
	assert.Empty(t, job.Rooms)
	assert.Equal(t, mutator.objectKeys, objectDeleter.deletedKeys)
}
