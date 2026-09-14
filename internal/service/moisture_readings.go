package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const moistureReadingDateLayout = "2006-01-02"

var moisturePercentagePattern = regexp.MustCompile(`^(?:0|[1-9]\d*)(?:\.\d{1,2})?$`)

type moistureReadingsStore interface {
	Get(context.Context, store.RoomMoistureReadingsScope) (json.RawMessage, error)
	Mutate(
		context.Context,
		store.RoomMoistureReadingsScope,
		func(json.RawMessage) (json.RawMessage, bool, error),
	) (json.RawMessage, error)
}

type MoistureReadingsService struct {
	store moistureReadingsStore
	clock func() time.Time
}

func NewMoistureReadingsService(store moistureReadingsStore, clock func() time.Time) *MoistureReadingsService {
	return &MoistureReadingsService{store: store, clock: clock}
}

type MoistureReading struct {
	ID         string       `json:"id"`
	Material   string       `json:"material"`
	Percentage *json.Number `json:"percentage"`
}

type MoistureReadingDay struct {
	LoggedDate string            `json:"logged_date"`
	Readings   []MoistureReading `json:"readings"`
}

type MoistureReadingHistory struct {
	RoomID           string               `json:"room_id"`
	DayCount         int                  `json:"day_count"`
	LatestLoggedDate *string              `json:"latest_logged_date"`
	Days             []MoistureReadingDay `json:"days"`
}

type MoistureReadingDayParams struct {
	TimeZone string
	Readings json.RawMessage
}

type moistureReadingsDocument map[string][]MoistureReading

func (s *MoistureReadingsService) Get(
	ctx context.Context,
	jobID string,
	roomID string,
	tenantID string,
) (*MoistureReadingHistory, error) {
	scope, err := parseMoistureReadingsScope(jobID, roomID, tenantID)
	if err != nil {
		return nil, err
	}

	raw, err := s.store.Get(ctx, scope)
	if err != nil {
		return nil, mapMoistureReadingsStoreError(err, jobID, roomID, "get")
	}
	document, err := decodeMoistureReadingsDocument(raw)
	if err != nil {
		return nil, fmt.Errorf("decode moisture readings for room %s: %w", roomID, err)
	}
	return moistureReadingHistoryResult(roomID, document), nil
}

func (s *MoistureReadingsService) ReplaceDay(
	ctx context.Context,
	jobID string,
	roomID string,
	tenantID string,
	loggedDate string,
	params MoistureReadingDayParams,
) (*MoistureReadingDay, error) {
	scope, err := parseMoistureReadingsScope(jobID, roomID, tenantID)
	if err != nil {
		return nil, err
	}
	if err := s.validateWritableDate(loggedDate, params.TimeZone); err != nil {
		return nil, err
	}
	readings, err := decodeMoistureReadingArray(params.Readings, true)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	result, err := s.store.Mutate(ctx, scope, func(current json.RawMessage) (json.RawMessage, bool, error) {
		document, decodeErr := decodeMoistureReadingsDocument(current)
		if decodeErr != nil {
			return nil, false, fmt.Errorf("decode moisture readings for room %s: %w", roomID, decodeErr)
		}

		for date, existingReadings := range document {
			if date == loggedDate {
				continue
			}
			existingIDs := make(map[string]struct{}, len(existingReadings))
			for _, reading := range existingReadings {
				existingIDs[reading.ID] = struct{}{}
			}
			for _, reading := range readings {
				if _, exists := existingIDs[reading.ID]; exists {
					return nil, false, fmt.Errorf(
						"row %s already belongs to %s: %w",
						reading.ID,
						date,
						ErrConflict,
					)
				}
			}
		}

		document[loggedDate] = readings
		next, encodeErr := encodeMoistureReadingsDocument(document)
		if encodeErr != nil {
			return nil, false, encodeErr
		}
		return next, true, nil
	})
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return nil, err
		}
		return nil, mapMoistureReadingsStoreError(err, jobID, roomID, "replace")
	}

	document, err := decodeMoistureReadingsDocument(result)
	if err != nil {
		return nil, fmt.Errorf("decode saved moisture readings for room %s: %w", roomID, err)
	}
	saved := MoistureReadingDay{LoggedDate: loggedDate, Readings: document[loggedDate]}
	return &saved, nil
}

