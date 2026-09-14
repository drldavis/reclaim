package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	moistureTestJobID    = "11111111-1111-1111-1111-111111111111"
	moistureTestRoomID   = "22222222-2222-2222-2222-222222222222"
	moistureTestTenantID = "33333333-3333-3333-3333-333333333333"
	moistureTestRowOneID = "44444444-4444-4444-8444-444444444444"
	moistureTestRowTwoID = "55555555-5555-4555-8555-555555555555"
)

var moistureTestNow = time.Date(2026, 8, 15, 1, 0, 0, 0, time.UTC)

type memoryMoistureReadingsStore struct {
	document  json.RawMessage
	getErr    error
	mutateErr error
}

func (s *memoryMoistureReadingsStore) Get(
	context.Context,
	store.RoomMoistureReadingsScope,
) (json.RawMessage, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return append(json.RawMessage(nil), s.document...), nil
}

func (s *memoryMoistureReadingsStore) Mutate(
	_ context.Context,
	_ store.RoomMoistureReadingsScope,
	mutation func(json.RawMessage) (json.RawMessage, bool, error),
) (json.RawMessage, error) {
	if s.mutateErr != nil {
		return nil, s.mutateErr
	}
	next, changed, err := mutation(append(json.RawMessage(nil), s.document...))
	if err != nil {
		return nil, err
	}
	if changed {
		s.document = append(json.RawMessage(nil), next...)
	}
	return append(json.RawMessage(nil), s.document...), nil
}

func TestMoistureReadingsServiceReturnsCanonicalHistory(t *testing.T) {
	t.Run("empty history", func(t *testing.T) {
		svc := newMoistureReadingsTestService(&memoryMoistureReadingsStore{document: json.RawMessage(`{}`)})

		history, err := svc.Get(context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID)

		require.NoError(t, err)
		assert.Equal(t, moistureTestRoomID, history.RoomID)
		assert.Zero(t, history.DayCount)
		assert.Nil(t, history.LatestLoggedDate)
		assert.NotNil(t, history.Days)
		assert.Empty(t, history.Days)
	})

	t.Run("newest first with duplicate materials and stable row order", func(t *testing.T) {
		p12 := json.Number("12")
		p25 := json.Number("25.5")
		stored := &memoryMoistureReadingsStore{document: json.RawMessage(`{
			"2026-08-12":[
				{"id":"` + moistureTestRowOneID + `","material":"Drywall","percentage":12},
				{"id":"` + moistureTestRowTwoID + `","material":"Drywall","percentage":null}
			],
			"2026-08-14":[
				{"id":"66666666-6666-4666-8666-666666666666","material":"Stud","percentage":25.5}
			]
		}`)}
		svc := newMoistureReadingsTestService(stored)

		history, err := svc.Get(context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID)

		require.NoError(t, err)
		require.Len(t, history.Days, 2)
		assert.Equal(t, "2026-08-14", history.Days[0].LoggedDate)
		assert.Equal(t, "2026-08-12", history.Days[1].LoggedDate)
		assert.Equal(t, &p25, history.Days[0].Readings[0].Percentage)
		assert.Equal(t, []string{"Drywall", "Drywall"}, []string{
			history.Days[1].Readings[0].Material,
			history.Days[1].Readings[1].Material,
		})
		assert.Equal(t, moistureTestRowOneID, history.Days[1].Readings[0].ID)
		assert.Equal(t, &p12, history.Days[1].Readings[0].Percentage)
		assert.Nil(t, history.Days[1].Readings[1].Percentage)
		require.NotNil(t, history.LatestLoggedDate)
		assert.Equal(t, "2026-08-14", *history.LatestLoggedDate)
	})
}

func TestMoistureReadingsServiceReplaceDayCanonicalizesCompleteDay(t *testing.T) {
	stored := &memoryMoistureReadingsStore{document: json.RawMessage(`{
		"2026-08-14":[
			{"id":"` + moistureTestRowOneID + `","material":"Old material","percentage":40},
			{"id":"` + moistureTestRowTwoID + `","material":"Removed material","percentage":50}
		]
	}`)}
	svc := newMoistureReadingsTestService(stored)

	day, err := svc.ReplaceDay(
		context.Background(),
		moistureTestJobID,
		moistureTestRoomID,
		moistureTestTenantID,
		"2026-08-14",
		MoistureReadingDayParams{
			TimeZone: "America/Denver",
			Readings: json.RawMessage(`[
				{"id":"` + moistureTestRowOneID + `","material":"  Drywall  ","percentage":null},
				{"id":"77777777-7777-4777-8777-777777777777","material":"Drywall","percentage":12.25}
			]`),
		},
	)

	require.NoError(t, err)
	require.Len(t, day.Readings, 2)
	assert.Equal(t, moistureTestRowOneID, day.Readings[0].ID)
	assert.Equal(t, "Drywall", day.Readings[0].Material)
	assert.Nil(t, day.Readings[0].Percentage)
	assert.Equal(t, "Drywall", day.Readings[1].Material)
	assert.Equal(t, "12.25", day.Readings[1].Percentage.String())

	history, err := svc.Get(context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID)
	require.NoError(t, err)
	require.Len(t, history.Days, 1)
	assert.Equal(t, *day, history.Days[0])
	for _, reading := range history.Days[0].Readings {
		assert.NotEqual(t, moistureTestRowTwoID, reading.ID)
	}
}

