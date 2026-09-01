package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const humidityReadingsDateLayout = "2006-01-02"

var humidityReadingGroupNames = []string{
	"affected_area",
	"unaffected_area",
	"outdoors",
	"dehumidifier_1",
	"dehumidifier_2",
	"ac_unit",
}

type humidityReadingsStore interface {
	GetJob(context.Context, *store.GetJobParams) (*store.Job, error)
	ListDailyHumidityReadingsByJob(context.Context, *store.ListDailyHumidityReadingsByJobParams) ([]*store.DailyHumidityReading, error)
	InsertDailyHumidityReading(context.Context, *store.InsertDailyHumidityReadingParams) (*store.DailyHumidityReading, error)
	ReplaceDailyHumidityReading(context.Context, *store.ReplaceDailyHumidityReadingParams) (*store.DailyHumidityReading, error)
	DeleteDailyHumidityReading(context.Context, *store.DeleteDailyHumidityReadingParams) (int64, error)
}

type HumidityReadingsService struct {
	store humidityReadingsStore
	clock func() time.Time
}

func NewHumidityReadingsService(store humidityReadingsStore, clock func() time.Time) *HumidityReadingsService {
	return &HumidityReadingsService{store: store, clock: clock}
}

type HumidityReadingValues struct {
	RelativeHumidity *json.Number `json:"relative_humidity,omitempty"`
	Temperature      *json.Number `json:"temperature,omitempty"`
	GPP              *json.Number `json:"gpp,omitempty"`
}

type DailyHumidityReadingGroups struct {
	AffectedArea   HumidityReadingValues `json:"affected_area"`
	UnaffectedArea HumidityReadingValues `json:"unaffected_area"`
	Outdoors       HumidityReadingValues `json:"outdoors"`
	Dehumidifier1  HumidityReadingValues `json:"dehumidifier_1"`
	Dehumidifier2  HumidityReadingValues `json:"dehumidifier_2"`
	ACUnit         HumidityReadingValues `json:"ac_unit"`
}

type DailyHumidityReading struct {
	ID         string                     `json:"id"`
	LoggedDate string                     `json:"logged_date"`
	Readings   DailyHumidityReadingGroups `json:"readings"`
	CreatedAt  time.Time                  `json:"created_at"`
	UpdatedAt  time.Time                  `json:"updated_at"`
}

type DailyHumidityReadings struct {
	JobID            string                 `json:"job_id"`
	LatestLoggedDate *string                `json:"latest_logged_date"`
	Entries          []DailyHumidityReading `json:"entries"`
}

type DailyHumidityReadingParams struct {
	LoggedDate string
	TimeZone   string
	Readings   json.RawMessage
}

func (s *HumidityReadingsService) Get(ctx context.Context, jobID, tenantID string) (*DailyHumidityReadings, error) {
	jid, tid, err := parseHumidityReadingsScope(jobID, tenantID)
	if err != nil {
		return nil, err
	}

	_, err = s.store.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("get job %s for humidity readings: %w", jobID, err)
	}

	storedEntries, err := s.store.ListDailyHumidityReadingsByJob(ctx, &store.ListDailyHumidityReadingsByJobParams{
		JobID: jid, TenantID: tid,
	})
	if err != nil {
		return nil, fmt.Errorf("list humidity readings for job %s: %w", jobID, err)
	}

	entries := make([]DailyHumidityReading, 0, len(storedEntries))
	for _, storedEntry := range storedEntries {
		entry, err := dailyHumidityReadingFromStore(storedEntry)
		if err != nil {
			return nil, fmt.Errorf("decode humidity reading for job %s: %w", jobID, err)
		}
		entries = append(entries, entry)
	}

	var latestLoggedDate *string
	if len(entries) > 0 {
		latest := entries[0].LoggedDate
		latestLoggedDate = &latest
	}

	return &DailyHumidityReadings{
		JobID:            uuid.UUID(jid.Bytes).String(),
		LatestLoggedDate: latestLoggedDate,
		Entries:          entries,
	}, nil
}