func (s *MoistureReadingsService) DeleteDay(
	ctx context.Context,
	jobID string,
	roomID string,
	tenantID string,
	loggedDate string,
) error {
	scope, err := parseMoistureReadingsScope(jobID, roomID, tenantID)
	if err != nil {
		return err
	}
	if _, err := parseMoistureReadingDate(loggedDate); err != nil {
		return fmt.Errorf("%w: invalid loggedDate", ErrValidation)
	}

	_, err = s.store.Mutate(ctx, scope, func(current json.RawMessage) (json.RawMessage, bool, error) {
		document, decodeErr := decodeMoistureReadingsDocument(current)
		if decodeErr != nil {
			return nil, false, fmt.Errorf("decode moisture readings for room %s: %w", roomID, decodeErr)
		}
		if _, exists := document[loggedDate]; !exists {
			return current, false, nil
		}
		delete(document, loggedDate)
		next, encodeErr := encodeMoistureReadingsDocument(document)
		if encodeErr != nil {
			return nil, false, encodeErr
		}
		return next, true, nil
	})
	if err != nil {
		return mapMoistureReadingsStoreError(err, jobID, roomID, "delete")
	}
	return nil
}

func (s *MoistureReadingsService) validateWritableDate(loggedDate, timeZone string) error {
	date, err := parseMoistureReadingDate(loggedDate)
	if err != nil {
		return fmt.Errorf("%w: invalid loggedDate", ErrValidation)
	}
	if timeZone == "" || timeZone == "Local" {
		return fmt.Errorf("%w: invalid time_zone", ErrValidation)
	}
	location, err := time.LoadLocation(timeZone)
	if err != nil {
		return fmt.Errorf("%w: invalid time_zone", ErrValidation)
	}
	today := s.clock().In(location)
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	if date.After(todayDate) {
		return fmt.Errorf("%w: loggedDate cannot be in the future", ErrValidation)
	}
	return nil
}

func parseMoistureReadingsScope(jobID, roomID, tenantID string) (store.RoomMoistureReadingsScope, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return store.RoomMoistureReadingsScope{}, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	rid, err := parseUUID(roomID)
	if err != nil {
		return store.RoomMoistureReadingsScope{}, fmt.Errorf("%w: invalid roomID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return store.RoomMoistureReadingsScope{}, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	return store.RoomMoistureReadingsScope{RoomID: rid, JobID: jid, TenantID: tid}, nil
}

func parseMoistureReadingDate(value string) (time.Time, error) {
	date, err := time.Parse(moistureReadingDateLayout, value)
	if err != nil || date.Format(moistureReadingDateLayout) != value {
		return time.Time{}, errors.New("invalid calendar date")
	}
	return date, nil
}

func mapMoistureReadingsStoreError(err error, jobID, roomID, action string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("room %s for job %s: %w", roomID, jobID, ErrNotFound)
	}
	return fmt.Errorf("%s moisture readings for room %s: %w", action, roomID, err)
}

func moistureReadingHistoryResult(roomID string, document moistureReadingsDocument) *MoistureReadingHistory {
	dates := make([]string, 0, len(document))
	for date := range document {
		dates = append(dates, date)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))

	days := make([]MoistureReadingDay, 0, len(dates))
	for _, date := range dates {
		days = append(days, MoistureReadingDay{LoggedDate: date, Readings: document[date]})
	}

	var latest *string
	if len(dates) > 0 {
		value := dates[0]
		latest = &value
	}
	return &MoistureReadingHistory{
		RoomID:           canonicalUUID(roomID),
		DayCount:         len(days),
		LatestLoggedDate: latest,
		Days:             days,
	}
}

func canonicalUUID(value string) string {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return value
	}
	return parsed.String()
}

func decodeMoistureReadingsDocument(raw json.RawMessage) (moistureReadingsDocument, error) {
	var encodedDays map[string]json.RawMessage
	if err := decodeSingleJSONValue(raw, &encodedDays); err != nil || encodedDays == nil {
		return nil, errors.New("history must be an object")
	}

	document := make(moistureReadingsDocument, len(encodedDays))
	allIDs := make(map[string]struct{})
	for loggedDate, rawReadings := range encodedDays {
		if _, err := parseMoistureReadingDate(loggedDate); err != nil {
			return nil, fmt.Errorf("invalid stored date %q", loggedDate)
		}
		readings, err := decodeMoistureReadingArray(rawReadings, false)
		if err != nil {
			return nil, fmt.Errorf("invalid readings for %s: %w", loggedDate, err)
		}
		for _, reading := range readings {
			if _, exists := allIDs[reading.ID]; exists {
				return nil, fmt.Errorf("duplicate stored row id %s", reading.ID)
			}
			allIDs[reading.ID] = struct{}{}
		}
		document[loggedDate] = readings
	}
	return document, nil
}

