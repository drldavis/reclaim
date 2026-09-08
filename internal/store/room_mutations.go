package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type roomMutationPool interface {
	Begin(context.Context) (pgx.Tx, error)
}

// RoomMutationStore owns the transactions that coordinate room rows with
// line-item cleanup and image-object cleanup.
type RoomMutationStore struct {
	pool roomMutationPool
}

func NewRoomMutationStore(pool roomMutationPool) *RoomMutationStore {
	return &RoomMutationStore{pool: pool}
}

func (s *RoomMutationStore) CreateRoom(ctx context.Context, jobID, tenantID pgtype.UUID, name string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin room creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	q := New(tx)
	if _, err := q.LockJobForRoomMutation(ctx, &LockJobForRoomMutationParams{ID: jobID, TenantID: tenantID}); err != nil {
		return err
	}
	if _, err := q.InsertRoomAtEnd(ctx, &InsertRoomAtEndParams{JobID: jobID, Name: name}); err != nil {
		return fmt.Errorf("insert room: %w", err)
	}
	if err := q.TouchJob(ctx, &TouchJobParams{ID: jobID, TenantID: tenantID}); err != nil {
		return fmt.Errorf("touch job after room creation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit room creation: %w", err)
	}
	return nil
}

func (s *RoomMutationStore) DeleteRoom(ctx context.Context, jobID, tenantID, roomID pgtype.UUID) ([]string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin room deletion: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	q := New(tx)
	if _, err := q.LockRoomForDeletion(ctx, &LockRoomForDeletionParams{
		ID: roomID, JobID: jobID, TenantID: tenantID,
	}); err != nil {
		return nil, err
	}
	keys, err := q.ListImageObjectKeysByRoom(ctx, &ListImageObjectKeysByRoomParams{
		JobID: jobID, TenantID: tenantID, RoomID: roomID,
	})
	if err != nil {
		return nil, fmt.Errorf("list room image objects: %w", err)
	}
	roomKey := roomID.String()
	if err := q.RemoveLineItemRoomValue(ctx, &RemoveLineItemRoomValueParams{JobID: jobID, RoomID: roomKey}); err != nil {
		return nil, fmt.Errorf("remove room line-item values: %w", err)
	}
	if err := q.DeleteEmptyLineItemsByJob(ctx, jobID); err != nil {
		return nil, fmt.Errorf("delete empty line items: %w", err)
	}
	if err := q.DeleteRoom(ctx, &DeleteRoomParams{ID: roomID, JobID: jobID}); err != nil {
		return nil, fmt.Errorf("delete room: %w", err)
	}
	if err := q.TouchJob(ctx, &TouchJobParams{ID: jobID, TenantID: tenantID}); err != nil {
		return nil, fmt.Errorf("touch job after room deletion: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit room deletion: %w", err)
	}
	return keys, nil
}
