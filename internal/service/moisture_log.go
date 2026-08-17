package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strings"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const moistureLogDateLayout = "2006-01-02"

var moistureReadingGroupNames = []string{
	"affected_area",
	"unaffected_area",
	"outdoors",
	"dehumidifier_1",
	"dehumidifier_2",
	"ac_unit",
}

type moistureLogStore interface {
	GetJob(context.Context, *store.GetJobParams) (*store.Job, error)
	UpdateJobWaterCategory(context.Context, *store.UpdateJobWaterCategoryParams) (pgtype.Text, error)
	ListDailyMoistureEntriesByJob(context.Context, *store.ListDailyMoistureEntriesByJobParams) ([]*store.DailyMoistureEntry, error)
	InsertDailyMoistureEntry(context.Context, *store.InsertDailyMoistureEntryParams) (*store.DailyMoistureEntry, error)
	ReplaceDailyMoistureEntry(context.Context, *store.ReplaceDailyMoistureEntryParams) (*store.DailyMoistureEntry, error)
	DeleteDailyMoistureEntry(context.Context, *store.DeleteDailyMoistureEntryParams) (int64, error)
}

type MoistureLogService struct {
	q     moistureLogStore
	clock func() time.Time
}

func NewMoistureLogService(q moistureLogStore, clock func() time.Time) *MoistureLogService {
	return &MoistureLogService{q: q, clock: clock}
}

type DailyMoistureReadingGroup struct {
	RelativeHumidity *json.Number `json:"relative_humidity,omitempty"`
	Temperature      *json.Number `json:"temperature,omitempty"`
	GPP              *json.Number `json:"gpp,omitempty"`
}

type DailyMoistureReadings struct {
	AffectedArea   DailyMoistureReadingGroup `json:"affected_area"`
	UnaffectedArea DailyMoistureReadingGroup `json:"unaffected_area"`
	Outdoors       DailyMoistureReadingGroup `json:"outdoors"`
	Dehumidifier1  DailyMoistureReadingGroup `json:"dehumidifier_1"`
	Dehumidifier2  DailyMoistureReadingGroup `json:"dehumidifier_2"`
	ACUnit         DailyMoistureReadingGroup `json:"ac_unit"`
}

type DailyMoistureEntry struct {
	ID         string                `json:"id"`
	LoggedDate string                `json:"logged_date"`
	Readings   DailyMoistureReadings `json:"readings"`
	CreatedAt  time.Time             `json:"created_at"`
	UpdatedAt  time.Time             `json:"updated_at"`
}

type DailyMoistureLog struct {
	JobID            string               `json:"job_id"`
	WaterCategory    *string              `json:"water_category"`
	EntryCount       int                  `json:"entry_count"`
	LatestLoggedDate *string              `json:"latest_logged_date"`
	Entries          []DailyMoistureEntry `json:"entries"`
}

type WaterCategoryResult struct {
	WaterCategory *string `json:"water_category"`
}

type DailyMoistureEntryParams struct {
	LoggedDate string
	TimeZone   string
	Readings   json.RawMessage
}

func (s *MoistureLogService) Get(ctx context.Context, jobID, tenantID string) (*DailyMoistureLog, error) {
	jid, tid, err := parseMoistureLogScope(jobID, tenantID)
	if err != nil {
		return nil, err
	}

	job, err := s.q.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("get job %s for moisture log: %w", jobID, err)
	}

	storedEntries, err := s.q.ListDailyMoistureEntriesByJob(ctx, &store.ListDailyMoistureEntriesByJobParams{
		JobID: jid, TenantID: tid,
	})
	if err != nil {
		return nil, fmt.Errorf("list moisture entries for job %s: %w", jobID, err)
	}

	entries := make([]DailyMoistureEntry, 0, len(storedEntries))
	for _, storedEntry := range storedEntries {
		entry, err := dailyMoistureEntryFromStore(storedEntry)
		if err != nil {
			return nil, fmt.Errorf("decode moisture entry for job %s: %w", jobID, err)
		}
		entries = append(entries, entry)
	}

	var latestLoggedDate *string
	if len(entries) > 0 {
		latest := entries[0].LoggedDate
		latestLoggedDate = &latest
	}

	return &DailyMoistureLog{
		JobID:            pgUUIDString(job.ID),
		WaterCategory:    nullableText(job.WaterCategory),
		EntryCount:       len(entries),
		LatestLoggedDate: latestLoggedDate,
		Entries:          entries,
	}, nil
}

