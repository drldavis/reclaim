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
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	jobReportTestJobID      = "11111111-1111-1111-1111-111111111111"
	jobReportTestTenantID   = "22222222-2222-2222-2222-222222222222"
	jobReportTestTenantName = "Acme Restoration"
	jobReportTestOtherID    = "44444444-4444-4444-4444-444444444444"
)

var jobReportTestNow = time.Date(2026, 9, 1, 18, 30, 0, 0, time.UTC)

type jobReportFakeStore struct {
	job       *store.Job
	rooms     []*store.ListRoomsByJobRow
	lineItems []*store.LineItem
	images    []*store.Image
	readings  []*store.DailyHumidityReading
	tenant    *store.Tenant
	pending   int64
	getJob    func(context.Context, *store.GetJobParams) (*store.Job, error)
}

func (f *jobReportFakeStore) GetJob(ctx context.Context, arg *store.GetJobParams) (*store.Job, error) {
	if f.getJob != nil {
		return f.getJob(ctx, arg)
	}
	if f.job == nil || arg.ID != f.job.ID || arg.TenantID != f.job.TenantID {
		return nil, pgx.ErrNoRows
	}
	return f.job, nil
}

func (f *jobReportFakeStore) ListLineItemsByJob(_ context.Context, arg *store.ListLineItemsByJobParams) ([]*store.LineItem, error) {
	if f.job == nil || arg.JobID != f.job.ID || arg.TenantID != f.job.TenantID {
		return nil, pgx.ErrNoRows
	}
	return f.lineItems, nil
}

func (f *jobReportFakeStore) ListRoomsByJob(_ context.Context, arg *store.ListRoomsByJobParams) ([]*store.ListRoomsByJobRow, error) {
	if f.job == nil || arg.JobID != f.job.ID || arg.TenantID != f.job.TenantID {
		return nil, pgx.ErrNoRows
	}
	return f.rooms, nil
}

func (f *jobReportFakeStore) ListImagesForJobReport(_ context.Context, arg *store.ListImagesForJobReportParams) ([]*store.Image, error) {
	if f.job == nil || arg.JobID != f.job.ID || arg.TenantID != f.job.TenantID {
		return nil, pgx.ErrNoRows
	}
	return f.images, nil
}

func (f *jobReportFakeStore) CountRecentPendingImagesByJob(
	_ context.Context,
	arg *store.CountRecentPendingImagesByJobParams,
) (int64, error) {
	if f.job == nil || arg.JobID != f.job.ID || arg.TenantID != f.job.TenantID {
		return 0, pgx.ErrNoRows
	}
	return f.pending, nil
}

func (f *jobReportFakeStore) ListDailyHumidityReadingsByJob(_ context.Context, arg *store.ListDailyHumidityReadingsByJobParams) ([]*store.DailyHumidityReading, error) {
	if f.job == nil || arg.JobID != f.job.ID || arg.TenantID != f.job.TenantID {
		return nil, pgx.ErrNoRows
	}
	return f.readings, nil
}

func (f *jobReportFakeStore) GetTenant(_ context.Context, id pgtype.UUID) (*store.Tenant, error) {
	if f.tenant == nil || id != f.tenant.ID {
		return nil, errors.New("tenant not found")
	}
	return f.tenant, nil
}

func TestJobReportCompositionEmptyJob(t *testing.T) {
	svc, _ := newJobReportTestService(
		`[{"id":"33333333-3333-3333-3333-333333333331","name":"Living Room"},{"id":"33333333-3333-3333-3333-333333333332","name":"Kitchen"}]`,
		nil, nil, nil,
	)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	assert.Equal(t, jobReportTestJobID, composition.JobID)
	assert.Equal(t, "job-11111111-job-report.pdf", composition.Filename)
	assert.Equal(t, jobReportTestTenantName, composition.TenantName)
	assert.Equal(t, "Sep 1, 2026 6:30 PM UTC", composition.GeneratedAtLocal)
	assert.Equal(t, jobReportTestNow.UTC(), composition.GeneratedAt)
	assert.Equal(t, "Living Room, Kitchen", composition.JobDetails.RoomNames)
	assert.True(t, composition.DemoSheet.IsEmpty)
	assert.Empty(t, composition.DemoSheet.JobLevelItems)
	assert.Len(t, composition.DemoSheet.Rooms, 2)
	assert.True(t, composition.DemoSheet.Rooms[0].IsEmpty)
	assert.Nil(t, composition.Photos)
	assert.Nil(t, composition.HumidityReadings)
}

