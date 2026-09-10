package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type roomMoistureReadingsDB interface {
	DBTX
	Begin(context.Context) (pgx.Tx, error)
}

type RoomMoistureReadingsScope struct {
	RoomID   pgtype.UUID
	JobID    pgtype.UUID
	TenantID pgtype.UUID
}

// RoomMoistureReadingsStore owns tenant-scoped reads and locked document
// mutations for a Room's moisture-reading history. The transaction wrapper is
// necessary because generated Queries can execute statements but cannot begin a
// transaction. It also keeps transaction mechanics in the store while the
// service-supplied callback retains ownership of JSON domain rules.
type RoomMoistureReadingsStore struct {
	db roomMoistureReadingsDB
}

func NewRoomMoistureReadingsStore(db roomMoistureReadingsDB) *RoomMoistureReadingsStore {
	return &RoomMoistureReadingsStore{db: db}
}

func (s *RoomMoistureReadingsStore) Get(
	ctx context.Context,
	scope RoomMoistureReadingsScope,
) (json.RawMessage, error) {
	return New(s.db).GetRoomMoistureReadings(ctx, &GetRoomMoistureReadingsParams{
		RoomID: scope.RoomID, JobID: scope.JobID, TenantID: scope.TenantID,
	})
}

func (s *RoomMoistureReadingsStore) Mutate(
	ctx context.Context,
	scope RoomMoistureReadingsScope,
	mutation func(json.RawMessage) (json.RawMessage, bool, error),
) (json.RawMessage, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin room moisture readings mutation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	q := New(tx)
	current, err := q.LockRoomMoistureReadings(ctx, &LockRoomMoistureReadingsParams{
		RoomID: scope.RoomID, JobID: scope.JobID, TenantID: scope.TenantID,
	})
	if err != nil {
		return nil, err
	}

	next, changed, err := mutation(current)
	if err != nil {
		return nil, err
	}
	if changed {
		next, err = q.UpdateRoomMoistureReadings(ctx, &UpdateRoomMoistureReadingsParams{
			MoistureReadings: next,
			RoomID:           scope.RoomID,
			JobID:            scope.JobID,
			TenantID:         scope.TenantID,
		})
		if err != nil {
			return nil, fmt.Errorf("update room moisture readings: %w", err)
		}
	} else {
		next = current
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit room moisture readings mutation: %w", err)
	}
	return next, nil
}
