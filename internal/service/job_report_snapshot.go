package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/drldavis/reclaim/internal/objectstore"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5"
)

// jobReportSnapshotPool begins database transactions (satisfied by
// *pgxpool.Pool).
type jobReportSnapshotPool interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

// JobReportSnapshotComposer composes Job Reports from one consistent
// request-start database snapshot: the job, line items, completed photos, and
// humidity readings are all read inside a single repeatable-read
// transaction, so a concurrent write cannot tear one report's inputs. The
// transaction is released as soon as the composition is built — rendering,
// uploading, and publishing happen outside it.
type JobReportSnapshotComposer struct {
	pool   jobReportSnapshotPool
	images JobReportImageSource
	clock  func() time.Time
}

// NewJobReportSnapshotComposer creates a JobReportSnapshotComposer.
func NewJobReportSnapshotComposer(pool jobReportSnapshotPool, images JobReportImageSource, clock func() time.Time) *JobReportSnapshotComposer {
	return &JobReportSnapshotComposer{pool: pool, images: images, clock: clock}
}

// Compose builds the report snapshot for one job inside a consistent read
// transaction.
func (c *JobReportSnapshotComposer) Compose(
	ctx context.Context,
	jobID, tenantID, timeZone string,
) (*JobReportComposition, error) {
	tx, err := c.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return nil, fmt.Errorf("begin job report snapshot for job %s: %w", jobID, err)
	}
	// The transaction only reads; rolling back — success or failure — is what
	// releases the snapshot.
	defer func() { _ = tx.Rollback(ctx) }()

	composition, err := NewJobReportService(store.New(tx), c.clock).Compose(ctx, jobID, tenantID, timeZone)
	if err != nil {
		return nil, err
	}
	if composition.Photos == nil {
		return composition, nil
	}

	// The image rows remain share-locked until every selected object has been
	// copied into memory. A concurrent delete therefore cannot remove bytes
	// after the database snapshot selected them but before the PDF embeds them.
	for groupIndex := range composition.Photos.Groups {
		for photoIndex := range composition.Photos.Groups[groupIndex].Photos {
			photo := &composition.Photos.Groups[groupIndex].Photos[photoIndex]
			body, getErr := c.images.Get(ctx, photo.ObjectKey)
			if getErr != nil {
				if errors.Is(getErr, objectstore.ErrObjectNotFound) {
					return nil, fmt.Errorf("photo %s not found: %w", photo.ObjectKey, ErrNotFound)
				}
				return nil, fmt.Errorf("get photo %s for snapshot: %w", photo.ObjectKey, getErr)
			}
			photo.SnapshotBytes, err = io.ReadAll(body)
			closeErr := body.Close()
			if err != nil {
				return nil, fmt.Errorf("read photo %s for snapshot: %w", photo.ObjectKey, err)
			}
			if closeErr != nil {
				return nil, fmt.Errorf("close photo %s for snapshot: %w", photo.ObjectKey, closeErr)
			}
		}
	}
	return composition, nil
}