func TestMoistureReadingsServiceValidatesDateInRequesterTimeZone(t *testing.T) {
	tests := []struct {
		name     string
		date     string
		timeZone string
		wantOK   bool
	}{
		{name: "requester current date", date: "2026-08-14", timeZone: "America/Denver", wantOK: true},
		{name: "past date", date: "2026-08-13", timeZone: "America/Denver", wantOK: true},
		{name: "future in requester zone", date: "2026-08-15", timeZone: "America/Denver"},
		{name: "current elsewhere", date: "2026-08-15", timeZone: "Asia/Tokyo", wantOK: true},
		{name: "missing timezone", date: "2026-08-14"},
		{name: "server local timezone", date: "2026-08-14", timeZone: "Local"},
		{name: "unknown timezone", date: "2026-08-14", timeZone: "Not/A_Zone"},
		{name: "malformed date", date: "08/14/2026", timeZone: "UTC"},
		{name: "impossible date", date: "2026-02-30", timeZone: "UTC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stored := &memoryMoistureReadingsStore{document: json.RawMessage(`{}`)}
			svc := newMoistureReadingsTestService(stored)
			_, err := svc.ReplaceDay(
				context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID,
				tt.date, MoistureReadingDayParams{TimeZone: tt.timeZone, Readings: validMoistureReadings()},
			)
			if tt.wantOK {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, ErrValidation)
			history, getErr := svc.Get(context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID)
			require.NoError(t, getErr)
			assert.Empty(t, history.Days)
		})
	}
}

func TestMoistureReadingsServiceValidatesRows(t *testing.T) {
	tests := []struct {
		name        string
		readings    json.RawMessage
		wantOK      bool
		wantMessage string
	}{
		{name: "explicit null", readings: validMoistureReadings(), wantOK: true},
		{name: "bounds and two decimals", readings: moistureReadingArray(moistureTestRowOneID, "Drywall", "100.00"), wantOK: true},
		{name: "zero", readings: moistureReadingArray(moistureTestRowOneID, "Drywall", "0"), wantOK: true},
		{name: "missing percentage", readings: json.RawMessage(`[{"id":"` + moistureTestRowOneID + `","material":"Drywall"}]`)},
		{name: "unknown field", readings: json.RawMessage(`[{"id":"` + moistureTestRowOneID + `","material":"Drywall","percentage":1,"note":"x"}]`)},
		{name: "malformed UUID", readings: moistureReadingArray("not-a-uuid", "Drywall", "1")},
		{name: "duplicate UUID", readings: json.RawMessage(`[
			{"id":"` + moistureTestRowOneID + `","material":"Drywall","percentage":1},
			{"id":"` + moistureTestRowOneID + `","material":"Stud","percentage":2}
		]`)},
		{name: "blank material", readings: moistureReadingArray(moistureTestRowOneID, "   ", "1")},
		{name: "numeric string", readings: moistureReadingArray(moistureTestRowOneID, "Drywall", `"12"`)},
		{name: "below zero", readings: moistureReadingArray(moistureTestRowOneID, "Drywall", "-0.01"), wantMessage: "percentage must be between 0 and 100"},
		{name: "above one hundred", readings: moistureReadingArray(moistureTestRowOneID, "Drywall", "100.01")},
		{name: "exponent", readings: moistureReadingArray(moistureTestRowOneID, "Drywall", "1e1")},
		{name: "excess precision", readings: moistureReadingArray(moistureTestRowOneID, "Drywall", "12.345")},
		{name: "empty array", readings: json.RawMessage(`[]`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stored := &memoryMoistureReadingsStore{document: json.RawMessage(`{}`)}
			svc := newMoistureReadingsTestService(stored)
			_, err := svc.ReplaceDay(
				context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID,
				"2026-08-14", MoistureReadingDayParams{TimeZone: "UTC", Readings: tt.readings},
			)
			if tt.wantOK {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, ErrValidation)
			if tt.wantMessage != "" {
				require.ErrorContains(t, err, tt.wantMessage)
			}
			history, getErr := svc.Get(context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID)
			require.NoError(t, getErr)
			assert.Empty(t, history.Days)
		})
	}
}

