package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// JobObjectStore deletes stored image and report objects removed with a job.
type JobObjectStore interface {
	Delete(ctx context.Context, key string) error
}

type jobStore interface {
	ListJobsByTenant(context.Context, *store.ListJobsByTenantParams) ([]*store.Job, error)
	InsertJob(context.Context, *store.InsertJobParams) (*store.Job, error)
	GetJob(context.Context, *store.GetJobParams) (*store.Job, error)
	UpdateJobStatus(context.Context, *store.UpdateJobStatusParams) (*store.Job, error)
	UpdateJobFields(context.Context, *store.UpdateJobFieldsParams) (*store.Job, error)
	UpdateJobWaterCategory(context.Context, *store.UpdateJobWaterCategoryParams) (pgtype.Text, error)
	DeleteJob(context.Context, *store.DeleteJobParams) (pgtype.Text, error)
	ListRoomsByJob(context.Context, *store.ListRoomsByJobParams) ([]*store.Room, error)
	ListRoomsByJobs(context.Context, *store.ListRoomsByJobsParams) ([]*store.Room, error)
}

type roomMutator interface {
	CreateRoom(context.Context, pgtype.UUID, pgtype.UUID, string) error
	DeleteRoom(context.Context, pgtype.UUID, pgtype.UUID, pgtype.UUID) ([]string, error)
}

type JobService struct {
	q       jobStore
	rooms   roomMutator
	objects JobObjectStore
}

const (
	maxSearchLength = 100
	maxSearchTokens = 10
)

func NewJobService(q jobStore, objects JobObjectStore) *JobService {
	return &JobService{q: q, objects: objects}
}

func (s *JobService) SetRoomMutator(rooms roomMutator) {
	s.rooms = rooms
}

type RoomResult struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type JobResult struct {
	*store.Job
	Rooms []RoomResult `json:"rooms"`
}

type JobParams struct {
	Status           *string `json:"status"`
	InsuredFirstName *string `json:"insured_first_name"`
	InsuredLastName  *string `json:"insured_last_name"`
	InsuredPhone     *string `json:"insured_phone"`
	InsuredEmail     *string `json:"insured_email"`
	PropertyAddress  *string `json:"property_address"`
	DateOfLoss       *string `json:"date_of_loss"` // "2006-01-02"
	DateStarted      *string `json:"date_started"` // "2006-01-02"
	InsuranceCompany *string `json:"insurance_company"`
	PolicyNumber     *string `json:"policy_number"`
	ClaimNumber      *string `json:"claim_number"`
	AdjusterName     *string `json:"adjuster_name"`
	AdjusterPhone    *string `json:"adjuster_phone"`
}

type AppendRoomParams struct {
	Name string
}

type WaterCategoryResult struct {
	WaterCategory *string `json:"water_category"`
}

func (s *JobService) ListJobs(ctx context.Context, tenantID, search string, limit, offset int32) ([]*JobResult, error) {
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	jobs, err := s.q.ListJobsByTenant(ctx, &store.ListJobsByTenantParams{
		TenantID:       tid,
		Limit:          limit,
		Offset:         offset,
		SearchPatterns: buildSearchPatterns(search),
	})
	if err != nil {
		return nil, fmt.Errorf("list jobs for tenant %s: %w", tenantID, err)
	}
	if jobs == nil {
		jobs = []*store.Job{}
	}
	return s.decorateJobs(ctx, tid, jobs)
}

func roomResult(room *store.Room) RoomResult {
	return RoomResult{ID: room.ID.String(), Name: room.Name}
}

func (s *JobService) decorateJobs(ctx context.Context, tenantID pgtype.UUID, jobs []*store.Job) ([]*JobResult, error) {
	results := make([]*JobResult, len(jobs))
	if len(jobs) == 0 {
		return results, nil
	}
	ids := make([]pgtype.UUID, len(jobs))
	for i, job := range jobs {
		ids[i] = job.ID
	}
	rooms, err := s.q.ListRoomsByJobs(ctx, &store.ListRoomsByJobsParams{JobIds: ids, TenantID: tenantID})
	if err != nil {
		return nil, fmt.Errorf("list job rooms: %w", err)
	}
	byJob := make(map[string][]RoomResult, len(jobs))
	for _, room := range rooms {
		byJob[room.JobID.String()] = append(byJob[room.JobID.String()], roomResult(room))
	}
	for i, job := range jobs {
		rooms := byJob[job.ID.String()]
		if rooms == nil {
			rooms = []RoomResult{}
		}
		results[i] = &JobResult{Job: job, Rooms: rooms}
	}
	return results, nil
}

