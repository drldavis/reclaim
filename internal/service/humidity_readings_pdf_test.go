package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeHumidityReadingsPDFStore struct {
	getJob      func(context.Context, *store.GetJobParams) (*store.Job, error)
	listEntries func(context.Context, *store.ListDailyHumidityReadingsByJobParams) ([]*store.DailyHumidityReading, error)
}

func (f *fakeHumidityReadingsPDFStore) GetJob(
	ctx context.Context,
	params *store.GetJobParams,
) (*store.Job, error) {
	return f.getJob(ctx, params)
}

func (f *fakeHumidityReadingsPDFStore) ListDailyHumidityReadingsByJob(
	ctx context.Context,
	params *store.ListDailyHumidityReadingsByJobParams,
) ([]*store.DailyHumidityReading, error) {
	return f.listEntries(ctx, params)
}

type fakeHumidityReadingsPDFRenderer struct {
	html       string
	footerHTML string
	pdf        []byte
	err        error
	calls      int
}

func (f *fakeHumidityReadingsPDFRenderer) RenderWithFooter(
	_ context.Context,
	html string,
	footerHTML string,
) ([]byte, error) {
	f.calls++
	f.html = html
	f.footerHTML = footerHTML
	return f.pdf, f.err
}

type fakeHumidityReadingsPDFObjects struct {
	uploadKey         string
	uploadBody        []byte
	uploadContentType string
	uploadErr         error
	presignKey        string
	presignTTL        time.Duration
	presignURL        string
	presignErr        error
	uploadCalls       int
	presignCalls      int
}

func (f *fakeHumidityReadingsPDFObjects) Upload(
	_ context.Context,
	key string,
	body []byte,
	contentType string,
) error {
	f.uploadCalls++
	f.uploadKey = key
	f.uploadBody = body
	f.uploadContentType = contentType
	return f.uploadErr
}

func (f *fakeHumidityReadingsPDFObjects) PresignGet(
	_ context.Context,
	key string,
	ttl time.Duration,
) (string, error) {
	f.presignCalls++
	f.presignKey = key
	f.presignTTL = ttl
	return f.presignURL, f.presignErr
}

func TestHumidityReadingsPDFServiceRequiresEntryHistory(t *testing.T) {
	storeFake := validHumidityReadingsPDFStore()
	storeFake.listEntries = func(
		context.Context,
		*store.ListDailyHumidityReadingsByJobParams,
	) ([]*store.DailyHumidityReading, error) {
		return nil, nil
	}
	renderer := &fakeHumidityReadingsPDFRenderer{}
	objects := &fakeHumidityReadingsPDFObjects{}
	service := NewHumidityReadingsPDFService(storeFake, renderer, objects, func() time.Time {
		return humidityReadingsTestNow
	})

	result, err := service.Generate(
		context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, "America/Denver",
	)

	require.Nil(t, result)
	require.ErrorIs(t, err, ErrConflict)
	assert.Zero(t, renderer.calls)
	assert.Zero(t, objects.uploadCalls)
	assert.Zero(t, objects.presignCalls)
}

func TestHumidityReadingsPDFServiceValidatesScopeBeforeRendering(t *testing.T) {
	t.Run("invalid timezone does not read storage", func(t *testing.T) {
		storeReads := 0
		storeFake := validHumidityReadingsPDFStore()
		storeFake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
			storeReads++
			return humidityReadingsPDFTestJob(), nil
		}
		service := NewHumidityReadingsPDFService(
			storeFake,
			&fakeHumidityReadingsPDFRenderer{},
			&fakeHumidityReadingsPDFObjects{},
			func() time.Time { return humidityReadingsTestNow },
		)

		_, err := service.Generate(
			context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, "Not/A_Zone",
		)

		require.ErrorIs(t, err, ErrValidation)
		assert.Zero(t, storeReads)
	})

	t.Run("inaccessible job is not found", func(t *testing.T) {
		storeFake := validHumidityReadingsPDFStore()
		storeFake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
			return nil, pgx.ErrNoRows
		}
		service := NewHumidityReadingsPDFService(
			storeFake,
			&fakeHumidityReadingsPDFRenderer{},
			&fakeHumidityReadingsPDFObjects{},
			func() time.Time { return humidityReadingsTestNow },
		)

		_, err := service.Generate(
			context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, "UTC",
		)

		require.ErrorIs(t, err, ErrNotFound)
	})
}

func TestHumidityReadingsPDFServiceUsesRequesterLocalGenerationDate(t *testing.T) {
	tests := []struct {
		name     string
		timeZone string
		wantDate string
	}{
		{name: "previous date in Denver", timeZone: "America/Denver", wantDate: "August 14, 2026"},
		{name: "next date in Tokyo", timeZone: "Asia/Tokyo", wantDate: "August 15, 2026"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			renderer := &fakeHumidityReadingsPDFRenderer{pdf: []byte("%PDF")}
			objects := &fakeHumidityReadingsPDFObjects{presignURL: "https://example.test/humidity-readings.pdf"}
			service := NewHumidityReadingsPDFService(
				validHumidityReadingsPDFStore(), renderer, objects, func() time.Time { return humidityReadingsTestNow },
			)

			result, err := service.Generate(
				context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, test.timeZone,
			)

			require.NoError(t, err)
			assert.Contains(t, renderer.html, "Generated "+test.wantDate)
			assert.Equal(t, humidityReadingsTestNow.UTC(), result.GeneratedAt)
		})
	}
}

