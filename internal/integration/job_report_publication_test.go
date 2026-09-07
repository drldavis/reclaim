//go:build integration

package integration

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/drldavis/reclaim/internal/gotenberg"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testPDFRenderer *capturingIntegrationPDFRenderer

func jobReportTestPNG(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	require.NoError(t, err)
	return data
}

// capturingIntegrationPDFRenderer delegates to Gotenberg while capturing the
// most recent HTML and footer documents so tests can assert on what the
// server actually rendered.
type capturingIntegrationPDFRenderer struct {
	delegate   *gotenberg.Client
	mutex      sync.Mutex
	html       string
	footerHTML string
}

func (r *capturingIntegrationPDFRenderer) RenderWithFooter(
	ctx context.Context,
	html string,
	footerHTML string,
) ([]byte, error) {
	r.mutex.Lock()
	r.html = html
	r.footerHTML = footerHTML
	r.mutex.Unlock()
	return r.delegate.RenderWithFooter(ctx, html, footerHTML)
}

// capturedJobReportDocuments returns the most recently rendered Job Report
// HTML and footer. Only meaningful for sequential requests.
func (r *capturingIntegrationPDFRenderer) capturedJobReportDocuments() (string, string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.html, r.footerHTML
}

type jobReportResponse struct {
	URL         string    `json:"url"`
	Filename    string    `json:"filename"`
	GeneratedAt time.Time `json:"generated_at"`
}

