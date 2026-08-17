//go:build integration

package integration

import (
	"context"
	"maps"
	"net/http"
	"testing"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type moistureLogResponse struct {
	JobID            string                  `json:"job_id"`
	WaterCategory    *string                 `json:"water_category"`
	LatestLoggedDate *string                 `json:"latest_logged_date"`
	Entries          []moistureEntryResponse `json:"entries"`
}

type moistureEntryResponse struct {
	ID         string                        `json:"id"`
	LoggedDate string                        `json:"logged_date"`
	Readings   map[string]map[string]float64 `json:"readings"`
	CreatedAt  time.Time                     `json:"created_at"`
	UpdatedAt  time.Time                     `json:"updated_at"`
}

func TestDailyMoistureLogAPI(t *testing.T) {
	jobID := createJobAs(t, tenantID, userID, "Moisture", "Tester")
	secondJobID := createJobAs(t, tenantID, userID, "Second", "Job")
	otherTenantID, otherUserID := createMoistureTestTenant(t)
	foreignJobID := createJobAs(t, otherTenantID, otherUserID, "Foreign", "Owner")

	today := time.Now().UTC().Format("2006-01-02")
	olderDate := time.Now().UTC().AddDate(0, 0, -2).Format("2006-01-02")
	newerDate := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")

	t.Run("new job has an empty logical log", func(t *testing.T) {
		log := getMoistureLog(t, tenantID, userID, jobID, http.StatusOK)
		assert.Equal(t, jobID, log.JobID)
		assert.Nil(t, log.WaterCategory)
		assert.Nil(t, log.LatestLoggedDate)
		assert.NotNil(t, log.Entries)
		assert.Empty(t, log.Entries)

		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/moisture-log", nil)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var responseFields map[string]interface{}
		readJSON(t, resp, &responseFields)
		assert.NotContains(t, responseFields, "entry_count")
	})

	t.Run("category can be set and cleared without changing the job", func(t *testing.T) {
		jobBefore := getJobResponse(t, tenantID, userID, jobID)

		resp := doRequest(t, http.MethodPut, "/api/v1/jobs/"+jobID+"/water-category", map[string]interface{}{
			"water_category": "cat_2",
		})
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var setResult struct {
			WaterCategory *string `json:"water_category"`
		}
		readJSON(t, resp, &setResult)
		require.NotNil(t, setResult.WaterCategory)
		assert.Equal(t, "cat_2", *setResult.WaterCategory)

		log := getMoistureLog(t, tenantID, userID, jobID, http.StatusOK)
		require.NotNil(t, log.WaterCategory)
		assert.Equal(t, "cat_2", *log.WaterCategory)

		jobAfterSet := getJobResponse(t, tenantID, userID, jobID)
		assertJobOnlyCategoryChanged(t, jobBefore, jobAfterSet)

		clearResp := doRequest(t, http.MethodPut, "/api/v1/jobs/"+jobID+"/water-category", map[string]interface{}{
			"water_category": nil,
		})
		defer clearResp.Body.Close()
		require.Equal(t, http.StatusOK, clearResp.StatusCode)
		var clearResult struct {
			WaterCategory *string `json:"water_category"`
		}
		readJSON(t, clearResp, &clearResult)
		assert.Nil(t, clearResult.WaterCategory)

		jobAfterClear := getJobResponse(t, tenantID, userID, jobID)
		assertJobOnlyCategoryChanged(t, jobBefore, jobAfterClear)
	})

	t.Run("category transport validation is strict", func(t *testing.T) {
		cases := []struct {
			name string
			body []byte
		}{
			{name: "missing category", body: []byte(`{}`)},
			{name: "invalid category", body: []byte(`{"water_category":"cat_4"}`)},
			{name: "unknown field", body: []byte(`{"water_category":"cat_1","other":true}`)},
			{name: "truncated JSON", body: []byte(`{"water_category":`)},
			{name: "trailing JSON", body: []byte(`{"water_category":"cat_1"}{"water_category":"cat_2"}`)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				resp := doRawRequestAs(
					t, tenantID, userID, http.MethodPut,
					"/api/v1/jobs/"+jobID+"/water-category", tc.body, "application/json",
				)
				defer resp.Body.Close()
				assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
			})
		}

		foreignResp := doRequestAs(
			t, otherTenantID, otherUserID, http.MethodPut,
			"/api/v1/jobs/"+jobID+"/water-category",
			map[string]interface{}{"water_category": "cat_1"},
		)
		defer foreignResp.Body.Close()
		assert.Equal(t, http.StatusNotFound, foreignResp.StatusCode)
	})

	t.Run("entry rejects server-local timezone and strict-body violations", func(t *testing.T) {
		localBody := moistureEntryBody(olderDate, "Local", map[string]interface{}{})
		resp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/moisture-log/entries", localBody)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		unknownBody := []byte(`{"logged_date":"` + olderDate + `","time_zone":"UTC","readings":` +
			string(emptyMoistureReadingsBody()) + `,"other":true}`)
		unknownResp := doRawRequestAs(
			t, tenantID, userID, http.MethodPost,
			"/api/v1/jobs/"+jobID+"/moisture-log/entries", unknownBody, "application/json",
		)
		defer unknownResp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, unknownResp.StatusCode)

		trailingBody := []byte(`{"logged_date":"` + olderDate + `","time_zone":"UTC","readings":` +
			string(emptyMoistureReadingsBody()) + `}{}`)
		trailingResp := doRawRequestAs(
			t, tenantID, userID, http.MethodPost,
			"/api/v1/jobs/"+jobID+"/moisture-log/entries", trailingBody, "application/json",
		)
		defer trailingResp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, trailingResp.StatusCode)
	})

	var dateOnlyEntry moistureEntryResponse
	var populatedEntry moistureEntryResponse
	t.Run("create date-only and populated entries", func(t *testing.T) {
		dateOnlyEntry = createMoistureEntry(
			t, tenantID, userID, jobID,
			moistureEntryBody(olderDate, "UTC", map[string]interface{}{}),
		)
		populatedEntry = createMoistureEntry(
			t, tenantID, userID, jobID,
			moistureEntryBody(newerDate, "UTC", map[string]interface{}{
				"relative_humidity": 42.25,
				"temperature":       71.5,
				"gpp":               48,
			}),
		)

		assert.Len(t, dateOnlyEntry.Readings, 6)
		for _, readings := range dateOnlyEntry.Readings {
			assert.Empty(t, readings)
		}

		log := getMoistureLog(t, tenantID, userID, jobID, http.StatusOK)
		require.Len(t, log.Entries, 2)
		require.NotNil(t, log.LatestLoggedDate)
		assert.Equal(t, newerDate, *log.LatestLoggedDate)
		assert.Equal(t, newerDate, log.Entries[0].LoggedDate)
		assert.Equal(t, olderDate, log.Entries[1].LoggedDate)
		assert.Equal(t, 42.25, log.Entries[0].Readings["affected_area"]["relative_humidity"])
	})

	t.Run("duplicate create conflicts and leaves one row for the date", func(t *testing.T) {
		resp := doRequest(
			t, http.MethodPost, "/api/v1/jobs/"+jobID+"/moisture-log/entries",
			moistureEntryBody(olderDate, "UTC", map[string]interface{}{}),
		)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusConflict, resp.StatusCode)

		log := getMoistureLog(t, tenantID, userID, jobID, http.StatusOK)
		assert.Len(t, log.Entries, 2)
	})

	t.Run("replacement into an occupied date conflicts without changing the entry", func(t *testing.T) {
		resp := doRequest(
			t, http.MethodPut,
			"/api/v1/jobs/"+jobID+"/moisture-log/entries/"+dateOnlyEntry.ID,
			moistureEntryBody(newerDate, "UTC", map[string]interface{}{"temperature": 60}),
		)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusConflict, resp.StatusCode)

		log := getMoistureLog(t, tenantID, userID, jobID, http.StatusOK)
		entry := findMoistureEntry(t, log, dateOnlyEntry.ID)
		assert.Equal(t, olderDate, entry.LoggedDate)
		assert.Empty(t, entry.Readings["affected_area"])
	})

	t.Run("replacement preserves identity and replaces all readings", func(t *testing.T) {
		resp := doRequest(
			t, http.MethodPut,
			"/api/v1/jobs/"+jobID+"/moisture-log/entries/"+populatedEntry.ID,
			moistureEntryBody(today, "UTC", map[string]interface{}{"temperature": 69.25}),
		)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var replaced moistureEntryResponse
		readJSON(t, resp, &replaced)

		assert.Equal(t, populatedEntry.ID, replaced.ID)
		assert.Equal(t, populatedEntry.CreatedAt, replaced.CreatedAt)
		assert.True(t, replaced.UpdatedAt.After(populatedEntry.UpdatedAt))
		assert.Equal(t, today, replaced.LoggedDate)
		assert.Equal(t, 69.25, replaced.Readings["affected_area"]["temperature"])
		assert.NotContains(t, replaced.Readings["affected_area"], "relative_humidity")
		assert.NotContains(t, replaced.Readings["affected_area"], "gpp")
		populatedEntry = replaced
	})

	t.Run("invalid replacement leaves the complete entry unchanged", func(t *testing.T) {
		resp := doRequest(
			t, http.MethodPut,
			"/api/v1/jobs/"+jobID+"/moisture-log/entries/"+populatedEntry.ID,
			moistureEntryBody(olderDate, "UTC", map[string]interface{}{"temperature": 69.251}),
		)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		log := getMoistureLog(t, tenantID, userID, jobID, http.StatusOK)
		entry := findMoistureEntry(t, log, populatedEntry.ID)
		assert.Equal(t, populatedEntry.LoggedDate, entry.LoggedDate)
		assert.Equal(t, populatedEntry.CreatedAt, entry.CreatedAt)
		assert.Equal(t, populatedEntry.UpdatedAt, entry.UpdatedAt)
		assert.Equal(t, populatedEntry.Readings, entry.Readings)
	})

	t.Run("replace and delete hide wrong job tenant and identifiers", func(t *testing.T) {
		validBody := moistureEntryBody(today, "UTC", map[string]interface{}{})
		cases := []struct {
			name   string
			tid    string
			uid    string
			method string
			path   string
			body   interface{}
		}{
			{
				name: "replace under wrong job", tid: tenantID, uid: userID, method: http.MethodPut,
				path: "/api/v1/jobs/" + secondJobID + "/moisture-log/entries/" + populatedEntry.ID, body: validBody,
			},
			{
				name: "delete under wrong job", tid: tenantID, uid: userID, method: http.MethodDelete,
				path: "/api/v1/jobs/" + secondJobID + "/moisture-log/entries/" + populatedEntry.ID,
			},
			{
				name: "cross-tenant replace", tid: otherTenantID, uid: otherUserID, method: http.MethodPut,
				path: "/api/v1/jobs/" + jobID + "/moisture-log/entries/" + populatedEntry.ID, body: validBody,
			},
			{
				name: "cross-tenant delete", tid: otherTenantID, uid: otherUserID, method: http.MethodDelete,
				path: "/api/v1/jobs/" + jobID + "/moisture-log/entries/" + populatedEntry.ID,
			},
			{
				name: "missing entry", tid: tenantID, uid: userID, method: http.MethodDelete,
				path: "/api/v1/jobs/" + jobID + "/moisture-log/entries/00000000-0000-0000-0000-000000000000",
			},
			{
				name: "malformed replace id", tid: tenantID, uid: userID, method: http.MethodPut,
				path: "/api/v1/jobs/" + jobID + "/moisture-log/entries/not-a-uuid", body: validBody,
			},
			{
				name: "malformed delete id", tid: tenantID, uid: userID, method: http.MethodDelete,
				path: "/api/v1/jobs/" + jobID + "/moisture-log/entries/not-a-uuid",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				resp := doRequestAs(t, tc.tid, tc.uid, tc.method, tc.path, tc.body)
				defer resp.Body.Close()
				assert.Equal(t, http.StatusNotFound, resp.StatusCode)
			})
		}
	})

	t.Run("delete refreshes the logical log and repeated delete is not found", func(t *testing.T) {
		path := "/api/v1/jobs/" + jobID + "/moisture-log/entries/" + dateOnlyEntry.ID
		resp := doRequest(t, http.MethodDelete, path, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)

		log := getMoistureLog(t, tenantID, userID, jobID, http.StatusOK)
		require.Len(t, log.Entries, 1)
		assert.Equal(t, populatedEntry.ID, log.Entries[0].ID)

		repeatResp := doRequest(t, http.MethodDelete, path, nil)
		defer repeatResp.Body.Close()
		assert.Equal(t, http.StatusNotFound, repeatResp.StatusCode)
	})

	t.Run("cross-tenant create cannot add to a foreign job", func(t *testing.T) {
		resp := doRequestAs(
			t, tenantID, userID, http.MethodPost,
			"/api/v1/jobs/"+foreignJobID+"/moisture-log/entries",
			moistureEntryBody(today, "UTC", map[string]interface{}{"temperature": 70}),
		)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)

		foreignLog := getMoistureLog(t, otherTenantID, otherUserID, foreignJobID, http.StatusOK)
		assert.Empty(t, foreignLog.Entries)
	})

	t.Run("cross-tenant read cannot access a foreign moisture log", func(t *testing.T) {
		getMoistureLog(t, tenantID, userID, foreignJobID, http.StatusNotFound)
	})

	t.Run("deleting a job makes its cascaded moisture log inaccessible", func(t *testing.T) {
		cascadeJobID := createJobAs(t, tenantID, userID, "Cascade", "Owner")
		createMoistureEntry(
			t, tenantID, userID, cascadeJobID,
			moistureEntryBody(today, "UTC", map[string]interface{}{}),
		)

		deleteResp := doRequest(t, http.MethodDelete, "/api/v1/jobs/"+cascadeJobID, nil)
		defer deleteResp.Body.Close()
		require.Equal(t, http.StatusNoContent, deleteResp.StatusCode)

		getMoistureLog(t, tenantID, userID, cascadeJobID, http.StatusNotFound)
	})
}