func TestJobReportCompositionBlocksRecentPendingPhotos(t *testing.T) {
	svc, fakeStore := newJobReportTestService(`[]`, nil, nil, nil)
	fakeStore.pending = 2

	composition, err := svc.Compose(
		context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC",
	)

	require.ErrorIs(t, err, ErrConflict)
	assert.ErrorContains(t, err, "waiting for 2 photo uploads")
	assert.Nil(t, composition)
}

func TestJobReportCompositionJobDetails(t *testing.T) {
	svc, fakeStore := newJobReportTestService(`[]`, nil, nil, nil)
	fakeStore.job.InsuredFirstName = pgtype.Text{String: "First", Valid: true}
	fakeStore.job.InsuredLastName = pgtype.Text{String: "Last", Valid: true}
	fakeStore.job.InsuredPhone = pgtype.Text{String: "555-0100", Valid: true}
	fakeStore.job.InsuredEmail = pgtype.Text{String: "first@example.com", Valid: true}
	fakeStore.job.PropertyAddress = pgtype.Text{String: "123 Main St", Valid: true}
	fakeStore.job.InsuranceCompany = pgtype.Text{String: "InsureCo", Valid: true}
	fakeStore.job.PolicyNumber = pgtype.Text{String: "POL-123", Valid: true}
	fakeStore.job.ClaimNumber = pgtype.Text{String: "CLM-456", Valid: true}
	fakeStore.job.AdjusterName = pgtype.Text{String: "Jane Doe", Valid: true}
	fakeStore.job.AdjusterPhone = pgtype.Text{String: "555-1234", Valid: true}
	fakeStore.job.DateOfLoss = pgtype.Date{Time: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), Valid: true}
	fakeStore.job.DateStarted = pgtype.Date{Time: time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC), Valid: true}
	fakeStore.job.Status = "completed"
	fakeStore.job.WaterCategory = pgtype.Text{String: "cat_2", Valid: true}

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	assert.Equal(t, "First Last", composition.JobDetails.InsuredName)
	assert.Equal(t, "555-0100", composition.JobDetails.InsuredPhone)
	assert.Equal(t, "first@example.com", composition.JobDetails.InsuredEmail)
	assert.Equal(t, "123 Main St", composition.JobDetails.PropertyAddress)
	assert.Equal(t, "InsureCo", composition.JobDetails.InsuranceCompany)
	assert.Equal(t, "POL-123", composition.JobDetails.PolicyNumber)
	assert.Equal(t, "CLM-456", composition.JobDetails.ClaimNumber)
	assert.Equal(t, "Jane Doe", composition.JobDetails.AdjusterName)
	assert.Equal(t, "555-1234", composition.JobDetails.AdjusterPhone)
	assert.Equal(t, "August 1, 2026", composition.JobDetails.DateOfLoss)
	assert.Equal(t, "August 5, 2026", composition.JobDetails.DateStarted)
	assert.Equal(t, "Completed", composition.JobDetails.Status)
	assert.Equal(t, "CAT 2", composition.JobDetails.WaterCategory)
}

func TestJobReportCompositionMissingJobDetailsUseEmDash(t *testing.T) {
	svc, fakeStore := newJobReportTestService(`[]`, nil, nil, nil)
	fakeStore.job.Status = ""

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.InsuredName)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.InsuredPhone)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.InsuredEmail)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.PropertyAddress)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.InsuranceCompany)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.PolicyNumber)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.ClaimNumber)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.AdjusterName)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.AdjusterPhone)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.DateOfLoss)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.DateStarted)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.Status)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.WaterCategory)
	assert.Equal(t, jobReportMissingValue, composition.JobDetails.RoomNames)
}