func decodeMoistureReadingArray(raw json.RawMessage, canonicalizeMaterial bool) ([]MoistureReading, error) {
	var encodedRows []json.RawMessage
	if err := decodeSingleJSONValue(raw, &encodedRows); err != nil || len(encodedRows) == 0 {
		return nil, errors.New("readings must be a nonempty array")
	}

	readings := make([]MoistureReading, 0, len(encodedRows))
	ids := make(map[string]struct{}, len(encodedRows))
	for index, encodedRow := range encodedRows {
		reading, err := decodeMoistureReading(encodedRow, canonicalizeMaterial)
		if err != nil {
			return nil, fmt.Errorf("reading %d: %w", index+1, err)
		}
		if _, exists := ids[reading.ID]; exists {
			return nil, fmt.Errorf("duplicate row id %s", reading.ID)
		}
		ids[reading.ID] = struct{}{}
		readings = append(readings, reading)
	}
	return readings, nil
}

func decodeMoistureReading(raw json.RawMessage, canonicalizeMaterial bool) (MoistureReading, error) {
	var fields map[string]json.RawMessage
	if err := decodeSingleJSONValue(raw, &fields); err != nil || fields == nil {
		return MoistureReading{}, errors.New("must be an object")
	}
	if len(fields) != 3 {
		return MoistureReading{}, errors.New("must contain exactly id, material, and percentage")
	}
	idRaw, hasID := fields["id"]
	materialRaw, hasMaterial := fields["material"]
	percentageRaw, hasPercentage := fields["percentage"]
	if !hasID || !hasMaterial || !hasPercentage {
		return MoistureReading{}, errors.New("must contain exactly id, material, and percentage")
	}

	var rawID string
	if err := decodeSingleJSONValue(idRaw, &rawID); err != nil {
		return MoistureReading{}, errors.New("id must be a UUID string")
	}
	parsedID, err := uuid.Parse(rawID)
	if err != nil {
		return MoistureReading{}, errors.New("id must be a UUID string")
	}

	var material string
	if err := decodeSingleJSONValue(materialRaw, &material); err != nil {
		return MoistureReading{}, errors.New("material must be a string")
	}
	trimmedMaterial := strings.TrimSpace(material)
	if trimmedMaterial == "" {
		return MoistureReading{}, errors.New("material is required")
	}
	if !canonicalizeMaterial && material != trimmedMaterial {
		return MoistureReading{}, errors.New("stored material must be trimmed")
	}

	percentage, err := decodeMoisturePercentage(percentageRaw)
	if err != nil {
		return MoistureReading{}, err
	}
	return MoistureReading{
		ID:         parsedID.String(),
		Material:   trimmedMaterial,
		Percentage: percentage,
	}, nil
}

func decodeMoisturePercentage(raw json.RawMessage) (*json.Number, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, nil
	}
	var number json.Number
	if err := decodeSingleJSONNumber(raw, &number); err != nil {
		return nil, errors.New("percentage must be a number or null")
	}
	value, err := strconv.ParseFloat(number.String(), 64)
	if err == nil && value < 0 {
		return nil, errors.New("percentage must be between 0 and 100")
	}
	if !moisturePercentagePattern.MatchString(number.String()) {
		return nil, errors.New("percentage must have no more than two decimal places")
	}
	if err != nil || value > 100 {
		return nil, errors.New("percentage must be between 0 and 100")
	}
	canonical := json.Number(number.String())
	return &canonical, nil
}

func encodeMoistureReadingsDocument(document moistureReadingsDocument) (json.RawMessage, error) {
	encoded, err := json.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("encode moisture readings: %w", err)
	}
	if _, err := decodeMoistureReadingsDocument(encoded); err != nil {
		return nil, fmt.Errorf("validate encoded moisture readings: %w", err)
	}
	return encoded, nil
}

func decodeSingleJSONValue(raw json.RawMessage, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("multiple JSON values")
	}
	return nil
}

func decodeSingleJSONNumber(raw json.RawMessage, target *json.Number) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("multiple JSON values")
	}
	number, ok := value.(json.Number)
	if !ok {
		return errors.New("not a number")
	}
	*target = number
	return nil
}
