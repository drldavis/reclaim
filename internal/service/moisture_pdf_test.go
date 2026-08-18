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

type fakeMoisturePDFStore struct {
	getJob      func(context.Context, *store.GetJobParams) (*store.Job, error)
	listEntries func(context.Context, *store.ListDailyMoistureEntriesByJobParams) ([]*store.DailyMoistureEntry, error)
}

func (f *fakeMoisturePDFStore) GetJob(
	ctx context.Context,
	params *store.GetJobParams,
) (*store.Job, error) {
	return f.getJob(ctx, params)
}

func (f *fakeMoisturePDFStore) ListDailyMoistureEntriesByJob(
	ctx context.Context,
	params *store.ListDailyMoistureEntriesByJobParams,
) ([]*store.DailyMoistureEntry, error) {
	return f.listEntries(ctx, params)
}

type fakeMoisturePDFRenderer struct {
	html       string
	footerHTML string
	pdf        []byte
	err        error
	calls      int
}

func (f *fakeMoisturePDFRenderer) RenderWithFooter(
	_ context.Context,
	html string,
	footerHTML string,
) ([]byte, error) {
	f.calls++
	f.html = html
	f.footerHTML = footerHTML
	return f.pdf, f.err
}

type fakeMoisturePDFObjects struct {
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

func (f *fakeMoisturePDFObjects) Upload(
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

func (f *fakeMoisturePDFObjects) PresignGet(
	_ context.Context,
	key string,
	ttl time.Duration,
) (string, error) {
	f.presignCalls++
	f.presignKey = key
	f.presignTTL = ttl
	return f.presignURL, f.presignErr
}

func TestMoisturePDFServiceRequiresEntryHistory(t *testing.T) {
	storeFake := validMoisturePDFStore()
	storeFake.listEntries = func(
		context.Context,
		*store.ListDailyMoistureEntriesByJobParams,
	) ([]*store.DailyMoistureEntry, error) {
		return nil, nil
	}
	renderer := &fakeMoisturePDFRenderer{}
	objects := &fakeMoisturePDFObjects{}
	service := NewMoisturePDFService(storeFake, renderer, objects, func() time.Time {
		return moistureTestNow
	})

	result, err := service.Generate(
		context.Background(), moistureTestJobID, moistureTestTenantID, "America/Denver",
	)

	require.Nil(t, result)
	require.ErrorIs(t, err, ErrConflict)
	assert.Zero(t, renderer.calls)
	assert.Zero(t, objects.uploadCalls)
	assert.Zero(t, objects.presignCalls)
}

func TestMoisturePDFServiceValidatesScopeBeforeRendering(t *testing.T) {
	t.Run("invalid timezone does not read storage", func(t *testing.T) {
		storeReads := 0
		storeFake := validMoisturePDFStore()
		storeFake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
			storeReads++
			return moisturePDFTestJob(), nil
		}
		service := NewMoisturePDFService(
			storeFake,
			&fakeMoisturePDFRenderer{},
			&fakeMoisturePDFObjects{},
			func() time.Time { return moistureTestNow },
		)

		_, err := service.Generate(
			context.Background(), moistureTestJobID, moistureTestTenantID, "Not/A_Zone",
		)

		require.ErrorIs(t, err, ErrValidation)
		assert.Zero(t, storeReads)
	})

	t.Run("inaccessible job is not found", func(t *testing.T) {
		storeFake := validMoisturePDFStore()
		storeFake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
			return nil, pgx.ErrNoRows
		}
		service := NewMoisturePDFService(
			storeFake,
			&fakeMoisturePDFRenderer{},
			&fakeMoisturePDFObjects{},
			func() time.Time { return moistureTestNow },
		)

		_, err := service.Generate(
			context.Background(), moistureTestJobID, moistureTestTenantID, "UTC",
		)

		require.ErrorIs(t, err, ErrNotFound)
	})
}