func TestJobReportPublicationAPI(t *testing.T) {
	otherTenantID, otherUserID := createJobReportTestTenant(t)

	t.Run("does not expose superseded export routes", func(t *testing.T) {
		jobID := createJobAs(t, tenantID, userID, "Legacy", "Routes")
		for _, request := range []struct {
			method string
			path   string
		}{
			{method: http.MethodPost, path: "/api/v1/jobs/" + jobID + "/pdf"},
			{method: http.MethodGet, path: "/api/v1/jobs/" + jobID + "/pdf"},
			{method: http.MethodGet, path: "/api/v1/jobs/" + jobID + "/images.zip"},
			{method: http.MethodGet, path: "/api/v1/jobs/" + jobID + "/images/export-status"},
			{method: http.MethodPost, path: "/api/v1/jobs/" + jobID + "/humidity-readings/pdf"},
		} {
			response := doRequest(t, request.method, request.path, nil)
			response.Body.Close()
			assert.Equal(t, http.StatusNotFound, response.StatusCode, request.path)
		}
	})

	t.Run("validates the generation request and tenant scope", func(t *testing.T) {
		jobID := createJobAs(t, tenantID, userID, "Validate", "Report")

		cases := []struct {
			name       string
			body       []byte
			wantStatus int
		}{
			{name: "missing timezone", body: []byte(`{}`), wantStatus: http.StatusBadRequest},
			{name: "invalid timezone", body: []byte(`{"time_zone":"Not/A_Zone"}`), wantStatus: http.StatusBadRequest},
			{name: "server local timezone", body: []byte(`{"time_zone":"Local"}`), wantStatus: http.StatusBadRequest},
			{name: "malformed body", body: []byte(`{"time_zone":`), wantStatus: http.StatusBadRequest},
		}
		for _, test := range cases {
			t.Run(test.name, func(t *testing.T) {
				resp := doRawRequestAs(
					t, tenantID, userID, http.MethodPost,
					"/api/v1/jobs/"+jobID+"/job-report",
					test.body, "application/json",
				)
				defer resp.Body.Close()
				assert.Equal(t, test.wantStatus, resp.StatusCode)
			})
		}

		missingResp := doRequest(t, http.MethodPost,
			"/api/v1/jobs/00000000-0000-0000-0000-000000000000/job-report",
			map[string]interface{}{"time_zone": "UTC"},
		)
		defer missingResp.Body.Close()
		assert.Equal(t, http.StatusNotFound, missingResp.StatusCode)

		foreignGenerate := doRequestAs(t, otherTenantID, otherUserID, http.MethodPost,
			"/api/v1/jobs/"+jobID+"/job-report",
			map[string]interface{}{"time_zone": "UTC"},
		)
		defer foreignGenerate.Body.Close()
		assert.Equal(t, http.StatusNotFound, foreignGenerate.StatusCode)
	})

	t.Run("generates a report with every section empty and falls back to the job id filename", func(t *testing.T) {
		// No insured names, scope items, photos, or humidity readings — but
		// one room, so the empty-room state is rendered too.
		jobID := mustCreate(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{})
		roomResp := doRequest(t, http.MethodPatch, "/api/v1/jobs/"+jobID, map[string]interface{}{
			"room": map[string]string{"name": "Living Room"},
		})
		defer roomResp.Body.Close()
		require.Equal(t, http.StatusOK, roomResp.StatusCode)

		result := generateJobReport(t, jobID, "UTC")

		assert.Equal(t, "job-"+jobID[:8]+"-job-report.pdf", result.Filename)
		assert.False(t, result.GeneratedAt.IsZero())

		pdf := downloadJobReportPDF(t, result.URL)
		assert.True(t, strings.HasPrefix(string(pdf), "%PDF"))

		html, footerHTML := testPDFRenderer.capturedJobReportDocuments()
		assert.Contains(t, html, "No scope items recorded.")
		assert.Contains(t, html, "Living Room</h3>")
		assert.Contains(t, html, "No items recorded.")
		assert.NotContains(t, html, `class="photo-heading">Photos`)
		assert.NotContains(t, html, "<h2>Daily Humidity Readings")
		assert.Contains(t, footerHTML, `class="pageNumber"`)
		assert.Contains(t, footerHTML, `class="totalPages"`)
	})

	t.Run("generates a report with only demo sheet scope", func(t *testing.T) {
		jobID := createJobAs(t, tenantID, userID, "Scope", "Only")
		roomID := appendImageTestRoom(t, jobID, "Kitchen")
		itemResp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/line-items", map[string]interface{}{
			"item_name": "Tear Out Drywall - SF",
			"item_data": map[string]interface{}{
				roomID: map[string]interface{}{
					"count":      "24 SF",
					"booleans":   map[string]interface{}{"After Hours": true},
					"selections": map[string]interface{}{},
				},
			},
		})
		defer itemResp.Body.Close()
		require.Equal(t, http.StatusCreated, itemResp.StatusCode)

		result := generateJobReport(t, jobID, "UTC")
		assert.Equal(t, "Scope-Only-job-report.pdf", result.Filename)

		html, _ := testPDFRenderer.capturedJobReportDocuments()
		assert.Contains(t, html, "Kitchen</h3>")
		assert.Contains(t, html, "Tear Out Drywall - SF")
		assert.Contains(t, html, "24 SF")
		assert.Contains(t, html, "After Hours")
		assert.NotContains(t, html, "No scope items recorded.")
		assert.NotContains(t, html, `class="photo-heading">Photos`)
		assert.NotContains(t, html, "<h2>Daily Humidity Readings")
	})

	t.Run("generates a report with only photos", func(t *testing.T) {
		jobID := createJobAs(t, tenantID, userID, "Photos", "Only")
		roomID := appendImageTestRoom(t, jobID, "Bath")
		uploadAndConfirmImage(t, jobID, roomID, "image/png", jobReportTestPNG(t))

		result := generateJobReport(t, jobID, "UTC")
		assert.Equal(t, "Photos-Only-job-report.pdf", result.Filename)

		html, _ := testPDFRenderer.capturedJobReportDocuments()
		assert.Contains(t, html, "Photos (1)</h2>")
		assert.Contains(t, html, "data:image/png;base64,")
		assert.Contains(t, html, "Photo 1")
		assert.Contains(t, html, "Bath</h3>")
		assert.Contains(t, html, "No scope items recorded.")
		assert.NotContains(t, html, "<h2>Daily Humidity Readings")
	})

	t.Run("generates a report with only humidity readings, omitting date-only entries", func(t *testing.T) {
		jobID := createJobAs(t, tenantID, userID, "Humidity", "Only")
		numericDate := time.Now().UTC().AddDate(0, 0, -2).Format("2006-01-02")
		dateOnlyDate := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
		createHumidityReading(
			t, tenantID, userID, jobID,
			humidityReadingBody(numericDate, "UTC", map[string]interface{}{"temperature": 72.5}),
		)
		createHumidityReading(
			t, tenantID, userID, jobID,
			humidityReadingBody(dateOnlyDate, "UTC", map[string]interface{}{}),
		)

		result := generateJobReport(t, jobID, "America/Denver")
		assert.Equal(t, "Humidity-Only-job-report.pdf", result.Filename)

		html, _ := testPDFRenderer.capturedJobReportDocuments()
		assert.Contains(t, html, "Daily Humidity Readings (1)</h2>")
		assert.Contains(t, html, formatJobReportDate(t, numericDate))
		assert.Contains(t, html, "72.5")
		assert.NotContains(t, html, formatJobReportDate(t, dateOnlyDate))
		assert.NotContains(t, html, `class="photo-heading">Photos`)
		assert.Contains(t, html, "No scope items recorded.")
	})

	t.Run("generates a fully populated report", func(t *testing.T) {
		jobID := createJobAs(t, tenantID, userID, "Full", "Report")
		kitchenID := appendImageTestRoom(t, jobID, "Kitchen")
		bathID := appendImageTestRoom(t, jobID, "Bath")

		itemResp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/line-items", map[string]interface{}{
			"item_name": "Baseboard - LF",
			"item_data": map[string]interface{}{
				kitchenID: map[string]interface{}{
					"count":      "12 LF",
					"booleans":   map[string]interface{}{},
					"selections": map[string]interface{}{},
				},
			},
		})
		defer itemResp.Body.Close()
		require.Equal(t, http.StatusCreated, itemResp.StatusCode)

		uploadAndConfirmImage(t, jobID, kitchenID, "image/png", jobReportTestPNG(t))
		uploadAndConfirmImage(t, jobID, bathID, "image/png", jobReportTestPNG(t))

		readingDate := time.Now().UTC().AddDate(0, 0, -3).Format("2006-01-02")
		createHumidityReading(
			t, tenantID, userID, jobID,
			humidityReadingBody(readingDate, "UTC", map[string]interface{}{"relative_humidity": 55}),
		)

		result := generateJobReport(t, jobID, "UTC")
		assert.Equal(t, "Full-Report-job-report.pdf", result.Filename)
		filenameResponse, err := http.Get(result.URL) //nolint:gosec // Local presigned object URL.
		require.NoError(t, err)
		filenameResponse.Body.Close()
		assert.Contains(t, filenameResponse.Header.Get("Content-Disposition"), result.Filename)

		pdf := downloadJobReportPDF(t, result.URL)
		assert.True(t, strings.HasPrefix(string(pdf), "%PDF"))

		html, _ := testPDFRenderer.capturedJobReportDocuments()
		assert.Contains(t, html, "Baseboard - LF")
		assert.Contains(t, html, "Photos (2)</h2>")
		assert.Contains(t, html, "Photo 1")
		assert.Contains(t, html, "Photo 2")
		assert.Contains(t, html, "Daily Humidity Readings (1)</h2>")
		assert.Contains(t, html, "55")
	})

	t.Run("retrieves the current report and follows regeneration", func(t *testing.T) {
		jobID := createJobAs(t, tenantID, userID, "Retrieve", "Current")

		beforeResp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/job-report", nil)
		defer beforeResp.Body.Close()
		assert.Equal(t, http.StatusNotFound, beforeResp.StatusCode)

		first := generateJobReport(t, jobID, "UTC")

		foreignCurrent := doRequestAs(t, otherTenantID, otherUserID, http.MethodGet,
			"/api/v1/jobs/"+jobID+"/job-report", nil,
		)
		defer foreignCurrent.Body.Close()
		assert.Equal(t, http.StatusNotFound, foreignCurrent.StatusCode,
			"another tenant must not retrieve this job's current report")

		currentAfterFirst := getJobReport(t, jobID)
		assert.Equal(t, first.Filename, currentAfterFirst.Filename)
		assert.Equal(t, first.GeneratedAt, currentAfterFirst.GeneratedAt)
		assert.True(t, strings.HasPrefix(string(downloadJobReportPDF(t, currentAfterFirst.URL)), "%PDF"))

		renameResponse := doRequest(t, http.MethodPatch, "/api/v1/jobs/"+jobID, map[string]interface{}{
			"insured_first_name": "Renamed",
			"insured_last_name":  "Snapshot",
		})
		renameResponse.Body.Close()
		require.Equal(t, http.StatusOK, renameResponse.StatusCode)
		currentAfterRename := getJobReport(t, jobID)
		assert.Equal(t, first.Filename, currentAfterRename.Filename,
			"viewing preserves the filename published with the current snapshot")

		second := generateJobReport(t, jobID, "UTC")
		assert.Equal(t, "Renamed-Snapshot-job-report.pdf", second.Filename)
		require.True(t, second.GeneratedAt.After(first.GeneratedAt),
			"regeneration must move the generation timestamp forward")
		assert.NotEqual(t, first.URL, second.URL, "each generation must produce a distinct object")

		currentAfterSecond := getJobReport(t, jobID)
		assert.Equal(t, second.GeneratedAt, currentAfterSecond.GeneratedAt)
		assert.Equal(t, second.Filename, currentAfterSecond.Filename)
	})

	t.Run("a failed regeneration preserves the current snapshot and timestamp", func(t *testing.T) {
		jobID := createJobAs(t, tenantID, userID, "Failed", "Regeneration")
		roomID := appendImageTestRoom(t, jobID, "Kitchen")
		photo := uploadAndConfirmImage(
			t, jobID, roomID, "image/jpeg", []byte("snapshot preservation bytes"),
		)

		first := generateJobReport(t, jobID, "UTC")
		firstPDF := downloadJobReportPDF(t, first.URL)

		// Break the completed photo's stored object; the image row stays
		// COMPLETE, so the next generation must fail rather than omit evidence.
		// The renderer classifies a missing photo as not-found, which the
		// route surfaces as 404.
		_, err := testS3.DeleteObject(context.Background(), &s3.DeleteObjectInput{
			Bucket: aws.String(testObjectBucket),
			Key:    aws.String(photo.storedImage.ObjectKey),
		})
		require.NoError(t, err)

		failedResp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/job-report",
			map[string]interface{}{"time_zone": "UTC"},
		)
		defer failedResp.Body.Close()
		assert.Equal(t, http.StatusNotFound, failedResp.StatusCode)

		current := getJobReport(t, jobID)
		assert.Equal(t, first.GeneratedAt, current.GeneratedAt)
		assert.Equal(t, first.Filename, current.Filename)
		currentPDF := downloadJobReportPDF(t, current.URL)
		assert.Equal(t, firstPDF, currentPDF,
			"the failed regeneration must leave the prior report's bytes in place")

		reportRow := getStoredJobReport(t, jobID)
		assert.Equal(t, first.GeneratedAt, reportRow.GeneratedAt.Time)
		storedObject := getStoredObjectBytes(t, reportRow.ObjectKey)
		assert.Equal(t, currentPDF, storedObject,
			"the current record must reference the object it was published with")
	})

	t.Run("the last successful concurrent generation becomes current", func(t *testing.T) {
		jobID := createJobAs(t, tenantID, userID, "Concurrent", "Generations")

		const concurrentGenerations = 2
		results := make([]jobReportResponse, concurrentGenerations)
		var waitGroup sync.WaitGroup
		for index := 0; index < concurrentGenerations; index++ {
			waitGroup.Add(1)
			go func(index int) {
				defer waitGroup.Done()
				results[index] = generateJobReport(t, jobID, "UTC")
			}(index)
		}
		waitGroup.Wait()

		assert.NotEqual(t, results[0].URL, results[1].URL,
			"concurrent generations must not overwrite each other's objects")

		current := getJobReport(t, jobID)
		assert.Contains(t, []time.Time{results[0].GeneratedAt, results[1].GeneratedAt},
			current.GeneratedAt,
			"the current report must be the generation that published last")

		reportRow := getStoredJobReport(t, jobID)
		storedObject := getStoredObjectBytes(t, reportRow.ObjectKey)
		assert.Equal(t, downloadJobReportPDF(t, current.URL), storedObject,
			"the current record must reference a fully published object")

		objects, err := testS3.ListObjectsV2(context.Background(), &s3.ListObjectsV2Input{
			Bucket: aws.String(testObjectBucket),
			Prefix: aws.String("job-reports/" + tenantID + "/" + jobID + "/"),
		})
		require.NoError(t, err)
		assert.Len(t, objects.Contents, 1,
			"serialized publication must clean every superseded report object")
	})
}