func TestJobReportDemoSheetOrdering(t *testing.T) {
	svc, _ := newJobReportTestService(
		`[{"id":"33333333-3333-3333-3333-333333333331","name":"Living Room"},{"id":"33333333-3333-3333-3333-333333333332","name":"Kitchen"}]`,
		[]*store.LineItem{
			jobReportLineItem("Carpet", `{"33333333-3333-3333-3333-333333333331":{"count":"24"},"job":{"count":"1"}}`),
			jobReportLineItem("Drywall", `{"33333333-3333-3333-3333-333333333332":{"count":"12"}}`),
			jobReportLineItem("After Hours", `{"job":{"booleans":{"After Hours":true}}}`),
		},
		nil, nil,
	)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	require.Len(t, composition.DemoSheet.JobLevelItems, 2)
	assert.Equal(t, "Carpet", composition.DemoSheet.JobLevelItems[0].Name)
	assert.Equal(t, "1", composition.DemoSheet.JobLevelItems[0].Value)
	assert.Equal(t, "After Hours", composition.DemoSheet.JobLevelItems[1].Name)
	assert.Equal(t, "After Hours", composition.DemoSheet.JobLevelItems[1].Value)

	require.Len(t, composition.DemoSheet.Rooms, 2)
	assert.Equal(t, "Living Room", composition.DemoSheet.Rooms[0].Name)
	assert.Equal(t, "Kitchen", composition.DemoSheet.Rooms[1].Name)
	require.Len(t, composition.DemoSheet.Rooms[0].Items, 1)
	assert.Equal(t, "Carpet", composition.DemoSheet.Rooms[0].Items[0].Name)
	assert.Equal(t, "24", composition.DemoSheet.Rooms[0].Items[0].Value)
	require.Len(t, composition.DemoSheet.Rooms[1].Items, 1)
	assert.Equal(t, "Drywall", composition.DemoSheet.Rooms[1].Items[0].Name)
	assert.Equal(t, "12", composition.DemoSheet.Rooms[1].Items[0].Value)
	assert.False(t, composition.DemoSheet.IsEmpty)
}

func TestJobReportDemoSheetEmptyRoomRemainsVisible(t *testing.T) {
	svc, _ := newJobReportTestService(
		`[{"id":"33333333-3333-3333-3333-333333333331","name":"Empty Room"},{"id":"33333333-3333-3333-3333-333333333332","name":"Used Room"}]`,
		[]*store.LineItem{
			jobReportLineItem("Item", `{"33333333-3333-3333-3333-333333333332":{"count":"1"}}`),
		},
		nil, nil,
	)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	require.Len(t, composition.DemoSheet.Rooms, 2)
	assert.Equal(t, "Empty Room", composition.DemoSheet.Rooms[0].Name)
	assert.True(t, composition.DemoSheet.Rooms[0].IsEmpty)
	assert.Equal(t, "Used Room", composition.DemoSheet.Rooms[1].Name)
	assert.False(t, composition.DemoSheet.Rooms[1].IsEmpty)
}

func TestJobReportPhotoGroupingAndOrdering(t *testing.T) {
	augustFourthMorning := time.Date(2026, 8, 4, 10, 0, 0, 0, time.UTC)
	augustFourthAfternoon := time.Date(2026, 8, 4, 14, 0, 0, 0, time.UTC)
	augustFifth := time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC)

	svc, _ := newJobReportTestService(
		`[{"id":"33333333-3333-3333-3333-333333333331","name":"Kitchen"},{"id":"33333333-3333-3333-3333-333333333332","name":"Bath"}]`,
		nil,
		[]*store.Image{
			jobReportImage("33333333-3333-3333-3333-333333333331", "kitchen-later.jpg", "image/jpeg", augustFifth),
			jobReportImage("33333333-3333-3333-3333-333333333331", "kitchen-early.jpg", "image/jpeg", augustFourthMorning),
			jobReportImage("33333333-3333-3333-3333-333333333332", "bath.jpg", "image/jpeg", augustFourthAfternoon),
		},
		nil,
	)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	require.NotNil(t, composition.Photos)
	assert.Equal(t, 3, composition.Photos.Count)
	assert.False(t, composition.Photos.LargeReport)
	require.Len(t, composition.Photos.Groups, 3)

	assert.Equal(t, "Kitchen", composition.Photos.Groups[0].RoomName)
	assert.Equal(t, "August 4, 2026", composition.Photos.Groups[0].Date)
	require.Len(t, composition.Photos.Groups[0].Photos, 1)
	assert.Equal(t, "kitchen-early.jpg", composition.Photos.Groups[0].Photos[0].ObjectKey)

	assert.Equal(t, "Kitchen", composition.Photos.Groups[1].RoomName)
	assert.Equal(t, "August 5, 2026", composition.Photos.Groups[1].Date)
	require.Len(t, composition.Photos.Groups[1].Photos, 1)
	assert.Equal(t, "kitchen-later.jpg", composition.Photos.Groups[1].Photos[0].ObjectKey)

	assert.Equal(t, "Bath", composition.Photos.Groups[2].RoomName)
	assert.Equal(t, "August 4, 2026", composition.Photos.Groups[2].Date)
	require.Len(t, composition.Photos.Groups[2].Photos, 1)
	assert.Equal(t, "bath.jpg", composition.Photos.Groups[2].Photos[0].ObjectKey)

	// Global photo sequence across the whole section.
	sequences := make([]int, 0, 3)
	for _, group := range composition.Photos.Groups {
		for _, photo := range group.Photos {
			sequences = append(sequences, photo.Sequence)
		}
	}
	assert.Equal(t, []int{1, 2, 3}, sequences)
}