func TestMoisturePDFServiceUsesRequesterLocalGenerationDate(t *testing.T) {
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
			renderer := &fakeMoisturePDFRenderer{pdf: []byte("%PDF")}
			objects := &fakeMoisturePDFObjects{presignURL: "https://example.test/moisture.pdf"}
			service := NewMoisturePDFService(
				validMoisturePDFStore(), renderer, objects, func() time.Time { return moistureTestNow },
			)

			result, err := service.Generate(
				context.Background(), moistureTestJobID, moistureTestTenantID, test.timeZone,
			)

			require.NoError(t, err)
			assert.Contains(t, renderer.html, "Generated "+test.wantDate)
			assert.Equal(t, moistureTestNow.UTC(), result.GeneratedAt)
		})
	}
}

func TestMoisturePDFServiceRendersCompletePresentation(t *testing.T) {
	newestReadings := json.RawMessage(`{
		"affected_area":{"relative_humidity":0,"gpp":0},
		"unaffected_area":{},
		"outdoors":{},
		"dehumidifier_1":{},
		"dehumidifier_2":{},
		"ac_unit":{}
	}`)
	storeFake := validMoisturePDFStore()
	storeFake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
		job := moisturePDFTestJob()
		job.InsuredFirstName = pgtype.Text{String: "<Ada>", Valid: true}
		job.InsuredLastName = pgtype.Text{String: "Lovelace", Valid: true}
		job.PropertyAddress = pgtype.Text{String: "1 <Main> & Oak", Valid: true}
		job.WaterCategory = pgtype.Text{String: "cat_2", Valid: true}
		return job, nil
	}
	storeFake.listEntries = func(
		context.Context,
		*store.ListDailyMoistureEntriesByJobParams,
	) ([]*store.DailyMoistureEntry, error) {
		return []*store.DailyMoistureEntry{
			storedMoistureEntry(moisturePDFDate(2026, time.August, 14), newestReadings),
			storedMoistureEntry(moisturePDFDate(2026, time.August, 13), emptyMoistureReadings()),
		}, nil
	}
	renderer := &fakeMoisturePDFRenderer{pdf: []byte("%PDF")}
	objects := &fakeMoisturePDFObjects{presignURL: "https://example.test/moisture.pdf"}
	service := NewMoisturePDFService(
		storeFake, renderer, objects, func() time.Time { return moistureTestNow },
	)

	result, err := service.Generate(
		context.Background(), moistureTestJobID, moistureTestTenantID, "UTC",
	)

	require.NoError(t, err)
	assert.Equal(t, "Ada-Lovelace-moisture-log.pdf", result.Filename)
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
		"pdfs/"+moistureTestTenantID+"/"+moistureTestJobID+"/moisture-log.pdf",
		objects.uploadKey,
	)
	assert.Equal(t, objects.uploadKey, objects.presignKey)
	assert.Equal(t, presignTTL, objects.presignTTL)
}

func TestMoisturePDFServiceUsesJobIDFilenameFallback(t *testing.T) {
	storeFake := validMoisturePDFStore()
	storeFake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
		job := moisturePDFTestJob()
		job.InsuredFirstName = pgtype.Text{String: " !!! ", Valid: true}
		job.InsuredLastName = pgtype.Text{String: " /:*? ", Valid: true}
		job.PropertyAddress = pgtype.Text{}
		job.ClaimNumber = pgtype.Text{String: "   ", Valid: true}
		job.WaterCategory = pgtype.Text{}
		return job, nil
	}
	renderer := &fakeMoisturePDFRenderer{pdf: []byte("%PDF")}
	service := NewMoisturePDFService(
		storeFake,
		renderer,
		&fakeMoisturePDFObjects{presignURL: "https://example.test/moisture.pdf"},
		func() time.Time { return moistureTestNow },
	)

	result, err := service.Generate(
		context.Background(), moistureTestJobID, moistureTestTenantID, "UTC",
	)

	require.NoError(t, err)
	assert.Equal(t, "job-11111111-moisture-log.pdf", result.Filename)
	assert.Contains(t, renderer.html, `<div class="field-value">—</div>`)
	assert.Contains(t, renderer.html, `<div class="field-value">Not specified</div>`)
}

