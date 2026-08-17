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
	moistureTestJobID    = "11111111-1111-1111-1111-111111111111"
	moistureTestTenantID = "22222222-2222-2222-2222-222222222222"
	moistureTestEntryID  = "33333333-3333-3333-3333-333333333333"
)

var moistureTestNow = time.Date(2026, 8, 15, 1, 0, 0, 0, time.UTC)

type fakeMoistureLogStore struct {
	getJob              func(context.Context, *store.GetJobParams) (*store.Job, error)
	updateWaterCategory func(context.Context, *store.UpdateJobWaterCategoryParams) (pgtype.Text, error)
	listEntries         func(context.Context, *store.ListDailyMoistureEntriesByJobParams) ([]*store.DailyMoistureEntry, error)
	insertEntry         func(context.Context, *store.InsertDailyMoistureEntryParams) (*store.DailyMoistureEntry, error)
	replaceEntry        func(context.Context, *store.ReplaceDailyMoistureEntryParams) (*store.DailyMoistureEntry, error)
	deleteEntry         func(context.Context, *store.DeleteDailyMoistureEntryParams) (int64, error)
}

func (f *fakeMoistureLogStore) GetJob(
	ctx context.Context,
	params *store.GetJobParams,
) (*store.Job, error) {
	return f.getJob(ctx, params)
}

func (f *fakeMoistureLogStore) UpdateJobWaterCategory(
	ctx context.Context,
	params *store.UpdateJobWaterCategoryParams,
) (pgtype.Text, error) {
	return f.updateWaterCategory(ctx, params)
}

func (f *fakeMoistureLogStore) ListDailyMoistureEntriesByJob(
	ctx context.Context,
	params *store.ListDailyMoistureEntriesByJobParams,
) ([]*store.DailyMoistureEntry, error) {
	return f.listEntries(ctx, params)
}

func (f *fakeMoistureLogStore) InsertDailyMoistureEntry(
	ctx context.Context,
	params *store.InsertDailyMoistureEntryParams,
) (*store.DailyMoistureEntry, error) {
	return f.insertEntry(ctx, params)
}

func (f *fakeMoistureLogStore) ReplaceDailyMoistureEntry(
	ctx context.Context,
	params *store.ReplaceDailyMoistureEntryParams,
) (*store.DailyMoistureEntry, error) {
	return f.replaceEntry(ctx, params)
}

func (f *fakeMoistureLogStore) DeleteDailyMoistureEntry(
	ctx context.Context,
	params *store.DeleteDailyMoistureEntryParams,
) (int64, error) {
	return f.deleteEntry(ctx, params)
}

func TestMoistureLogServiceValidatesDateInRequesterTimeZone(t *testing.T) {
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
			svc := NewMoistureLogService(fake, func() time.Time { return moistureTestNow })

			_, err := svc.CreateEntry(context.Background(), moistureTestJobID, moistureTestTenantID, DailyMoistureEntryParams{
				LoggedDate: tt.date,
				TimeZone:   tt.timeZone,
				Readings:   emptyMoistureReadings(),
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

func TestMoistureLogServiceRejectsInvalidDateAndTimeZoneBeforeWriting(t *testing.T) {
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
			svc := NewMoistureLogService(newEntryWritingFake(&writes), func() time.Time { return moistureTestNow })
			_, err := svc.CreateEntry(context.Background(), moistureTestJobID, moistureTestTenantID, DailyMoistureEntryParams{
				LoggedDate: tt.date,
				TimeZone:   tt.timeZone,
				Readings:   emptyMoistureReadings(),
			})
			require.ErrorIs(t, err, ErrValidation)
			assert.Zero(t, writes)
		})
	}
}