func (s *HumidityReadingsService) CreateReading(
	ctx context.Context,
	jobID string,
	tenantID string,
	params DailyHumidityReadingParams,
) (*DailyHumidityReading, error) {
	jid, tid, err := parseHumidityReadingsScope(jobID, tenantID)
	if err != nil {
		return nil, err
	}
	loggedDate, readings, err := s.validateEntryParams(params)
	if err != nil {
		return nil, err
	}

	storedEntry, err := s.store.InsertDailyHumidityReading(ctx, &store.InsertDailyHumidityReadingParams{
		LoggedDate: loggedDate,
		Readings:   readings,
		JobID:      jid,
		TenantID:   tid,
	})
	if err != nil {
		return nil, mapHumidityReadingWriteError(err, jobID, params.LoggedDate, "create")
	}
	entry, err := dailyHumidityReadingFromStore(storedEntry)
	if err != nil {
		return nil, fmt.Errorf("decode created humidity reading for job %s: %w", jobID, err)
	}
	return &entry, nil
}

func (s *HumidityReadingsService) ReplaceReading(
	ctx context.Context,
	jobID string,
	readingID string,
	tenantID string,
	params DailyHumidityReadingParams,
) (*DailyHumidityReading, error) {
	jid, tid, err := parseHumidityReadingsScope(jobID, tenantID)
	if err != nil {
		return nil, err
	}
	eid, err := parseUUID(readingID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid readingID", ErrNotFound)
	}
	loggedDate, readings, err := s.validateEntryParams(params)
	if err != nil {
		return nil, err
	}

	storedEntry, err := s.store.ReplaceDailyHumidityReading(ctx, &store.ReplaceDailyHumidityReadingParams{
		LoggedDate: loggedDate,
		Readings:   readings,
		ID:         eid,
		JobID:      jid,
		TenantID:   tid,
	})
	if err != nil {
		return nil, mapHumidityReadingWriteError(err, jobID, params.LoggedDate, "replace")
	}
	entry, err := dailyHumidityReadingFromStore(storedEntry)
	if err != nil {
		return nil, fmt.Errorf("decode replaced humidity reading %s: %w", readingID, err)
	}
	return &entry, nil
}

func (s *HumidityReadingsService) DeleteReading(ctx context.Context, jobID, readingID, tenantID string) error {
	jid, tid, err := parseHumidityReadingsScope(jobID, tenantID)
	if err != nil {
		return err
	}
	eid, err := parseUUID(readingID)
	if err != nil {
		return fmt.Errorf("%w: invalid readingID", ErrNotFound)
	}

	rows, err := s.store.DeleteDailyHumidityReading(ctx, &store.DeleteDailyHumidityReadingParams{
		ID:       eid,
		JobID:    jid,
		TenantID: tid,
	})
	if err != nil {
		return fmt.Errorf("delete humidity reading %s: %w", readingID, err)
	}
	if rows == 0 {
		return fmt.Errorf("humidity reading %s: %w", readingID, ErrNotFound)
	}
	return nil
}