func (s *MoistureLogService) UpdateWaterCategory(
	ctx context.Context,
	jobID string,
	tenantID string,
	category *string,
) (*WaterCategoryResult, error) {
	jid, tid, err := parseMoistureLogScope(jobID, tenantID)
	if err != nil {
		return nil, err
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
	return &WaterCategoryResult{WaterCategory: nullableText(persisted)}, nil
}

func (s *MoistureLogService) CreateEntry(
	ctx context.Context,
	jobID string,
	tenantID string,
	params DailyMoistureEntryParams,
) (*DailyMoistureEntry, error) {
	jid, tid, err := parseMoistureLogScope(jobID, tenantID)
	if err != nil {
		return nil, err
	}
	loggedDate, readings, err := s.validateEntryParams(params)
	if err != nil {
		return nil, err
	}

	storedEntry, err := s.q.InsertDailyMoistureEntry(ctx, &store.InsertDailyMoistureEntryParams{
		LoggedDate: loggedDate,
		Readings:   readings,
		JobID:      jid,
		TenantID:   tid,
	})
	if err != nil {
		return nil, mapMoistureEntryWriteError(err, jobID, params.LoggedDate, "create")
	}
	entry, err := dailyMoistureEntryFromStore(storedEntry)
	if err != nil {
		return nil, fmt.Errorf("decode created moisture entry for job %s: %w", jobID, err)
	}
	return &entry, nil
}

func (s *MoistureLogService) ReplaceEntry(
	ctx context.Context,
	jobID string,
	entryID string,
	tenantID string,
	params DailyMoistureEntryParams,
) (*DailyMoistureEntry, error) {
	jid, tid, err := parseMoistureLogScope(jobID, tenantID)
	if err != nil {
		return nil, err
	}
	eid, err := parseUUID(entryID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid entryID", ErrNotFound)
	}
	loggedDate, readings, err := s.validateEntryParams(params)
	if err != nil {
		return nil, err
	}

	storedEntry, err := s.q.ReplaceDailyMoistureEntry(ctx, &store.ReplaceDailyMoistureEntryParams{
		LoggedDate: loggedDate,
		Readings:   readings,
		ID:         eid,
		JobID:      jid,
		TenantID:   tid,
	})
	if err != nil {
		return nil, mapMoistureEntryWriteError(err, jobID, params.LoggedDate, "replace")
	}
	entry, err := dailyMoistureEntryFromStore(storedEntry)
	if err != nil {
		return nil, fmt.Errorf("decode replaced moisture entry %s: %w", entryID, err)
	}
	return &entry, nil
}

func (s *MoistureLogService) DeleteEntry(ctx context.Context, jobID, entryID, tenantID string) error {
	jid, tid, err := parseMoistureLogScope(jobID, tenantID)
	if err != nil {
		return err
	}
	eid, err := parseUUID(entryID)
	if err != nil {
		return fmt.Errorf("%w: invalid entryID", ErrNotFound)
	}

	rows, err := s.q.DeleteDailyMoistureEntry(ctx, &store.DeleteDailyMoistureEntryParams{
		ID:       eid,
		JobID:    jid,
		TenantID: tid,
	})
	if err != nil {
		return fmt.Errorf("delete moisture entry %s: %w", entryID, err)
	}
	if rows == 0 {
		return fmt.Errorf("moisture entry %s: %w", entryID, ErrNotFound)
	}
	return nil
}

func (s *MoistureLogService) validateEntryParams(
	params DailyMoistureEntryParams,
) (pgtype.Date, json.RawMessage, error) {
	loggedDate, err := time.Parse(moistureLogDateLayout, params.LoggedDate)
	if err != nil || loggedDate.Format(moistureLogDateLayout) != params.LoggedDate {
		return pgtype.Date{}, nil, fmt.Errorf("%w: invalid logged_date", ErrValidation)
	}
	if params.TimeZone == "" || params.TimeZone == "Local" {
		return pgtype.Date{}, nil, fmt.Errorf("%w: invalid time_zone", ErrValidation)
	}
	location, err := time.LoadLocation(params.TimeZone)
	if err != nil {
		return pgtype.Date{}, nil, fmt.Errorf("%w: invalid time_zone", ErrValidation)
	}
	today := s.clock().In(location)
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	if loggedDate.After(todayDate) {
		return pgtype.Date{}, nil, fmt.Errorf("%w: logged_date cannot be in the future", ErrValidation)
	}

	readings, err := validateDailyMoistureReadings(params.Readings)
	if err != nil {
		return pgtype.Date{}, nil, err
	}
	canonicalReadings, err := json.Marshal(readings)
	if err != nil {
		return pgtype.Date{}, nil, fmt.Errorf("marshal moisture readings: %w", err)
	}
	return pgtype.Date{Time: loggedDate, Valid: true}, canonicalReadings, nil
}

func validateDailyMoistureReadings(raw json.RawMessage) (DailyMoistureReadings, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var decoded any
	if len(raw) == 0 || decoder.Decode(&decoded) != nil {
		return DailyMoistureReadings{}, fmt.Errorf("%w: invalid readings", ErrValidation)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return DailyMoistureReadings{}, fmt.Errorf("%w: invalid readings", ErrValidation)
	}

	groups, ok := decoded.(map[string]any)
	if !ok || len(groups) != len(moistureReadingGroupNames) {
		return DailyMoistureReadings{}, fmt.Errorf("%w: readings must contain all six groups", ErrValidation)
	}

	validatedGroups := make(map[string]DailyMoistureReadingGroup, len(groups))
	for _, groupName := range moistureReadingGroupNames {
		groupValue, exists := groups[groupName]
		if !exists {
			return DailyMoistureReadings{}, fmt.Errorf("%w: readings must contain all six groups", ErrValidation)
		}
		group, ok := groupValue.(map[string]any)
		if !ok {
			return DailyMoistureReadings{}, fmt.Errorf("%w: %s must be an object", ErrValidation, groupName)
		}
		validatedGroup, err := validateDailyMoistureReadingGroup(groupName, group)
		if err != nil {
			return DailyMoistureReadings{}, err
		}
		validatedGroups[groupName] = validatedGroup
	}

	return DailyMoistureReadings{
		AffectedArea:   validatedGroups["affected_area"],
		UnaffectedArea: validatedGroups["unaffected_area"],
		Outdoors:       validatedGroups["outdoors"],
		Dehumidifier1:  validatedGroups["dehumidifier_1"],
		Dehumidifier2:  validatedGroups["dehumidifier_2"],
		ACUnit:         validatedGroups["ac_unit"],
	}, nil
}

func validateDailyMoistureReadingGroup(
	groupName string,
	values map[string]any,
) (DailyMoistureReadingGroup, error) {
	var group DailyMoistureReadingGroup
	for readingName, rawValue := range values {
		switch readingName {
		case "relative_humidity", "temperature", "gpp":
		default:
			return DailyMoistureReadingGroup{}, fmt.Errorf(
				"%w: unknown reading %s.%s", ErrValidation, groupName, readingName,
			)
		}

		number, ok := rawValue.(json.Number)
		if !ok {
			return DailyMoistureReadingGroup{}, fmt.Errorf(
				"%w: %s.%s must be a number", ErrValidation, groupName, readingName,
			)
		}
		if err := validateDailyMoistureNumber(readingName, number); err != nil {
			return DailyMoistureReadingGroup{}, fmt.Errorf("%s.%s: %w", groupName, readingName, err)
		}
		numberCopy := number
		switch readingName {
		case "relative_humidity":
			group.RelativeHumidity = &numberCopy
		case "temperature":
			group.Temperature = &numberCopy
		case "gpp":
			group.GPP = &numberCopy
		}
	}
	return group, nil
}

func validateDailyMoistureNumber(readingName string, number json.Number) error {
	raw := number.String()
	if strings.ContainsAny(raw, "eE") {
		return fmt.Errorf("%w: exponent notation is not allowed", ErrValidation)
	}
	if decimal := strings.IndexByte(raw, '.'); decimal >= 0 && len(raw)-decimal-1 > 2 {
		return fmt.Errorf("%w: at most two decimal places are allowed", ErrValidation)
	}
	value, ok := new(big.Rat).SetString(raw)
	if !ok {
		return fmt.Errorf("%w: invalid number", ErrValidation)
	}

	zero := new(big.Rat)
	switch readingName {
	case "relative_humidity":
		if value.Cmp(zero) < 0 || value.Cmp(big.NewRat(100, 1)) > 0 {
			return fmt.Errorf("%w: relative humidity must be between 0 and 100", ErrValidation)
		}
	case "gpp":
		if value.Cmp(zero) < 0 {
			return fmt.Errorf("%w: gpp cannot be negative", ErrValidation)
		}
	case "temperature":
	default:
		return fmt.Errorf("%w: unknown reading", ErrValidation)
	}
	return nil
}

func dailyMoistureEntryFromStore(storedEntry *store.DailyMoistureEntry) (DailyMoistureEntry, error) {
	if storedEntry == nil || !storedEntry.ID.Valid || !storedEntry.LoggedDate.Valid ||
		!storedEntry.CreatedAt.Valid || !storedEntry.UpdatedAt.Valid {
		return DailyMoistureEntry{}, errors.New("stored moisture entry is incomplete")
	}
	var readings DailyMoistureReadings
	if err := json.Unmarshal(storedEntry.Readings, &readings); err != nil {
		return DailyMoistureEntry{}, fmt.Errorf("decode stored readings: %w", err)
	}
	return DailyMoistureEntry{
		ID:         pgUUIDString(storedEntry.ID),
		LoggedDate: storedEntry.LoggedDate.Time.Format(moistureLogDateLayout),
		Readings:   readings,
		CreatedAt:  storedEntry.CreatedAt.Time.UTC(),
		UpdatedAt:  storedEntry.UpdatedAt.Time.UTC(),
	}, nil
}

func mapMoistureEntryWriteError(err error, jobID, loggedDate, operation string) error {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return fmt.Errorf("job or moisture entry for job %s: %w", jobID, ErrNotFound)
	case isUniqueViolation(err):
		return fmt.Errorf("an entry already exists for %s: %w", loggedDate, ErrConflict)
	default:
		return fmt.Errorf("%s moisture entry for job %s: %w", operation, jobID, err)
	}
}

func parseMoistureLogScope(jobID, tenantID string) (pgtype.UUID, pgtype.UUID, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	return jid, tid, nil
}

func isWaterCategory(category string) bool {
	switch category {
	case "cat_1", "cat_2", "cat_3", "mold":
		return true
	default:
		return false
	}
}

func nullableText(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	text := value.String
	return &text
}

func pgUUIDString(value pgtype.UUID) string {
	if !value.Valid {
		return ""
	}
	return uuid.UUID(value.Bytes).String()
}