func TestHumidityReadingsPDFServiceRendersCompletePresentation(t *testing.T) {
	newestReadings := json.RawMessage(`{
		"affected_area":{"relative_humidity":0,"gpp":0},
		"unaffected_area":{},
		"outdoors":{},
		"dehumidifier_1":{},
		"dehumidifier_2":{},
		"ac_unit":{}
	}`)
	storeFake := validHumidityReadingsPDFStore()
	storeFake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
		job := humidityReadingsPDFTestJob()
		job.InsuredFirstName = pgtype.Text{String: "<Ada>", Valid: true}
		job.InsuredLastName = pgtype.Text{String: "Lovelace", Valid: true}
		job.PropertyAddress = pgtype.Text{String: "1 <Main> & Oak", Valid: true}
		job.WaterCategory = pgtype.Text{String: "cat_2", Valid: true}
		return job, nil
	}
	storeFake.listEntries = func(
		context.Context,
		*store.ListDailyHumidityReadingsByJobParams,
	) ([]*store.DailyHumidityReading, error) {
		return []*store.DailyHumidityReading{
			storedHumidityReading(humidityReadingsPDFDate(2026, time.August, 14), newestReadings),
			storedHumidityReading(humidityReadingsPDFDate(2026, time.August, 13), emptyHumidityReadings()),
		}, nil
	}
	renderer := &fakeHumidityReadingsPDFRenderer{pdf: []byte("%PDF")}
	objects := &fakeHumidityReadingsPDFObjects{presignURL: "https://example.test/humidity-readings.pdf"}
	service := NewHumidityReadingsPDFService(
		storeFake, renderer, objects, func() time.Time { return humidityReadingsTestNow },
	)

	result, err := service.Generate(
		context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, "UTC",
	)

	require.NoError(t, err)
	assert.Equal(t, "Ada-Lovelace-humidity-readings.pdf", result.Filename)
	assert.Less(
		t,
		stringsIndex(t, renderer.html, "August 13, 2026"),
		stringsIndex(t, renderer.html, "August 14, 2026"),
	)
	assert.Contains(t, renderer.html, "Affected Area")
	assert.Contains(t, renderer.html, "Unaffected Area")
	assert.Contains(t, renderer.html, "Outdoors")
	assert.Contains(t, renderer.html, "Dehumidifier 1")
	assert.Contains(t, renderer.html, "Dehumidifier 2")
	assert.Contains(t, renderer.html, "AC Unit")
	assert.Contains(t, renderer.html, "RH (%)")
	assert.Contains(t, renderer.html, "Temperature (°F)")
	assert.Contains(t, renderer.html, "GPP")
	assert.Contains(t, renderer.html, "CAT 2")
	assert.Contains(t, renderer.html, "&lt;Ada&gt; Lovelace")
	assert.Contains(t, renderer.html, "1 &lt;Main&gt; &amp; Oak")
	assert.NotContains(t, renderer.html, "<Ada>")
	assert.Contains(t, renderer.html, "<td>Affected Area</td><td>0</td><td>—</td><td>0</td>")
	assert.Contains(t, renderer.html, "thead { display: table-header-group; }")
	assert.Contains(t, renderer.html, "break-inside: avoid")
	assert.Contains(t, renderer.footerHTML, `class="pageNumber"`)
	assert.Contains(t, renderer.footerHTML, `class="totalPages"`)
	assert.Equal(t, "application/pdf", objects.uploadContentType)
	assert.Equal(t, []byte("%PDF"), objects.uploadBody)
	assert.Equal(
		t,
		"pdfs/"+humidityReadingsTestTenantID+"/"+humidityReadingsTestJobID+"/humidity-readings.pdf",
		objects.uploadKey,
	)
	assert.Equal(t, objects.uploadKey, objects.presignKey)
	assert.Equal(t, presignTTL, objects.presignTTL)
}

func TestHumidityReadingsPDFServiceUsesJobIDFilenameFallback(t *testing.T) {
	storeFake := validHumidityReadingsPDFStore()
	storeFake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
		job := humidityReadingsPDFTestJob()
		job.InsuredFirstName = pgtype.Text{String: " !!! ", Valid: true}
		job.InsuredLastName = pgtype.Text{String: " /:*? ", Valid: true}
		job.PropertyAddress = pgtype.Text{}
		job.ClaimNumber = pgtype.Text{String: "   ", Valid: true}
		job.WaterCategory = pgtype.Text{}
		return job, nil
	}
	renderer := &fakeHumidityReadingsPDFRenderer{pdf: []byte("%PDF")}
	service := NewHumidityReadingsPDFService(
		storeFake,
		renderer,
		&fakeHumidityReadingsPDFObjects{presignURL: "https://example.test/humidity-readings.pdf"},
		func() time.Time { return humidityReadingsTestNow },
	)

	result, err := service.Generate(
		context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, "UTC",
	)

	require.NoError(t, err)
	assert.Equal(t, "job-11111111-humidity-readings.pdf", result.Filename)
	assert.Contains(t, renderer.html, `<div class="field-value">—</div>`)
	assert.Contains(t, renderer.html, `<div class="field-value">Not specified</div>`)
}

