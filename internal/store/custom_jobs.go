package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

type RemoveRoomParams struct {
	ID       pgtype.UUID
	TenantID pgtype.UUID
	RoomID   string
}

const removeRoom = `
UPDATE jobs
SET
  rooms = (
    SELECT COALESCE(jsonb_agg(elem), '[]'::jsonb)
    FROM jsonb_array_elements(rooms) AS elem
    WHERE elem->>'id' != $3
  ),
  updated_at = NOW()
WHERE id = $1
  AND tenant_id = $2
RETURNING id, tenant_id, created_by, status, insured_first_name, insured_last_name, insured_phone, insured_email,
          property_address, date_of_loss, date_started, insurance_company, policy_number,
          claim_number, adjuster_name, adjuster_phone, rooms, created_at, updated_at
`

func (q *Queries) RemoveRoom(ctx context.Context, arg *RemoveRoomParams) (*Job, error) {
	row := q.db.QueryRow(ctx, removeRoom, arg.ID, arg.TenantID, arg.RoomID)
	var i Job
	err := row.Scan(
		&i.ID,
		&i.TenantID,
		&i.CreatedBy,
		&i.Status,
		&i.InsuredFirstName,
		&i.InsuredLastName,
		&i.InsuredPhone,
		&i.InsuredEmail,
		&i.PropertyAddress,
		&i.DateOfLoss,
		&i.DateStarted,
		&i.InsuranceCompany,
		&i.PolicyNumber,
		&i.ClaimNumber,
		&i.AdjusterName,
		&i.AdjusterPhone,
		&i.Rooms,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return &i, err
}