// createJobReportTestTenant provisions a second tenant and user for
// tenant-isolation checks, returning their IDs.
func createJobReportTestTenant(t *testing.T) (string, string) {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UTC().Format("150405.000000000")
	tenant, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_job_report_" + suffix,
		Name:       "Job Report Tenant",
	})
	require.NoError(t, err)
	user, err := testQueries.UpsertUser(ctx, &store.UpsertUserParams{
		TenantID:    tenant.ID,
		ClerkUserID: "user_job_report_" + suffix,
		Email:       "job-report-" + suffix + "@example.com",
		Name:        "Job Report User",
	})
	require.NoError(t, err)
	return pgUUIDToString(tenant.ID), pgUUIDToString(user.ID)
}

func generateJobReport(t *testing.T, jobID, timeZone string) jobReportResponse {
	t.Helper()
	resp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/job-report",
		map[string]interface{}{"time_zone": timeZone},
	)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var result jobReportResponse
	readJSON(t, resp, &result)
	require.NotEmpty(t, result.URL)
	require.NotEmpty(t, result.Filename)
	require.False(t, result.GeneratedAt.IsZero())
	return result
}

func getJobReport(t *testing.T, jobID string) jobReportResponse {
	t.Helper()
	resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/job-report", nil)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var result jobReportResponse
	readJSON(t, resp, &result)
	require.NotEmpty(t, result.URL)
	require.NotEmpty(t, result.Filename)
	require.False(t, result.GeneratedAt.IsZero())
	return result
}