func createMoistureTestTenant(t *testing.T) (string, string) {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UTC().Format("150405.000000000")
	tenant, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_moisture_" + suffix,
		Name:       "Moisture Tenant",
	})
	require.NoError(t, err)
	user, err := testQueries.UpsertUser(ctx, &store.UpsertUserParams{
		TenantID:    tenant.ID,
		ClerkUserID: "user_moisture_" + suffix,
		Email:       "moisture-" + suffix + "@example.com",
		Name:        "Moisture User",
	})
	require.NoError(t, err)
	return pgUUIDToString(tenant.ID), pgUUIDToString(user.ID)
}

func createJobAs(t *testing.T, tid, uid, firstName, lastName string) string {
	t.Helper()
	resp := doRequestAs(t, tid, uid, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
		"insured_first_name": firstName,
		"insured_last_name":  lastName,
	})
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var job map[string]interface{}
	readJSON(t, resp, &job)
	jobID, ok := job["id"].(string)
	require.True(t, ok)
	return jobID
}

func getJobResponse(t *testing.T, tid, uid, jobID string) map[string]interface{} {
	t.Helper()
	resp := doRequestAs(t, tid, uid, http.MethodGet, "/api/v1/jobs/"+jobID, nil)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var job map[string]interface{}
	readJSON(t, resp, &job)
	return job
}