func TestMoisturePDFServiceDoesNotHideAnUnexpectedPersistedCategory(t *testing.T) {
	storeFake := validMoisturePDFStore()
	storeFake.getJob = func(context.Context, *store.GetJobParams) (*store.Job, error) {
		job := moisturePDFTestJob()
		job.WaterCategory = pgtype.Text{String: "cat_4", Valid: true}
		return job, nil
	}
	renderer := &fakeMoisturePDFRenderer{pdf: []byte("%PDF")}
	service := NewMoisturePDFService(
		storeFake,
		renderer,
		&fakeMoisturePDFObjects{presignURL: "https://example.test/moisture.pdf"},
		func() time.Time { return moistureTestNow },
	)

	_, err := service.Generate(
		context.Background(), moistureTestJobID, moistureTestTenantID, "UTC",
	)

	require.NoError(t, err)
	assert.Contains(t, renderer.html, `<div class="field-value">cat_4</div>`)
	assert.NotContains(t, renderer.html, `<div class="field-value">Not specified</div>`)
}

func TestMoisturePDFServicePropagatesOutputFailures(t *testing.T) {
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
			renderer := &fakeMoisturePDFRenderer{pdf: []byte("%PDF"), err: test.renderErr}
			objects := &fakeMoisturePDFObjects{
				presignURL: "https://example.test/moisture.pdf",
				uploadErr:  test.uploadErr,
				presignErr: test.presignErr,
			}
			service := NewMoisturePDFService(
				validMoisturePDFStore(), renderer, objects, func() time.Time { return moistureTestNow },
			)

			result, err := service.Generate(
				context.Background(), moistureTestJobID, moistureTestTenantID, "UTC",
			)

			require.Nil(t, result)
			require.ErrorIs(t, err, test.wantErr)
			assert.Equal(t, test.wantRenderCalls, renderer.calls)
			assert.Equal(t, test.wantUploadCalls, objects.uploadCalls)
			assert.Equal(t, test.wantPresignCalls, objects.presignCalls)
		})
	}
}

func validMoisturePDFStore() *fakeMoisturePDFStore {
	return &fakeMoisturePDFStore{
		getJob: func(context.Context, *store.GetJobParams) (*store.Job, error) {
			return moisturePDFTestJob(), nil
		},
		listEntries: func(
			context.Context,
			*store.ListDailyMoistureEntriesByJobParams,
		) ([]*store.DailyMoistureEntry, error) {
			return []*store.DailyMoistureEntry{
				storedMoistureEntry(
					moisturePDFDate(2026, time.August, 14), emptyMoistureReadings(),
				),
			}, nil
		},
	}
}

func moisturePDFTestJob() *store.Job {
	return &store.Job{
		ID:               mustPGUUID(moistureTestJobID),
		TenantID:         mustPGUUID(moistureTestTenantID),
		InsuredFirstName: pgtype.Text{String: "Ada", Valid: true},
		InsuredLastName:  pgtype.Text{String: "Lovelace", Valid: true},
		PropertyAddress:  pgtype.Text{String: "1 Main Street", Valid: true},
		ClaimNumber:      pgtype.Text{String: "CLM-123", Valid: true},
	}
}

func moisturePDFDate(year int, month time.Month, day int) pgtype.Date {
	return pgtype.Date{Time: time.Date(year, month, day, 0, 0, 0, 0, time.UTC), Valid: true}
}

func stringsIndex(t *testing.T, value, substring string) int {
	t.Helper()
	index := strings.Index(value, substring)
	require.NotEqual(t, -1, index)
	return index
}