func downloadJobReportPDF(t *testing.T, url string) []byte {
	t.Helper()
	resp, err := http.Get(url) //nolint:gosec // URL is minted by the local integration object store.
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	pdf, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return pdf
}

// getStoredJobReport reads the current-report record directly, proving which
// object key and timestamp the server published.
func getStoredJobReport(t *testing.T, jobID string) *store.JobReport {
	t.Helper()
	jobUUID, err := pgUUIDFromString(jobID)
	require.NoError(t, err)
	tenantUUID, err := pgUUIDFromString(tenantID)
	require.NoError(t, err)
	report, err := testQueries.GetJobReport(context.Background(), &store.GetJobReportParams{
		JobID:    jobUUID,
		TenantID: tenantUUID,
	})
	require.NoError(t, err)
	return report
}

func getStoredObjectBytes(t *testing.T, key string) []byte {
	t.Helper()
	object, err := testS3.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(testObjectBucket),
		Key:    aws.String(key),
	})
	require.NoError(t, err)
	defer object.Body.Close()
	objectBytes, err := io.ReadAll(object.Body)
	require.NoError(t, err)
	return objectBytes
}

func formatJobReportDate(t *testing.T, value string) string {
	t.Helper()
	date, err := time.Parse("2006-01-02", value)
	require.NoError(t, err)
	return date.Format("January 2, 2006")
}