func assertJobOnlyCategoryChanged(
	t *testing.T,
	before map[string]interface{},
	after map[string]interface{},
) {
	t.Helper()
	comparableBefore := maps.Clone(before)
	comparableAfter := maps.Clone(after)
	delete(comparableBefore, "water_category")
	delete(comparableBefore, "updated_at")
	delete(comparableAfter, "water_category")
	delete(comparableAfter, "updated_at")
	assert.Equal(t, comparableBefore, comparableAfter)
}

func createMoistureEntry(
	t *testing.T,
	tid string,
	uid string,
	jobID string,
	body map[string]interface{},
) moistureEntryResponse {
	t.Helper()
	resp := doRequestAs(
		t, tid, uid, http.MethodPost,
		"/api/v1/jobs/"+jobID+"/moisture-log/entries", body,
	)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var entry moistureEntryResponse
	readJSON(t, resp, &entry)
	return entry
}

func getMoistureLog(
	t *testing.T,
	tid string,
	uid string,
	jobID string,
	wantStatus int,
) moistureLogResponse {
	t.Helper()
	resp := doRequestAs(t, tid, uid, http.MethodGet, "/api/v1/jobs/"+jobID+"/moisture-log", nil)
	defer resp.Body.Close()
	require.Equal(t, wantStatus, resp.StatusCode)
	if wantStatus != http.StatusOK {
		return moistureLogResponse{}
	}
	var log moistureLogResponse
	readJSON(t, resp, &log)
	return log
}

func findMoistureEntry(t *testing.T, log moistureLogResponse, entryID string) moistureEntryResponse {
	t.Helper()
	for _, entry := range log.Entries {
		if entry.ID == entryID {
			return entry
		}
	}
	require.FailNow(t, "moisture entry not found", entryID)
	return moistureEntryResponse{}
}

func moistureEntryBody(
	date string,
	timeZone string,
	affectedArea map[string]interface{},
) map[string]interface{} {
	return map[string]interface{}{
		"logged_date": date,
		"time_zone":   timeZone,
		"readings": map[string]interface{}{
			"affected_area":   affectedArea,
			"unaffected_area": map[string]interface{}{},
			"outdoors":        map[string]interface{}{},
			"dehumidifier_1":  map[string]interface{}{},
			"dehumidifier_2":  map[string]interface{}{},
			"ac_unit":         map[string]interface{}{},
		},
	}
}

func emptyMoistureReadingsBody() []byte {
	return []byte(`{
		"affected_area":{},
		"unaffected_area":{},
		"outdoors":{},
		"dehumidifier_1":{},
		"dehumidifier_2":{},
		"ac_unit":{}
	}`)
}