func TestJobReportPhotoGroupingRejectsUnknownRoom(t *testing.T) {
	svc, _ := newJobReportTestService(
		`[{"id":"33333333-3333-3333-3333-333333333331","name":"Kitchen"}]`,
		nil,
		[]*store.Image{
			jobReportImage("33333333-3333-3333-3333-333333333339", "orphan.jpg", "image/jpeg", time.Now()),
		},
		nil,
	)

	_, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "references unknown room")
}

func TestJobReportPhotoGroupingUsesDeviceTimeZone(t *testing.T) {
	createdAt := time.Date(2026, 8, 5, 0, 30, 0, 0, time.UTC)

	svc, _ := newJobReportTestService(
		`[{"id":"room","name":"Room"}]`,
		nil,
		[]*store.Image{
			jobReportImage("room", "evening.jpg", "image/jpeg", createdAt),
		},
		nil,
	)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "America/Denver")

	require.NoError(t, err)
	require.NotNil(t, composition.Photos)
	assert.Equal(t, "August 4, 2026", composition.Photos.Groups[0].Date)
	assert.Equal(t, "Sep 1, 2026 12:30 PM MDT", composition.GeneratedAtLocal)
}

func TestJobReportPhotoLargeReportFlag(t *testing.T) {
	var images []*store.Image
	for i := 0; i < 10; i++ {
		images = append(images, jobReportImage("room", fmt.Sprintf("photo-%d.jpg", i), "image/jpeg", time.Now()))
	}
	svc, _ := newJobReportTestService(`[{"id":"room","name":"Room"}]`, nil, images, nil)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	require.NotNil(t, composition.Photos)
	assert.True(t, composition.Photos.LargeReport)
}

func TestJobReportHumidityReadingsFiltering(t *testing.T) {
	dateOnlyReadings := emptyHumidityReadings()
	numericReadings := json.RawMessage(`{
		"affected_area":{"relative_humidity":55},
		"unaffected_area":{},
		"outdoors":{},
		"dehumidifier_1":{},
		"dehumidifier_2":{},
		"ac_unit":{}
	}`)

	svc, _ := newJobReportTestService(
		`[]`,
		nil, nil,
		[]*store.DailyHumidityReading{
			jobReportReading("2026-08-15", dateOnlyReadings),
			jobReportReading("2026-08-14", numericReadings),
			jobReportReading("2026-08-13", dateOnlyReadings),
		},
	)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	require.NotNil(t, composition.HumidityReadings)
	assert.Equal(t, 1, composition.HumidityReadings.Count)
	require.Len(t, composition.HumidityReadings.Entries, 1)
	assert.Equal(t, "August 14, 2026", composition.HumidityReadings.Entries[0].LoggedDate)
	require.Len(t, composition.HumidityReadings.Entries[0].Rows, 6)
	assert.Equal(t, "Affected Area", composition.HumidityReadings.Entries[0].Rows[0].Location)
	assert.Equal(t, "55", composition.HumidityReadings.Entries[0].Rows[0].RelativeHumidity)
}

func TestJobReportHumidityReadingsOmittedWhenAllDateOnly(t *testing.T) {
	svc, _ := newJobReportTestService(
		`[]`,
		nil, nil,
		[]*store.DailyHumidityReading{
			jobReportReading("2026-08-14", emptyHumidityReadings()),
		},
	)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	assert.Nil(t, composition.HumidityReadings)
}

