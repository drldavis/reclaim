package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	humidityReadingsTestJobID    = "11111111-1111-1111-1111-111111111111"
	humidityReadingsTestTenantID = "22222222-2222-2222-2222-222222222222"
	humidityReadingsTestEntryID  = "33333333-3333-3333-3333-333333333333"
)

var humidityReadingsTestNow = time.Date(2026, 8, 15, 1, 0, 0, 0, time.UTC)

type fakeHumidityReadingsStore struct {
	getJob       func(context.Context, *store.GetJobParams) (*store.Job, error)
	listEntries  func(context.Context, *store.ListDailyHumidityReadingsByJobParams) ([]*store.DailyHumidityReading, error)
	insertEntry  func(context.Context, *store.InsertDailyHumidityReadingParams) (*store.DailyHumidityReading, error)
	replaceEntry func(context.Context, *store.ReplaceDailyHumidityReadingParams) (*store.DailyHumidityReading, error)
	deleteEntry  func(context.Context, *store.DeleteDailyHumidityReadingParams) (int64, error)
}

func (f *fakeHumidityReadingsStore) GetJob(
	ctx context.Context,
	params *store.GetJobParams,
) (*store.Job, error) {
	return f.getJob(ctx, params)
}

func (f *fakeHumidityReadingsStore) ListDailyHumidityReadingsByJob(
	ctx context.Context,
	params *store.ListDailyHumidityReadingsByJobParams,
) ([]*store.DailyHumidityReading, error) {
	return f.listEntries(ctx, params)
}

func (f *fakeHumidityReadingsStore) InsertDailyHumidityReading(
	ctx context.Context,
	params *store.InsertDailyHumidityReadingParams,
) (*store.DailyHumidityReading, error) {
	return f.insertEntry(ctx, params)
}

func (f *fakeHumidityReadingsStore) ReplaceDailyHumidityReading(
	ctx context.Context,
	params *store.ReplaceDailyHumidityReadingParams,
) (*store.DailyHumidityReading, error) {
	return f.replaceEntry(ctx, params)
}

func (f *fakeHumidityReadingsStore) DeleteDailyHumidityReading(
	ctx context.Context,
	params *store.DeleteDailyHumidityReadingParams,
) (int64, error) {
	return f.deleteEntry(ctx, params)
}

func TestHumidityReadingsServiceValidatesDateInRequesterTimeZone(t *testing.T) {
	tests := []struct {
		name       string
		date       string
		timeZone   string
		wantErr    bool
		wantWrites int
	}{
		{name: "accepts requester current date", date: "2026-08-14", timeZone: "America/Denver", wantWrites: 1},
		{name: "accepts a past date", date: "2026-08-13", timeZone: "America/Denver", wantWrites: 1},
		{name: "rejects next local date", date: "2026-08-15", timeZone: "America/Denver", wantErr: true},
		{name: "accepts date already current elsewhere", date: "2026-08-15", timeZone: "Asia/Tokyo", wantWrites: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writes := 0
			fake := newEntryWritingFake(&writes)
			svc := NewHumidityReadingsService(fake, func() time.Time { return humidityReadingsTestNow })

			_, err := svc.CreateReading(context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, DailyHumidityReadingParams{
				LoggedDate: tt.date,
				TimeZone:   tt.timeZone,
				Readings:   emptyHumidityReadings(),
			})

			if tt.wantErr {
				require.ErrorIs(t, err, ErrValidation)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantWrites, writes)
		})
	}
}

func TestHumidityReadingsServiceRejectsInvalidDateAndTimeZoneBeforeWriting(t *testing.T) {
	tests := []struct {
		name     string
		date     string
		timeZone string
	}{
		{name: "missing timezone", date: "2026-08-14"},
		{name: "invalid timezone", date: "2026-08-14", timeZone: "Not/A_Zone"},
		{name: "server local timezone", date: "2026-08-14", timeZone: "Local"},
		{name: "malformed date", date: "08/14/2026", timeZone: "America/Denver"},
		{name: "non-calendar date", date: "2026-02-30", timeZone: "America/Denver"},
		{name: "missing date", timeZone: "America/Denver"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writes := 0
			svc := NewHumidityReadingsService(newEntryWritingFake(&writes), func() time.Time { return humidityReadingsTestNow })
			_, err := svc.CreateReading(context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, DailyHumidityReadingParams{
				LoggedDate: tt.date,
				TimeZone:   tt.timeZone,
				Readings:   emptyHumidityReadings(),
			})
			require.ErrorIs(t, err, ErrValidation)
			assert.Zero(t, writes)
		})
	}
}

