package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type JobService struct {
	q *store.Queries
}

func NewJobService(q *store.Queries) *JobService {
	return &JobService{q: q}
}

type JobParams struct {
	Status            *string `json:"status"`
	InsuredFirstName  *string `json:"insured_first_name"`
	InsuredLastName   *string `json:"insured_last_name"`
	InsuredPhone      *string `json:"insured_phone"`
	InsuredEmail      *string `json:"insured_email"`
	PropertyAddress   *string `json:"property_address"`
	DateOfLoss        *string `json:"date_of_loss"`    // "2006-01-02"
	DateStarted       *string `json:"date_started"`    // "2006-01-02"
	InsuranceCompany  *string `json:"insurance_company"`
	PolicyNumber      *string `json:"policy_number"`
	ClaimNumber       *string `json:"claim_number"`
	AdjusterName      *string `json:"adjuster_name"`
	AdjusterPhone     *string `json:"adjuster_phone"`
}

type AppendRoomParams struct {
	Name string
}

func (s *JobService) ListJobs(ctx context.Context, tenantID string, limit, offset int32) ([]*store.Job, error) {
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	jobs, err := s.q.ListJobsByTenant(ctx, &store.ListJobsByTenantParams{
		TenantID: tid,
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list jobs for tenant %s: %w", tenantID, err)
	}
	if jobs == nil {
		jobs = []*store.Job{}
	}
	return jobs, nil
}

func (s *JobService) CreateJob(ctx context.Context, tenantID, userID string, p JobParams) (*store.Job, error) {
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	uid, err := parseUUID(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid userID", ErrNotFound)
	}
	dol, err := toDate(p.DateOfLoss)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid date_of_loss", ErrValidation)
	}
	ds, err := toDate(p.DateStarted)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid date_started", ErrValidation)
	}
	job, err := s.q.InsertJob(ctx, &store.InsertJobParams{
		TenantID:         tid,
		CreatedBy:        uid,
		InsuredFirstName: toText(p.InsuredFirstName),
		InsuredLastName:  toText(p.InsuredLastName),
		InsuredPhone:     toText(p.InsuredPhone),
		InsuredEmail:     toText(p.InsuredEmail),
		PropertyAddress:  toText(p.PropertyAddress),
		DateOfLoss:       dol,
		DateStarted:      ds,
		InsuranceCompany: toText(p.InsuranceCompany),
		PolicyNumber:     toText(p.PolicyNumber),
		ClaimNumber:      toText(p.ClaimNumber),
		AdjusterName:     toText(p.AdjusterName),
		AdjusterPhone:    toText(p.AdjusterPhone),
	})
	if err != nil {
		return nil, fmt.Errorf("insert job for tenant %s: %w", tenantID, err)
	}
	return job, nil
}

func (s *JobService) GetJob(ctx context.Context, jobID, tenantID string) (*store.Job, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	job, err := s.q.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("get job %s: %w", jobID, err)
	}
	return job, nil
}

func (s *JobService) UpdateJob(ctx context.Context, jobID, tenantID string, p JobParams) (*store.Job, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}

	if p.Status != nil {
		switch *p.Status {
		case "active", "completed", "archived":
		default:
			return nil, fmt.Errorf("%w: invalid status", ErrValidation)
		}
		job, err := s.q.UpdateJobStatus(ctx, &store.UpdateJobStatusParams{
			ID:       jid,
			TenantID: tid,
			Status:   *p.Status,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
			}
			return nil, fmt.Errorf("update job %s status: %w", jobID, err)
		}
		return job, nil
	}

	dol, err := toDate(p.DateOfLoss)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid date_of_loss", ErrValidation)
	}
	ds, err := toDate(p.DateStarted)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid date_started", ErrValidation)
	}
	job, err := s.q.UpdateJobFields(ctx, &store.UpdateJobFieldsParams{
		ID:               jid,
		TenantID:         tid,
		InsuredFirstName: toText(p.InsuredFirstName),
		InsuredLastName:  toText(p.InsuredLastName),
		InsuredPhone:     toText(p.InsuredPhone),
		InsuredEmail:     toText(p.InsuredEmail),
		PropertyAddress:  toText(p.PropertyAddress),
		DateOfLoss:       dol,
		DateStarted:      ds,
		InsuranceCompany: toText(p.InsuranceCompany),
		PolicyNumber:     toText(p.PolicyNumber),
		ClaimNumber:      toText(p.ClaimNumber),
		AdjusterName:     toText(p.AdjusterName),
		AdjusterPhone:    toText(p.AdjusterPhone),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("update job %s fields: %w", jobID, err)
	}
	return job, nil
}

func (s *JobService) AppendRoom(ctx context.Context, jobID, tenantID string, p AppendRoomParams) (*store.Job, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	roomID := uuid.New().String()
	roomJSON, err := json.Marshal([]map[string]string{{"id": roomID, "name": p.Name}})
	if err != nil {
		return nil, fmt.Errorf("marshal room for job %s: %w", jobID, err)
	}
	job, err := s.q.AppendRoom(ctx, &store.AppendRoomParams{
		ID:       jid,
		TenantID: tid,
		Column3:  roomJSON,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("append room to job %s: %w", jobID, err)
	}
	return job, nil
}

func (s *JobService) RemoveRoom(ctx context.Context, jobID, tenantID, roomID string) (*store.Job, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	job, err := s.q.RemoveRoom(ctx, &store.RemoveRoomParams{
		ID:       jid,
		TenantID: tid,
		RoomID:   roomID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("remove room %s from job %s: %w", roomID, jobID, err)
	}
	return job, nil
}

func (s *JobService) DeleteJob(ctx context.Context, jobID, tenantID string) error {
	jid, err := parseUUID(jobID)
	if err != nil {
		return fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	if _, err := s.q.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return fmt.Errorf("verify job %s: %w", jobID, err)
	}
	if err := s.q.ArchiveJob(ctx, &store.ArchiveJobParams{ID: jid, TenantID: tid}); err != nil {
		return fmt.Errorf("archive job %s: %w", jobID, err)
	}
	return nil
}

// --- helpers ---

func parseUUID(s string) (pgtype.UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return pgtype.UUID{}, err
	}
	return pgtype.UUID{Bytes: [16]byte(id), Valid: true}, nil
}

func toText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func toDate(s *string) (pgtype.Date, error) {
	if s == nil {
		return pgtype.Date{}, nil
	}
	var t pgtype.Date
	if err := t.Scan(*s); err != nil {
		return pgtype.Date{}, err
	}
	return t, nil
}