func TestMoistureLogServiceValidatesReadingsShapeBeforeWriting(t *testing.T) {
	tests := []struct {
		name     string
		readings json.RawMessage
		wantOK   bool
	}{
		{name: "date only document", readings: emptyMoistureReadings(), wantOK: true},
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
			svc := NewMoistureLogService(newEntryWritingFake(&writes), func() time.Time { return moistureTestNow })
			entry, err := svc.CreateEntry(context.Background(), moistureTestJobID, moistureTestTenantID, DailyMoistureEntryParams{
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

func TestMoistureLogServiceValidatesReadingBoundsAndPrecision(t *testing.T) {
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
			svc := NewMoistureLogService(newEntryWritingFake(&writes), func() time.Time { return moistureTestNow })
			_, err := svc.CreateEntry(context.Background(), moistureTestJobID, moistureTestTenantID, DailyMoistureEntryParams{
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

func TestMoistureLogServiceMapsStoreWriteErrors(t *testing.T) {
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
			fake.insertEntry = func(context.Context, *store.InsertDailyMoistureEntryParams) (*store.DailyMoistureEntry, error) {
				return nil, tt.err
			}
			svc := NewMoistureLogService(fake, func() time.Time { return moistureTestNow })
			_, err := svc.CreateEntry(context.Background(), moistureTestJobID, moistureTestTenantID, validMoistureEntryParams())
			require.ErrorIs(t, err, tt.wantErr)
			if errors.Is(tt.err, unique) {
				assert.Contains(t, err.Error(), "2026-08-14")
			}
		})

		t.Run("replace "+tt.name, func(t *testing.T) {
			fake := newEntryWritingFake(nil)
			fake.replaceEntry = func(context.Context, *store.ReplaceDailyMoistureEntryParams) (*store.DailyMoistureEntry, error) {
				return nil, tt.err
			}
			svc := NewMoistureLogService(fake, func() time.Time { return moistureTestNow })
			_, err := svc.ReplaceEntry(
				context.Background(), moistureTestJobID, moistureTestEntryID,
				moistureTestTenantID, validMoistureEntryParams(),
			)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestMoistureLogServiceGetReturnsCanonicalEmptyLog(t *testing.T) {
	fake := newEntryWritingFake(nil)
	fake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
		return &store.Job{ID: mustPGUUID(moistureTestJobID)}, nil
	}
	fake.listEntries = func(context.Context, *store.ListDailyMoistureEntriesByJobParams) ([]*store.DailyMoistureEntry, error) {
		return nil, nil
	}
	svc := NewMoistureLogService(fake, func() time.Time { return moistureTestNow })

	log, err := svc.Get(context.Background(), moistureTestJobID, moistureTestTenantID)

	require.NoError(t, err)
	assert.Equal(t, moistureTestJobID, log.JobID)
	assert.Nil(t, log.WaterCategory)
	assert.Zero(t, log.EntryCount)
	assert.Nil(t, log.LatestLoggedDate)
	assert.NotNil(t, log.Entries)
	assert.Empty(t, log.Entries)
}

func newEntryWritingFake(writes *int) *fakeMoistureLogStore {
	return &fakeMoistureLogStore{
		getJob: func(context.Context, *store.GetJobParams) (*store.Job, error) {
			return nil, errors.New("unexpected GetJob call")
		},
		updateWaterCategory: func(context.Context, *store.UpdateJobWaterCategoryParams) (pgtype.Text, error) {
			return pgtype.Text{}, errors.New("unexpected UpdateJobWaterCategory call")
		},
		listEntries: func(context.Context, *store.ListDailyMoistureEntriesByJobParams) ([]*store.DailyMoistureEntry, error) {
			return nil, errors.New("unexpected ListDailyMoistureEntriesByJob call")
		},
		insertEntry: func(_ context.Context, params *store.InsertDailyMoistureEntryParams) (*store.DailyMoistureEntry, error) {
			if writes != nil {
				*writes++
			}
			return storedMoistureEntry(params.LoggedDate, params.Readings), nil
		},
		replaceEntry: func(_ context.Context, params *store.ReplaceDailyMoistureEntryParams) (*store.DailyMoistureEntry, error) {
			if writes != nil {
				*writes++
			}
			return storedMoistureEntry(params.LoggedDate, params.Readings), nil
		},
		deleteEntry: func(context.Context, *store.DeleteDailyMoistureEntryParams) (int64, error) {
			return 0, errors.New("unexpected DeleteDailyMoistureEntry call")
		},
	}
}

func validMoistureEntryParams() DailyMoistureEntryParams {
	return DailyMoistureEntryParams{
		LoggedDate: "2026-08-14",
		TimeZone:   "America/Denver",
		Readings:   emptyMoistureReadings(),
	}
}

func emptyMoistureReadings() json.RawMessage {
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

func storedMoistureEntry(date pgtype.Date, readings json.RawMessage) *store.DailyMoistureEntry {
	createdAt := time.Date(2026, 8, 14, 18, 0, 0, 0, time.UTC)
	return &store.DailyMoistureEntry{
		ID:         mustPGUUID(moistureTestEntryID),
		JobID:      mustPGUUID(moistureTestJobID),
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
