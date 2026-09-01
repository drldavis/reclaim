//go:build integration

package integration

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/drldavis/reclaim/internal/gotenberg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testPDFRenderer *capturingIntegrationPDFRenderer

type capturingIntegrationPDFRenderer struct {
	delegate   *gotenberg.Client
	mutex      sync.Mutex
	html       string
	footerHTML string
}

func (r *capturingIntegrationPDFRenderer) Render(ctx context.Context, html string) ([]byte, error) {
	return r.delegate.Render(ctx, html)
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

func (r *capturingIntegrationPDFRenderer) humidityReadingsDocuments() (string, string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.html, r.footerHTML
}

type humidityReadingsPDFResponse struct {
	URL         string    `json:"url"`
	Filename    string    `json:"filename"`
	GeneratedAt time.Time `json:"generated_at"`
}

func TestDailyHumidityReadingsPDFAPI(t *testing.T) {
	emptyJobID := createJobAs(t, tenantID, userID, "Empty", "Log")
	otherTenantID, otherUserID := createHumidityReadingsTestTenant(t)

	t.Run("validates request scope and entry history", func(t *testing.T) {
		cases := []struct {
			name       string
			body       []byte
			wantStatus int
		}{
			{name: "missing timezone", body: []byte(`{}`), wantStatus: http.StatusBadRequest},
			{name: "invalid timezone", body: []byte(`{"time_zone":"Not/A_Zone"}`), wantStatus: http.StatusBadRequest},
			{name: "server local timezone", body: []byte(`{"time_zone":"Local"}`), wantStatus: http.StatusBadRequest},
			{name: "unknown field", body: []byte(`{"time_zone":"UTC","other":true}`), wantStatus: http.StatusBadRequest},
			{name: "malformed body", body: []byte(`{"time_zone":`), wantStatus: http.StatusBadRequest},
			{name: "trailing JSON", body: []byte(`{"time_zone":"UTC"}{}`), wantStatus: http.StatusBadRequest},
		}
		for _, test := range cases {
			t.Run(test.name, func(t *testing.T) {
				resp := doRawRequestAs(
					t, tenantID, userID, http.MethodPost,
					"/api/v1/jobs/"+emptyJobID+"/humidity-readings/pdf",
					test.body, "application/json",
				)
				defer resp.Body.Close()
				assert.Equal(t, test.wantStatus, resp.StatusCode)
			})
		}

		emptyResp := doRequest(
			t, http.MethodPost, "/api/v1/jobs/"+emptyJobID+"/humidity-readings/pdf",
			map[string]interface{}{"time_zone": "UTC"},
		)
		defer emptyResp.Body.Close()
		assert.Equal(t, http.StatusConflict, emptyResp.StatusCode)

		foreignResp := doRequestAs(
			t, otherTenantID, otherUserID, http.MethodPost,
			"/api/v1/jobs/"+emptyJobID+"/humidity-readings/pdf",
			map[string]interface{}{"time_zone": "UTC"},
		)
		defer foreignResp.Body.Close()
		assert.Equal(t, http.StatusNotFound, foreignResp.StatusCode)
	})

	jobID := createJobAs(t, tenantID, userID, "Ada", "Lovelace")
	updateResp := doRequest(t, http.MethodPatch, "/api/v1/jobs/"+jobID, map[string]interface{}{
		"property_address": "1 Main Street",
		"claim_number":     "CLAIM-42",
	})
	defer updateResp.Body.Close()
	require.Equal(t, http.StatusOK, updateResp.StatusCode)

	categoryResp := doRequest(
		t, http.MethodPut, "/api/v1/jobs/"+jobID+"/water-category",
		map[string]interface{}{"water_category": "cat_3"},
	)
	defer categoryResp.Body.Close()
	require.Equal(t, http.StatusOK, categoryResp.StatusCode)

	baseDate := time.Now().UTC().AddDate(0, 0, -30)
	oldDate := baseDate.Format("2006-01-02")
	correctedDate := baseDate.AddDate(0, 0, -1).Format("2006-01-02")
	correctedEntry := createHumidityReading(
		t, tenantID, userID, jobID,
		humidityReadingBody(oldDate, "UTC", map[string]interface{}{"temperature": 12.34}),
	)
	for day := 1; day < 18; day++ {
		entryDate := baseDate.AddDate(0, 0, day).Format("2006-01-02")
		createHumidityReading(
			t, tenantID, userID, jobID,
			humidityReadingBody(entryDate, "UTC", map[string]interface{}{}),
		)
	}

	firstResult := generateHumidityReadingsPDF(t, jobID)
	require.Equal(t, "Ada-Lovelace-humidity-readings.pdf", firstResult.Filename)
	assert.False(t, firstResult.GeneratedAt.IsZero())
	assert.Equal(t, time.UTC, firstResult.GeneratedAt.Location())
	firstPDF := downloadHumidityReadingsPDF(t, firstResult.URL)
	assert.True(t, strings.HasPrefix(string(firstPDF), "%PDF"))
	firstHTML, footerHTML := testPDFRenderer.humidityReadingsDocuments()
	assert.Contains(t, firstHTML, formatIntegrationPDFDate(t, oldDate))
	assert.Contains(t, firstHTML, "12.34")
	assert.Contains(t, footerHTML, `class="pageNumber"`)
	assert.Contains(t, footerHTML, `class="totalPages"`)

	replaceResp := doRequest(
		t, http.MethodPut,
		"/api/v1/jobs/"+jobID+"/humidity-readings/"+correctedEntry.ID,
		humidityReadingBody(correctedDate, "UTC", map[string]interface{}{"temperature": 98.76}),
	)
	defer replaceResp.Body.Close()
	require.Equal(t, http.StatusOK, replaceResp.StatusCode)

	secondResult := generateHumidityReadingsPDF(t, jobID)
	secondPDF := downloadHumidityReadingsPDF(t, secondResult.URL)
	secondHTML, _ := testPDFRenderer.humidityReadingsDocuments()
	assert.Contains(t, secondHTML, formatIntegrationPDFDate(t, correctedDate))
	assert.Contains(t, secondHTML, "98.76")
	assert.NotContains(t, secondHTML, formatIntegrationPDFDate(t, oldDate))
	assert.NotContains(t, secondHTML, "12.34")

	key := fmt.Sprintf("pdfs/%s/%s/humidity-readings.pdf", tenantID, jobID)
	head, err := testS3.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: aws.String(testObjectBucket),
		Key:    aws.String(key),
	})
	require.NoError(t, err)
	assert.Equal(t, "application/pdf", aws.ToString(head.ContentType))
	assert.Positive(t, aws.ToInt64(head.ContentLength))

	humidityReadingsPDFPath := filepath.Join(t.TempDir(), "daily-humidity-readings.pdf")
	require.NoError(t, os.WriteFile(humidityReadingsPDFPath, secondPDF, 0o600))
	pageCount := humidityReadingsPDFPageCount(t, humidityReadingsPDFPath)
	assert.Equal(t, 6, pageCount)
	extractedText := runPoppler(t, "pdftotext", "-layout", humidityReadingsPDFPath, "-")
	assert.Contains(t, extractedText, "Page 1 of "+strconv.Itoa(pageCount))
	assert.Contains(t, extractedText, fmt.Sprintf("Page %d of %d", pageCount, pageCount))
	assert.Contains(t, extractedText, formatIntegrationPDFDate(t, correctedDate))
	assert.Contains(t, extractedText, "98.76")
	assert.NotContains(t, extractedText, formatIntegrationPDFDate(t, oldDate))
	assert.NotContains(t, extractedText, "12.34")
}