func TestJobReportHumidityReadingsPreserveNumericZero(t *testing.T) {
	zeroReadings := json.RawMessage(`{
		"affected_area":{"relative_humidity":0},
		"unaffected_area":{},
		"outdoors":{},
		"dehumidifier_1":{},
		"dehumidifier_2":{},
		"ac_unit":{}
	}`)

	svc, _ := newJobReportTestService(
		`[]`,
		nil, nil,
		[]*store.DailyHumidityReading{
			jobReportReading("2026-08-14", zeroReadings),
		},
	)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	require.NotNil(t, composition.HumidityReadings)
	assert.Equal(t, 1, composition.HumidityReadings.Count)
	require.Len(t, composition.HumidityReadings.Entries, 1)
	require.Len(t, composition.HumidityReadings.Entries[0].Rows, 6)
	assert.Equal(t, "Affected Area", composition.HumidityReadings.Entries[0].Rows[0].Location)
	assert.Equal(t, "0", composition.HumidityReadings.Entries[0].Rows[0].RelativeHumidity)
}

func TestJobReportPhotoIntraDateOrdering(t *testing.T) {
	augustFourthMorning := time.Date(2026, 8, 4, 10, 0, 0, 0, time.UTC)
	augustFourthNoon := time.Date(2026, 8, 4, 12, 0, 0, 0, time.UTC)
	augustFourthEvening := time.Date(2026, 8, 4, 14, 0, 0, 0, time.UTC)

	svc, _ := newJobReportTestService(
		`[{"id":"room","name":"Room"}]`,
		nil,
		[]*store.Image{
			jobReportImage("room", "evening.jpg", "image/jpeg", augustFourthEvening),
			jobReportImage("room", "morning.jpg", "image/jpeg", augustFourthMorning),
			jobReportImage("room", "noon.jpg", "image/jpeg", augustFourthNoon),
		},
		nil,
	)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	require.NotNil(t, composition.Photos)
	require.Len(t, composition.Photos.Groups, 1)
	require.Len(t, composition.Photos.Groups[0].Photos, 3)
	assert.Equal(t, "morning.jpg", composition.Photos.Groups[0].Photos[0].ObjectKey)
	assert.Equal(t, "noon.jpg", composition.Photos.Groups[0].Photos[1].ObjectKey)
	assert.Equal(t, "evening.jpg", composition.Photos.Groups[0].Photos[2].ObjectKey)
	assert.Equal(t, []int{1, 2, 3}, []int{
		composition.Photos.Groups[0].Photos[0].Sequence,
		composition.Photos.Groups[0].Photos[1].Sequence,
		composition.Photos.Groups[0].Photos[2].Sequence,
	})
}

func TestJobReportPhotoTieBreakOrdering(t *testing.T) {
	sameTime := time.Date(2026, 8, 4, 12, 0, 0, 0, time.UTC)

	svc, _ := newJobReportTestService(
		`[{"id":"room","name":"Room"}]`,
		nil,
		[]*store.Image{
			jobReportImage("room", "b.jpg", "image/jpeg", sameTime),
			jobReportImage("room", "a.jpg", "image/jpeg", sameTime),
			jobReportImage("room", "c.jpg", "image/jpeg", sameTime),
		},
		nil,
	)

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	require.NotNil(t, composition.Photos)
	require.Len(t, composition.Photos.Groups, 1)
	require.Len(t, composition.Photos.Groups[0].Photos, 3)
	assert.Equal(t, "a.jpg", composition.Photos.Groups[0].Photos[0].ObjectKey)
	assert.Equal(t, "b.jpg", composition.Photos.Groups[0].Photos[1].ObjectKey)
	assert.Equal(t, "c.jpg", composition.Photos.Groups[0].Photos[2].ObjectKey)
}