func (s *HumidityReadingsService) validateEntryParams(
	params DailyHumidityReadingParams,
) (pgtype.Date, json.RawMessage, error) {
	loggedDate, err := time.Parse(humidityReadingsDateLayout, params.LoggedDate)
	if err != nil || loggedDate.Format(humidityReadingsDateLayout) != params.LoggedDate {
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

	readings, err := validateDailyHumidityReadingGroups(params.Readings)
	if err != nil {
		return pgtype.Date{}, nil, err
	}
	canonicalReadings, err := json.Marshal(readings)
	if err != nil {
		return pgtype.Date{}, nil, fmt.Errorf("marshal humidity readings: %w", err)
	}
	return pgtype.Date{Time: loggedDate, Valid: true}, canonicalReadings, nil
}

func validateDailyHumidityReadingGroups(raw json.RawMessage) (DailyHumidityReadingGroups, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var decoded any
	if len(raw) == 0 || decoder.Decode(&decoded) != nil {
		return DailyHumidityReadingGroups{}, fmt.Errorf("%w: invalid readings", ErrValidation)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return DailyHumidityReadingGroups{}, fmt.Errorf("%w: invalid readings", ErrValidation)
	}

	groups, ok := decoded.(map[string]any)
	if !ok || len(groups) != len(humidityReadingGroupNames) {
		return DailyHumidityReadingGroups{}, fmt.Errorf("%w: readings must contain all six groups", ErrValidation)
	}

	validatedGroups := make(map[string]HumidityReadingValues, len(groups))
	for _, groupName := range humidityReadingGroupNames {
		groupValue, exists := groups[groupName]
		if !exists {
			return DailyHumidityReadingGroups{}, fmt.Errorf("%w: readings must contain all six groups", ErrValidation)
		}
		group, ok := groupValue.(map[string]any)
		if !ok {
			return DailyHumidityReadingGroups{}, fmt.Errorf("%w: %s must be an object", ErrValidation, groupName)
		}
		validatedGroup, err := validateDailyHumidityReadingGroup(groupName, group)
		if err != nil {
			return DailyHumidityReadingGroups{}, err
		}
		validatedGroups[groupName] = validatedGroup
	}

	return DailyHumidityReadingGroups{
		AffectedArea:   validatedGroups["affected_area"],
		UnaffectedArea: validatedGroups["unaffected_area"],
		Outdoors:       validatedGroups["outdoors"],
		Dehumidifier1:  validatedGroups["dehumidifier_1"],
		Dehumidifier2:  validatedGroups["dehumidifier_2"],
		ACUnit:         validatedGroups["ac_unit"],
	}, nil
}

func validateDailyHumidityReadingGroup(
	groupName string,
	values map[string]any,
) (HumidityReadingValues, error) {
	var group HumidityReadingValues
	for readingName, rawValue := range values {
		switch readingName {
		case "relative_humidity", "temperature", "gpp":
		default:
			return HumidityReadingValues{}, fmt.Errorf(
				"%w: unknown reading %s.%s", ErrValidation, groupName, readingName,
			)
		}

		number, ok := rawValue.(json.Number)
		if !ok {
			return HumidityReadingValues{}, fmt.Errorf(
				"%w: %s.%s must be a number", ErrValidation, groupName, readingName,
			)
		}
		if err := validateHumidityReadingNumber(readingName, number); err != nil {
			return HumidityReadingValues{}, fmt.Errorf("%s.%s: %w", groupName, readingName, err)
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

func validateHumidityReadingNumber(readingName string, number json.Number) error {
	raw := number.String()
	if strings.ContainsAny(raw, "eE") {
		return fmt.Errorf("%w: exponent notation is not allowed", ErrValidation)
	}
	if decimal := strings.IndexByte(raw, '.'); decimal >= 0 && len(raw)-decimal-1 > 2 {
		return fmt.Errorf("%w: at most two decimal places are allowed", ErrValidation)
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fmt.Errorf("%w: invalid number", ErrValidation)
	}

	switch readingName {
	case "relative_humidity":
		if value < 0 || value > 100 {
			return fmt.Errorf("%w: relative humidity must be between 0 and 100", ErrValidation)
		}
	case "gpp":
		if value < 0 {
			return fmt.Errorf("%w: gpp cannot be negative", ErrValidation)
		}
	case "temperature":
	default:
		return fmt.Errorf("%w: unknown reading", ErrValidation)
	}
	return nil
}

func dailyHumidityReadingFromStore(storedEntry *store.DailyHumidityReading) (DailyHumidityReading, error) {
	if storedEntry == nil || !storedEntry.ID.Valid || !storedEntry.LoggedDate.Valid ||
		!storedEntry.CreatedAt.Valid || !storedEntry.UpdatedAt.Valid {
		return DailyHumidityReading{}, errors.New("stored humidity reading is incomplete")
	}
	var readings DailyHumidityReadingGroups
	if err := json.Unmarshal(storedEntry.Readings, &readings); err != nil {
		return DailyHumidityReading{}, fmt.Errorf("decode stored readings: %w", err)
	}
	return DailyHumidityReading{
		ID:         uuid.UUID(storedEntry.ID.Bytes).String(),
		LoggedDate: storedEntry.LoggedDate.Time.Format(humidityReadingsDateLayout),
		Readings:   readings,
		CreatedAt:  storedEntry.CreatedAt.Time.UTC(),
		UpdatedAt:  storedEntry.UpdatedAt.Time.UTC(),
	}, nil
}

func mapHumidityReadingWriteError(err error, jobID, loggedDate, operation string) error {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return fmt.Errorf("job or humidity reading for job %s: %w", jobID, ErrNotFound)
	case isUniqueViolation(err):
		return fmt.Errorf("a reading already exists for %s: %w", loggedDate, ErrConflict)
	default:
		return fmt.Errorf("%s humidity reading for job %s: %w", operation, jobID, err)
	}
}

func parseHumidityReadingsScope(jobID, tenantID string) (pgtype.UUID, pgtype.UUID, error) {
	jid, err := validateID(jobID, "jobID")
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, err
	}
	tid, err := validateID(tenantID, "tenantID")
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, err
	}
	return jid, tid, nil
}

func validateID(id, key string) (pgtype.UUID, error) {
	parsedID, err := parseUUID(id)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("%w: invalid %s", ErrNotFound, key)
	}
	return parsedID, nil
}