func TestHumidityReadingsServiceValidatesReadingsShapeBeforeWriting(t *testing.T) {
	tests := []struct {
		name     string
		readings json.RawMessage
		wantOK   bool
	}{
		{name: "date only document", readings: emptyHumidityReadings(), wantOK: true},
		{name: "blank input", readings: json.RawMessage("   ")},
		{name: "top-level array", readings: json.RawMessage(`[]`)},
		{name: "missing group", readings: json.RawMessage(`{"affected_area":{},"unaffected_area":{},"outdoors":{},"dehumidifier_1":{},"dehumidifier_2":{}}`)},
		{name: "unknown group", readings: json.RawMessage(`{"affected_area":{},"unaffected_area":{},"outdoors":{},"dehumidifier_1":{},"dehumidifier_2":{},"ac_unit":{},"crawlspace":{}}`)},
		{name: "non-object group", readings: readingsWithAffectedArea(`[]`)},
		{name: "null group", readings: readingsWithAffectedArea(`null`)},
		{name: "unknown reading", readings: readingsWithAffectedArea(`{"dew_point":12}`)},
		{name: "string reading", readings: readingsWithAffectedArea(`{"temperature":"71"}`)},
		{name: "whitespace string reading", readings: readingsWithAffectedArea(`{"temperature":" "}`)},
		{name: "null reading", readings: readingsWithAffectedArea(`{"temperature":null}`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writes := 0
			svc := NewHumidityReadingsService(newEntryWritingFake(&writes), func() time.Time { return humidityReadingsTestNow })
			entry, err := svc.CreateReading(context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, DailyHumidityReadingParams{
				LoggedDate: "2026-08-14",
				TimeZone:   "America/Denver",
				Readings:   tt.readings,
			})
			if tt.wantOK {
				require.NoError(t, err)
				require.NotNil(t, entry)
				assert.Equal(t, 1, writes)
				return
			}
			require.ErrorIs(t, err, ErrValidation)
			assert.Zero(t, writes)
		})
	}
}

func TestHumidityReadingsServiceValidatesReadingBoundsAndPrecision(t *testing.T) {
	tests := []struct {
		name   string
		field  string
		value  string
		wantOK bool
	}{
		{name: "RH lower bound", field: "relative_humidity", value: "0", wantOK: true},
		{name: "RH upper bound", field: "relative_humidity", value: "100", wantOK: true},
		{name: "RH below range", field: "relative_humidity", value: "-0.01"},
		{name: "RH above range", field: "relative_humidity", value: "100.01"},
		{name: "GPP lower bound", field: "gpp", value: "0", wantOK: true},
		{name: "GPP below range", field: "gpp", value: "-0.01"},
		{name: "negative temperature", field: "temperature", value: "-12.25", wantOK: true},
		{name: "integer", field: "temperature", value: "71", wantOK: true},
		{name: "one decimal", field: "temperature", value: "71.5", wantOK: true},
		{name: "two decimals", field: "temperature", value: "71.25", wantOK: true},
		{name: "three decimals", field: "temperature", value: "71.251"},
		{name: "positive exponent", field: "temperature", value: "7.1e1"},
		{name: "negative exponent", field: "temperature", value: "7125E-2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writes := 0
			svc := NewHumidityReadingsService(newEntryWritingFake(&writes), func() time.Time { return humidityReadingsTestNow })
			_, err := svc.CreateReading(context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, DailyHumidityReadingParams{
				LoggedDate: "2026-08-14",
				TimeZone:   "America/Denver",
				Readings: readingsWithAffectedArea(fmt.Sprintf(
					`{"%s":%s}`, tt.field, tt.value,
				)),
			})
			if tt.wantOK {
				require.NoError(t, err)
				assert.Equal(t, 1, writes)
				return
			}
			require.ErrorIs(t, err, ErrValidation)
			assert.Zero(t, writes)
		})
	}
}

