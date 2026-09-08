package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type LineItemService struct {
	q *store.Queries
}

type LineItemValue struct {
	Count      string            `json:"count"`
	Booleans   map[string]bool   `json:"booleans"`
	Selections map[string]string `json:"selections"`
}

func NewLineItemService(q *store.Queries) *LineItemService {
	return &LineItemService{q: q}
}

func (s *LineItemService) ListLineItems(ctx context.Context, jobID, tenantID string) ([]*store.LineItem, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	items, err := s.q.ListLineItemsByJob(ctx, &store.ListLineItemsByJobParams{
		JobID:    jid,
		TenantID: tid,
	})
	if err != nil {
		return nil, fmt.Errorf("list line items for job %s: %w", jobID, err)
	}
	if items == nil {
		items = []*store.LineItem{}
	}
	return items, nil
}

func (s *LineItemService) CreateLineItem(ctx context.Context, jobID, tenantID, itemName string, initialValues json.RawMessage) (*store.LineItem, error) {
	if itemName == "" {
		return nil, fmt.Errorf("%w: item_name is required", ErrValidation)
	}

	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}

	// Verify the job belongs to this tenant
	if _, err := s.q.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("verify job %s: %w", jobID, err)
	}

	values := initialValues
	if values == nil {
		values = json.RawMessage("{}")
	}
	if err := s.validateRoomKeys(ctx, jid, tid, values); err != nil {
		return nil, err
	}

	item, err := s.q.InsertLineItem(ctx, &store.InsertLineItemParams{
		JobID:    jid,
		ItemName: itemName,
		ItemData: []byte(values),
	})
	if err != nil {
		// line_items has a unique index on (job_id, item_name): one row per item
		// per job, with per-room values as keys inside item_data. A duplicate
		// insert is a client mistake, not a server fault, so report it as a
		// conflict rather than letting it surface as a 500.
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("line item %q already exists for job %s: %w", itemName, jobID, ErrConflict)
		}
		return nil, fmt.Errorf("insert line item for job %s: %w", jobID, err)
	}
	return item, nil
}

func (s *LineItemService) UpdateLineItemValue(ctx context.Context, lineItemID, tenantID, roomID string, value LineItemValue) (*store.LineItem, error) {
	lid, err := parseUUID(lineItemID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid lineItemID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}

	encodedValue, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode line item %s value: %w", lineItemID, err)
	}

	var item *store.LineItem
	if roomID == jobLevelKey {
		if _, err := s.q.GetLineItem(ctx, &store.GetLineItemParams{ID: lid, TenantID: tid}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("line item %s: %w", lineItemID, ErrNotFound)
			}
			return nil, fmt.Errorf("verify line item %s: %w", lineItemID, err)
		}
		item, err = s.q.UpdateLineItemValue(ctx, &store.UpdateLineItemValueParams{
			ID: lid, RoomID: roomID, Value: encodedValue,
		})
	} else {
		rid, parseErr := parseUUID(roomID)
		if parseErr != nil {
			return nil, fmt.Errorf("%w: invalid roomID", ErrNotFound)
		}
		item, err = s.q.UpdateLineItemRoomValue(ctx, &store.UpdateLineItemRoomValueParams{
			RoomID: rid.String(), Value: encodedValue, ID: lid, TenantID: tid,
		})
	}
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("line item %s for room %s: %w", lineItemID, roomID, ErrNotFound)
		}
		return nil, fmt.Errorf("update line item %s values: %w", lineItemID, err)
	}
	return item, nil
}

func (s *LineItemService) validateRoomKeys(ctx context.Context, jobID, tenantID pgtype.UUID, values json.RawMessage) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(values, &raw); err != nil {
		return fmt.Errorf("%w: item_data must be an object", ErrValidation)
	}
	rooms, err := s.q.ListRoomsByJob(ctx, &store.ListRoomsByJobParams{JobID: jobID, TenantID: tenantID})
	if err != nil {
		return fmt.Errorf("validate line item rooms: %w", err)
	}
	known := make(map[string]struct{}, len(rooms))
	for _, room := range rooms {
		known[room.ID.String()] = struct{}{}
	}
	for key := range raw {
		if key == jobLevelKey {
			continue
		}
		if _, ok := known[key]; !ok {
			return fmt.Errorf("room %s: %w", key, ErrNotFound)
		}
	}
	return nil
}

func (s *LineItemService) DeleteLineItem(ctx context.Context, lineItemID, tenantID string) error {
	lid, err := parseUUID(lineItemID)
	if err != nil {
		return fmt.Errorf("%w: invalid lineItemID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}

	if _, err := s.q.GetLineItem(ctx, &store.GetLineItemParams{ID: lid, TenantID: tid}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("line item %s: %w", lineItemID, ErrNotFound)
		}
		return fmt.Errorf("verify line item %s: %w", lineItemID, err)
	}

	if err := s.q.DeleteLineItem(ctx, lid); err != nil {
		return fmt.Errorf("delete line item %s: %w", lineItemID, err)
	}
	return nil
}
