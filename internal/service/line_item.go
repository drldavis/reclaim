package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5"
)

type LineItemService struct {
	q *store.Queries
}

func NewLineItemService(q *store.Queries) *LineItemService {
	return &LineItemService{q: q}
}

func (s *LineItemService) ListLineItems(ctx context.Context, jobID, tenantID string) ([]*store.LineItem, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return []*store.LineItem{}, nil
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return []*store.LineItem{}, nil
	}
	items, err := s.q.ListLineItemsByJob(ctx, &store.ListLineItemsByJobParams{
		JobID:    jid,
		TenantID: tid,
	})
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []*store.LineItem{}
	}
	return items, nil
}

func (s *LineItemService) CreateLineItem(ctx context.Context, jobID, tenantID, itemName string, initialQuantities json.RawMessage) (*store.LineItem, error) {
	if itemName == "" {
		return nil, fmt.Errorf("%w: item_name is required", ErrValidation)
	}

	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, ErrNotFound
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, ErrNotFound
	}

	// Verify the job belongs to this tenant
	if _, err := s.q.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	quantities := initialQuantities
	if quantities == nil {
		quantities = json.RawMessage("{}")
	}

	return s.q.InsertLineItem(ctx, &store.InsertLineItemParams{
		JobID:      jid,
		ItemName:   itemName,
		Quantities: []byte(quantities),
	})
}

func (s *LineItemService) UpdateLineItemQuantities(ctx context.Context, lineItemID, tenantID string, patch json.RawMessage) (*store.LineItem, error) {
	lid, err := parseUUID(lineItemID)
	if err != nil {
		return nil, ErrNotFound
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, ErrNotFound
	}

	if _, err := s.q.GetLineItem(ctx, &store.GetLineItemParams{ID: lid, TenantID: tid}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return s.q.UpdateLineItemQuantities(ctx, &store.UpdateLineItemQuantitiesParams{
		ID:      lid,
		Column2: []byte(patch),
	})
}

func (s *LineItemService) DeleteLineItem(ctx context.Context, lineItemID, tenantID string) error {
	lid, err := parseUUID(lineItemID)
	if err != nil {
		return ErrNotFound
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return ErrNotFound
	}

	if _, err := s.q.GetLineItem(ctx, &store.GetLineItemParams{ID: lid, TenantID: tid}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	return s.q.DeleteLineItem(ctx, lid)
}