func TestJobReportCompositionAllSectionsPopulated(t *testing.T) {
	numericReadings := json.RawMessage(`{
		"affected_area":{"relative_humidity":55},
		"unaffected_area":{},
		"outdoors":{},
		"dehumidifier_1":{},
		"dehumidifier_2":{},
		"ac_unit":{}
	}`)

	svc, fakeStore := newJobReportTestService(
		`[{"id":"33333333-3333-3333-3333-333333333331","name":"Room"}]`,
		[]*store.LineItem{jobReportLineItem("Carpet", `{"33333333-3333-3333-3333-333333333331":{"count":"24"}}`)},
		[]*store.Image{jobReportImage("33333333-3333-3333-3333-333333333331", "photo.jpg", "image/jpeg", time.Now())},
		[]*store.DailyHumidityReading{jobReportReading("2026-08-14", numericReadings)},
	)
	fakeStore.job.InsuredFirstName = pgtype.Text{String: "First", Valid: true}
	fakeStore.job.InsuredLastName = pgtype.Text{String: "Last", Valid: true}

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	assert.Equal(t, "First-Last-job-report.pdf", composition.Filename)
	assert.False(t, composition.DemoSheet.IsEmpty)
	assert.NotNil(t, composition.Photos)
	assert.Equal(t, 1, composition.Photos.Count)
	assert.NotNil(t, composition.HumidityReadings)
	assert.Equal(t, 1, composition.HumidityReadings.Count)
}

func TestJobReportTenantNameBlank(t *testing.T) {
	svc, fakeStore := newJobReportTestService(`[]`, nil, nil, nil)
	fakeStore.tenant.Name = "   "

	composition, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC")

	require.NoError(t, err)
	assert.Equal(t, "", composition.TenantName)
}

func TestBuildJobReportFilename(t *testing.T) {
	t.Run("insured name produces filename", func(t *testing.T) {
		job := &store.Job{
			InsuredFirstName: pgtype.Text{String: "First", Valid: true},
			InsuredLastName:  pgtype.Text{String: "Last", Valid: true},
		}
		assert.Equal(t, "First-Last-job-report.pdf", BuildJobReportFilename(job, jobReportTestJobID))
	})

	t.Run("missing insured name uses job short id", func(t *testing.T) {
		job := &store.Job{}
		assert.Equal(t, "job-11111111-job-report.pdf", BuildJobReportFilename(job, jobReportTestJobID))
	})

	t.Run("insured name without letters or digits uses fallback", func(t *testing.T) {
		job := &store.Job{
			InsuredFirstName: pgtype.Text{String: "///", Valid: true},
		}
		assert.Equal(t, "job-11111111-job-report.pdf", BuildJobReportFilename(job, jobReportTestJobID))
	})

	t.Run("special characters are sanitized", func(t *testing.T) {
		job := &store.Job{
			InsuredFirstName: pgtype.Text{String: "O'Connor & Son", Valid: true},
		}
		assert.Equal(t, "OConnor-Son-job-report.pdf", BuildJobReportFilename(job, jobReportTestJobID))
	})

	t.Run("short jobID does not panic", func(t *testing.T) {
		job := &store.Job{}
		assert.Equal(t, "job-abc-job-report.pdf", BuildJobReportFilename(job, "abc"))
	})

	t.Run("short jobID prefers validated job UUID", func(t *testing.T) {
		parsedID := uuid.MustParse(jobReportTestJobID)
		job := &store.Job{ID: pgtype.UUID{Bytes: parsedID, Valid: true}}
		assert.Equal(t, "job-11111111-job-report.pdf", BuildJobReportFilename(job, "abc"))
	})
}