func generateHumidityReadingsPDF(t *testing.T, jobID string) humidityReadingsPDFResponse {
	t.Helper()
	resp := doRequest(
		t, http.MethodPost, "/api/v1/jobs/"+jobID+"/humidity-readings/pdf",
		map[string]interface{}{"time_zone": "America/Denver"},
	)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var result humidityReadingsPDFResponse
	readJSON(t, resp, &result)
	require.NotEmpty(t, result.URL)
	return result
}

func downloadHumidityReadingsPDF(t *testing.T, url string) []byte {
	t.Helper()
	resp, err := http.Get(url) //nolint:gosec // URL is minted by the local integration object store.
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	pdf, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return pdf
}

func humidityReadingsPDFPageCount(t *testing.T, path string) int {
	t.Helper()
	info := runPoppler(t, "pdfinfo", path)
	match := regexp.MustCompile(`(?m)^Pages:\s+(\d+)$`).FindStringSubmatch(info)
	require.Len(t, match, 2)
	pageCount, err := strconv.Atoi(match[1])
	require.NoError(t, err)
	return pageCount
}

func runPoppler(t *testing.T, command string, args ...string) string {
	t.Helper()
	output, err := exec.Command(command, args...).CombinedOutput()
	require.NoError(t, err, "%s output: %s", command, output)
	return string(output)
}

func formatIntegrationPDFDate(t *testing.T, value string) string {
	t.Helper()
	date, err := time.Parse("2006-01-02", value)
	require.NoError(t, err)
	return date.Format("January 2, 2006")
}