func TestHumidityReadingsPDFServiceDoesNotHideAnUnexpectedPersistedCategory(t *testing.T) {
	storeFake := validHumidityReadingsPDFStore()
	storeFake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
		job := humidityReadingsPDFTestJob()
		job.WaterCategory = pgtype.Text{String: "cat_4", Valid: true}
		return job, nil
	}
	renderer := &fakeHumidityReadingsPDFRenderer{pdf: []byte("%PDF")}
	service := NewHumidityReadingsPDFService(
		storeFake,
		renderer,
		&fakeHumidityReadingsPDFObjects{presignURL: "https://example.test/humidity-readings.pdf"},
		func() time.Time { return humidityReadingsTestNow },
	)

	_, err := service.Generate(
		context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, "UTC",
	)

	require.NoError(t, err)
	assert.Contains(t, renderer.html, `<div class="field-value">cat_4</div>`)
	assert.NotContains(t, renderer.html, `<div class="field-value">Not specified</div>`)
}

func TestHumidityReadingsPDFServicePropagatesOutputFailures(t *testing.T) {
	renderErr := errors.New("renderer unavailable")
	uploadErr := errors.New("upload unavailable")
	presignErr := errors.New("presign unavailable")
	tests := []struct {
		name             string
		renderErr        error
		uploadErr        error
		presignErr       error
		wantErr          error
		wantRenderCalls  int
		wantUploadCalls  int
		wantPresignCalls int
	}{
		{
			name: "renderer", renderErr: renderErr, wantErr: renderErr,
			wantRenderCalls: 1,
		},
		{
			name: "upload", uploadErr: uploadErr, wantErr: uploadErr,
			wantRenderCalls: 1, wantUploadCalls: 1,
		},
		{
			name: "presign", presignErr: presignErr, wantErr: presignErr,
			wantRenderCalls: 1, wantUploadCalls: 1, wantPresignCalls: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			renderer := &fakeHumidityReadingsPDFRenderer{pdf: []byte("%PDF"), err: test.renderErr}
			objects := &fakeHumidityReadingsPDFObjects{
				presignURL: "https://example.test/humidity-readings.pdf",
				uploadErr:  test.uploadErr,
				presignErr: test.presignErr,
			}
			service := NewHumidityReadingsPDFService(
				validHumidityReadingsPDFStore(), renderer, objects, func() time.Time { return humidityReadingsTestNow },
			)

			result, err := service.Generate(
				context.Background(), humidityReadingsTestJobID, humidityReadingsTestTenantID, "UTC",
			)

			require.Nil(t, result)
			require.ErrorIs(t, err, test.wantErr)
			assert.Equal(t, test.wantRenderCalls, renderer.calls)
			assert.Equal(t, test.wantUploadCalls, objects.uploadCalls)
			assert.Equal(t, test.wantPresignCalls, objects.presignCalls)
		})
	}
}

func validHumidityReadingsPDFStore() *fakeHumidityReadingsPDFStore {
	return &fakeHumidityReadingsPDFStore{
		getJob: func(context.Context, *store.GetJobParams) (*store.Job, error) {
			return humidityReadingsPDFTestJob(), nil
		},
		listEntries: func(
			context.Context,
			*store.ListDailyHumidityReadingsByJobParams,
		) ([]*store.DailyHumidityReading, error) {
			return []*store.DailyHumidityReading{
				storedHumidityReading(
					humidityReadingsPDFDate(2026, time.August, 14), emptyHumidityReadings(),
				),
			}, nil
		},
	}
}

func humidityReadingsPDFTestJob() *store.Job {
	return &store.Job{
		ID:               mustPGUUID(humidityReadingsTestJobID),
		TenantID:         mustPGUUID(humidityReadingsTestTenantID),
		InsuredFirstName: pgtype.Text{String: "Ada", Valid: true},
		InsuredLastName:  pgtype.Text{String: "Lovelace", Valid: true},
		PropertyAddress:  pgtype.Text{String: "1 Main Street", Valid: true},
		ClaimNumber:      pgtype.Text{String: "CLM-123", Valid: true},
	}
}

func humidityReadingsPDFDate(year int, month time.Month, day int) pgtype.Date {
	return pgtype.Date{Time: time.Date(year, month, day, 0, 0, 0, 0, time.UTC), Valid: true}
}

func stringsIndex(t *testing.T, value, substring string) int {
	t.Helper()
	index := strings.Index(value, substring)
	require.NotEqual(t, -1, index)
	return index
}