func TestJobReportComposeValidatesScopeAndTimeZone(t *testing.T) {
	t.Run("invalid timezone does not read storage", func(t *testing.T) {
		storeReads := 0
		fakeStore := newJobReportTestStore(`[]`, nil, nil, nil)
		fakeStore.getJob = func(_ context.Context, _ *store.GetJobParams) (*store.Job, error) {
			storeReads++
			return fakeStore.job, nil
		}
		svc := NewJobReportService(fakeStore, func() time.Time { return jobReportTestNow })

		_, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "Not/A_Zone")

		require.ErrorIs(t, err, ErrValidation)
		assert.Zero(t, storeReads)
	})

	t.Run("Local timezone is rejected", func(t *testing.T) {
		svc, _ := newJobReportTestService(`[]`, nil, nil, nil)

		_, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestTenantID, "Local")

		require.ErrorIs(t, err, ErrValidation)
	})

	t.Run("inaccessible job is not found", func(t *testing.T) {
		svc, _ := newJobReportTestService(`[]`, nil, nil, nil)

		_, err := svc.Compose(context.Background(), jobReportTestJobID, jobReportTestOtherID, "UTC")

		require.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("invalid job id is not found", func(t *testing.T) {
		svc, _ := newJobReportTestService(`[]`, nil, nil, nil)

		_, err := svc.Compose(context.Background(), "not-a-uuid", jobReportTestTenantID, "UTC")

		require.ErrorIs(t, err, ErrNotFound)
	})
}

func newJobReportTestService(rooms string, lineItems []*store.LineItem, images []*store.Image, readings []*store.DailyHumidityReading) (*JobReportService, *jobReportFakeStore) {
	fakeStore := newJobReportTestStore(rooms, lineItems, images, readings)
	return NewJobReportService(fakeStore, func() time.Time { return jobReportTestNow }), fakeStore
}

func newJobReportTestStore(rooms string, lineItems []*store.LineItem, images []*store.Image, readings []*store.DailyHumidityReading) *jobReportFakeStore {
	jobID := uuid.MustParse(jobReportTestJobID)
	tenantID := uuid.MustParse(jobReportTestTenantID)
	var roomInputs []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(rooms), &roomInputs); err != nil {
		panic(err)
	}
	roomRows := make([]*store.ListRoomsByJobRow, 0, len(roomInputs))
	for index, room := range roomInputs {
		roomID := testRoomUUID(room.ID)
		roomRows = append(roomRows, &store.ListRoomsByJobRow{
			ID: pgtype.UUID{Bytes: roomID, Valid: true}, JobID: pgtype.UUID{Bytes: jobID, Valid: true},
			Name: room.Name, SortOrder: int32(index),
		})
	}
	return &jobReportFakeStore{
		job: &store.Job{
			ID:       pgtype.UUID{Bytes: jobID, Valid: true},
			TenantID: pgtype.UUID{Bytes: tenantID, Valid: true},
			Status:   "active",
		},
		rooms:     roomRows,
		lineItems: lineItems,
		images:    images,
		readings:  readings,
		tenant: &store.Tenant{
			ID:   pgtype.UUID{Bytes: tenantID, Valid: true},
			Name: jobReportTestTenantName,
		},
	}
}

func jobReportLineItem(name string, itemData string) *store.LineItem {
	return &store.LineItem{
		ID:       pgtype.UUID{Bytes: uuid.MustParse(jobReportTestJobID), Valid: true},
		JobID:    pgtype.UUID{Bytes: uuid.MustParse(jobReportTestJobID), Valid: true},
		ItemName: name,
		ItemData: []byte(itemData),
	}
}

func jobReportImage(roomID, objectKey, contentType string, createdAt time.Time) *store.Image {
	return &store.Image{
		ID:          pgtype.UUID{Bytes: uuid.MustParse(jobReportTestJobID), Valid: true},
		TenantID:    pgtype.UUID{Bytes: uuid.MustParse(jobReportTestTenantID), Valid: true},
		JobID:       pgtype.UUID{Bytes: uuid.MustParse(jobReportTestJobID), Valid: true},
		RoomID:      pgtype.UUID{Bytes: testRoomUUID(roomID), Valid: true},
		ObjectKey:   objectKey,
		ContentType: contentType,
		CreatedBy:   pgtype.UUID{Bytes: uuid.MustParse(jobReportTestJobID), Valid: true},
		CreatedAt:   pgtype.Timestamptz{Time: createdAt, Valid: true},
	}
}

func testRoomUUID(value string) uuid.UUID {
	if parsed, err := uuid.Parse(value); err == nil {
		return parsed
	}
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(value))
}

func jobReportReading(loggedDate string, readings json.RawMessage) *store.DailyHumidityReading {
	date, err := time.Parse("2006-01-02", loggedDate)
	if err != nil {
		panic(err)
	}
	return &store.DailyHumidityReading{
		ID:         pgtype.UUID{Bytes: uuid.MustParse(jobReportTestJobID), Valid: true},
		JobID:      pgtype.UUID{Bytes: uuid.MustParse(jobReportTestJobID), Valid: true},
		LoggedDate: pgtype.Date{Time: date, Valid: true},
		Readings:   readings,
		CreatedAt:  pgtype.Timestamptz{Time: time.Now(), Valid: true},
		UpdatedAt:  pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
}