func TestMoistureReadingsServiceRejectsCrossDateRowIDConflictWithoutChangingHistory(t *testing.T) {
	stored := &memoryMoistureReadingsStore{document: json.RawMessage(`{
		"2026-08-12":[{"id":"` + moistureTestRowOneID + `","material":"Drywall","percentage":10}]
	}`)}
	svc := newMoistureReadingsTestService(stored)

	_, err := svc.ReplaceDay(
		context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID,
		"2026-08-14", MoistureReadingDayParams{
			TimeZone: "UTC",
			Readings: moistureReadingArray(moistureTestRowOneID, "Stud", "20"),
		},
	)

	require.ErrorIs(t, err, ErrConflict)
	history, getErr := svc.Get(context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID)
	require.NoError(t, getErr)
	require.Len(t, history.Days, 1)
	assert.Equal(t, "2026-08-12", history.Days[0].LoggedDate)
	assert.Equal(t, "Drywall", history.Days[0].Readings[0].Material)
}

func TestMoistureReadingsServiceDoesNotOverwriteCorruptStoredDocuments(t *testing.T) {
	invalidDocuments := []json.RawMessage{
		json.RawMessage(`{"not-a-date":[]}`),
		json.RawMessage(`{"2026-08-12":[]}`),
		json.RawMessage(`{"2026-08-12":[{"id":"` + moistureTestRowOneID + `","material":" Drywall","percentage":10}]}`),
		json.RawMessage(`{"2026-08-12":[{"id":"` + moistureTestRowOneID + `","material":"Drywall","percentage":10,"extra":true}]}`),
	}

	for index, document := range invalidDocuments {
		t.Run(string(rune('A'+index)), func(t *testing.T) {
			stored := &memoryMoistureReadingsStore{document: document}
			svc := newMoistureReadingsTestService(stored)

			_, getErr := svc.Get(context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID)
			require.Error(t, getErr)
			require.NotErrorIs(t, getErr, ErrValidation)

			_, replaceErr := svc.ReplaceDay(
				context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID,
				"2026-08-14", MoistureReadingDayParams{TimeZone: "UTC", Readings: validMoistureReadings()},
			)
			require.Error(t, replaceErr)
			require.NotErrorIs(t, replaceErr, ErrValidation)
			assert.JSONEq(t, string(document), string(stored.document))
		})
	}
}

func TestMoistureReadingsServiceDeletesExactlyOneDayAndIsIdempotent(t *testing.T) {
	stored := &memoryMoistureReadingsStore{document: json.RawMessage(`{
		"2026-08-12":[{"id":"` + moistureTestRowOneID + `","material":"Drywall","percentage":10}],
		"2026-08-14":[{"id":"` + moistureTestRowTwoID + `","material":"Stud","percentage":20}]
	}`)}
	svc := newMoistureReadingsTestService(stored)

	require.NoError(t, svc.DeleteDay(
		context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID, "2026-08-14",
	))
	require.NoError(t, svc.DeleteDay(
		context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID, "2026-08-14",
	))

	history, err := svc.Get(context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID)
	require.NoError(t, err)
	require.Len(t, history.Days, 1)
	assert.Equal(t, "2026-08-12", history.Days[0].LoggedDate)
}

func TestMoistureReadingsServiceHidesInvalidAndInaccessibleScopes(t *testing.T) {
	tests := []struct {
		name     string
		jobID    string
		roomID   string
		tenantID string
		storeErr error
	}{
		{name: "invalid job", jobID: "bad", roomID: moistureTestRoomID, tenantID: moistureTestTenantID},
		{name: "invalid room", jobID: moistureTestJobID, roomID: "bad", tenantID: moistureTestTenantID},
		{name: "invalid tenant", jobID: moistureTestJobID, roomID: moistureTestRoomID, tenantID: "bad"},
		{name: "inaccessible room", jobID: moistureTestJobID, roomID: moistureTestRoomID, tenantID: moistureTestTenantID, storeErr: pgx.ErrNoRows},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stored := &memoryMoistureReadingsStore{document: json.RawMessage(`{}`), getErr: tt.storeErr}
			svc := newMoistureReadingsTestService(stored)
			_, err := svc.Get(context.Background(), tt.jobID, tt.roomID, tt.tenantID)
			require.ErrorIs(t, err, ErrNotFound)
		})
	}

	unavailable := errors.New("database unavailable")
	svc := newMoistureReadingsTestService(&memoryMoistureReadingsStore{
		document:  json.RawMessage(`{}`),
		mutateErr: unavailable,
	})
	_, err := svc.ReplaceDay(
		context.Background(), moistureTestJobID, moistureTestRoomID, moistureTestTenantID,
		"2026-08-14", MoistureReadingDayParams{TimeZone: "UTC", Readings: validMoistureReadings()},
	)
	require.ErrorIs(t, err, unavailable)
}

func newMoistureReadingsTestService(stored *memoryMoistureReadingsStore) *MoistureReadingsService {
	return NewMoistureReadingsService(stored, func() time.Time { return moistureTestNow })
}

func validMoistureReadings() json.RawMessage {
	return moistureReadingArray(moistureTestRowOneID, "Drywall", "null")
}

func moistureReadingArray(id, material, percentage string) json.RawMessage {
	encodedMaterial, _ := json.Marshal(material)
	return json.RawMessage(`[{"id":"` + id + `","material":` + string(encodedMaterial) + `,"percentage":` + percentage + `}]`)
}