func (s *JobService) decorateJob(ctx context.Context, tenantID pgtype.UUID, job *store.Job) (*JobResult, error) {
	rooms, err := s.q.ListRoomsByJob(ctx, &store.ListRoomsByJobParams{JobID: job.ID, TenantID: tenantID})
	if err != nil {
		return nil, fmt.Errorf("list job rooms: %w", err)
	}
	result := &JobResult{Job: job, Rooms: make([]RoomResult, 0, len(rooms))}
	for _, room := range rooms {
		result.Rooms = append(result.Rooms, roomResult(room))
	}
	return result, nil
}

// buildSearchPatterns converts a raw user-typed search term into LIKE patterns,
// one per whitespace-separated token. It returns nil for a blank term, which the
// query treats as "no filter".
func buildSearchPatterns(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if runes := []rune(trimmed); len(runes) > maxSearchLength {
		trimmed = string(runes[:maxSearchLength])
	}
	tokens := strings.Fields(trimmed)
	if len(tokens) > maxSearchTokens {
		tokens = tokens[:maxSearchTokens]
	}
	patterns := make([]string, 0, len(tokens))
	for _, token := range tokens {
		escaped := strings.ReplaceAll(token, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, "%", `\%`)
		escaped = strings.ReplaceAll(escaped, "_", `\_`)
		patterns = append(patterns, "%"+escaped+"%")
	}
	return patterns
}

func (s *JobService) CreateJob(ctx context.Context, tenantID, userID string, p JobParams) (*JobResult, error) {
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
	return s.decorateJob(ctx, tid, job)
}

func (s *JobService) GetJob(ctx context.Context, jobID, tenantID string) (*JobResult, error) {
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
	return s.decorateJob(ctx, tid, job)
}

func (s *JobService) UpdateJob(ctx context.Context, jobID, tenantID string, p JobParams) (*JobResult, error) {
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
		return s.decorateJob(ctx, tid, job)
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
	return s.decorateJob(ctx, tid, job)
}

func (s *JobService) UpdateWaterCategory(
	ctx context.Context,
	jobID string,
	tenantID string,
	category *string,
) (*WaterCategoryResult, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	if category != nil && !isWaterCategory(*category) {
		return nil, fmt.Errorf("%w: invalid water_category", ErrValidation)
	}

	persisted, err := s.q.UpdateJobWaterCategory(ctx, &store.UpdateJobWaterCategoryParams{
		WaterCategory: toText(category),
		ID:            jid,
		TenantID:      tid,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("update water category for job %s: %w", jobID, err)
	}

	var waterCategory *string
	if persisted.Valid {
		value := persisted.String
		waterCategory = &value
	}
	return &WaterCategoryResult{WaterCategory: waterCategory}, nil
}

func (s *JobService) AppendRoom(ctx context.Context, jobID, tenantID string, p AppendRoomParams) (*JobResult, error) {
	if s.rooms == nil {
		return nil, fmt.Errorf("room mutation store is not configured")
	}
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: room name is required", ErrValidation)
	}
	err = s.rooms.CreateRoom(ctx, jid, tid, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("append room to job %s: %w", jobID, err)
	}
	return s.GetJob(ctx, jobID, tenantID)
}

func (s *JobService) RemoveRoom(ctx context.Context, jobID, tenantID, roomID string) (*JobResult, error) {
	if s.rooms == nil {
		return nil, fmt.Errorf("room mutation store is not configured")
	}
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	rid, err := parseUUID(roomID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid roomID", ErrNotFound)
	}
	objectKeys, err := s.rooms.DeleteRoom(ctx, jid, tid, rid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("room %s: %w", roomID, ErrNotFound)
		}
		return nil, fmt.Errorf("remove room %s from job %s: %w", roomID, jobID, err)
	}
	for _, key := range objectKeys {
		if err := s.objects.Delete(ctx, key); err != nil {
			slog.ErrorContext(ctx, "failed to delete room image object",
				"job_id", jobID, "tenant_id", tenantID, "room_id", roomID,
				"key", key, "error", err)
		}
	}
	return s.GetJob(ctx, jobID, tenantID)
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
	reportObjectKey, err := s.q.DeleteJob(ctx, &store.DeleteJobParams{ID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return fmt.Errorf("delete job %s: %w", jobID, err)
	}
	if reportObjectKey.Valid {
		if err := s.objects.Delete(ctx, reportObjectKey.String); err != nil {
			slog.ErrorContext(ctx, "failed to delete job report object",
				"job_id", jobID, "key", reportObjectKey.String, "error", err)
		}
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

func isWaterCategory(category string) bool {
	switch category {
	case "cat_1", "cat_2", "cat_3", "mold":
		return true
	default:
		return false
	}
}