func TestHumidityReadingsServiceMapsStoreWriteErrors(t *testing.T) {
	unexpected := errors.New("database unavailable")
	unique := &pgconn.PgError{Code: "23505"}
	tests := []struct {
		name    string
		err     error
		wantErr error
	}{
		{name: "missing job", err: pgx.ErrNoRows, wantErr: ErrNotFound},
		{name: "occupied date", err: unique, wantErr: ErrConflict},
		{name: "unexpected failure", err: unexpected, wantErr: unexpected},
	}

	for _, tt := range tests {
		t.Run("create "+tt.name, func(t *testing.T) {
			fake := newEntryWritingFake(nil)
			fake.insertEntry = func(context.Context, *store.InsertDailyHumidityReadingParams) (*store.DailyHumidityReading, error) {
				return nil, tt.err
			}
			svc := NewHumidityReadingsService(fake, func() time.Time { return humidityReadingsTestNow })
			_, err := svc.CreateReading(context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, validHumidityReadingParams())
			require.ErrorIs(t, err, tt.wantErr)
			if errors.Is(tt.err, unique) {
				assert.Contains(t, err.Error(), "2026-08-14")
			}
		})

		t.Run("replace "+tt.name, func(t *testing.T) {
			fake := newEntryWritingFake(nil)
			fake.replaceEntry = func(context.Context, *store.ReplaceDailyHumidityReadingParams) (*store.DailyHumidityReading, error) {
				return nil, tt.err
			}
			svc := NewHumidityReadingsService(fake, func() time.Time { return humidityReadingsTestNow })
			_, err := svc.ReplaceReading(
				context.Background(), humidityReadingsTestJobID, humidityReadingsTestEntryID,
				humidityReadingsTestTenantID, validHumidityReadingParams(),
			)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestHumidityReadingsServiceGetReturnsCanonicalEmptyLog(t *testing.T) {
	fake := newEntryWritingFake(nil)
	fake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
		return &store.Job{ID: mustPGUUID(humidityReadingsTestJobID)}, nil
	}
	fake.listEntries = func(context.Context, *store.ListDailyHumidityReadingsByJobParams) ([]*store.DailyHumidityReading, error) {
		return nil, nil
	}
	svc := NewHumidityReadingsService(fake, func() time.Time { return humidityReadingsTestNow })

	log, err := svc.Get(context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID)

	require.NoError(t, err)
	assert.Equal(t, humidityReadingsTestJobID, log.JobID)
	assert.Nil(t, log.LatestLoggedDate)
	assert.NotNil(t, log.Entries)
	assert.Empty(t, log.Entries)
}

func newEntryWritingFake(writes *int) *fakeHumidityReadingsStore {
	return &fakeHumidityReadingsStore{
		getJob: func(context.Context, *store.GetJobParams) (*store.Job, error) {
			return nil, errors.New("unexpected GetJob call")
		},
		listEntries: func(context.Context, *store.ListDailyHumidityReadingsByJobParams) ([]*store.DailyHumidityReading, error) {
			return nil, errors.New("unexpected ListDailyHumidityReadingsByJob call")
		},
		insertEntry: func(_ context.Context, params *store.InsertDailyHumidityReadingParams) (*store.DailyHumidityReading, error) {
			if writes != nil {
				*writes++
			}
			return storedHumidityReading(params.LoggedDate, params.Readings), nil
		},
		replaceEntry: func(_ context.Context, params *store.ReplaceDailyHumidityReadingParams) (*store.DailyHumidityReading, error) {
			if writes != nil {
				*writes++
			}
			return storedHumidityReading(params.LoggedDate, params.Readings), nil
		},
		deleteEntry: func(context.Context, *store.DeleteDailyHumidityReadingParams) (int64, error) {
			return 0, errors.New("unexpected DeleteDailyHumidityReading call")
		},
	}
}

func validHumidityReadingParams() DailyHumidityReadingParams {
	return DailyHumidityReadingParams{
		LoggedDate: "2026-08-14",
		TimeZone:   "America/Denver",
		Readings:   emptyHumidityReadings(),
	}
}

func emptyHumidityReadings() json.RawMessage {
	return json.RawMessage(`{
		"affected_area":{},
		"unaffected_area":{},
		"outdoors":{},
		"dehumidifier_1":{},
		"dehumidifier_2":{},
		"ac_unit":{}
	}`)
}

func readingsWithAffectedArea(affectedArea string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{
		"affected_area":%s,
		"unaffected_area":{},
		"outdoors":{},
		"dehumidifier_1":{},
		"dehumidifier_2":{},
		"ac_unit":{}
	}`, affectedArea))
}

func storedHumidityReading(date pgtype.Date, readings json.RawMessage) *store.DailyHumidityReading {
	createdAt := time.Date(2026, 8, 14, 18, 0, 0, 0, time.UTC)
	return &store.DailyHumidityReading{
		ID:         mustPGUUID(humidityReadingsTestEntryID),
		JobID:      mustPGUUID(humidityReadingsTestJobID),
		LoggedDate: date,
		Readings:   readings,
		CreatedAt:  pgtype.Timestamptz{Time: createdAt, Valid: true},
		UpdatedAt:  pgtype.Timestamptz{Time: createdAt, Valid: true},
	}
}

func mustPGUUID(value string) pgtype.UUID {
	id := uuid.MustParse(value)
	return pgtype.UUID{Bytes: [16]byte(id), Valid: true}
}
