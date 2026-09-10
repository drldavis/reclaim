//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type moistureReadingsResponse struct {
	RoomID           string                       `json:"room_id"`
	DayCount         int                          `json:"day_count"`
	LatestLoggedDate *string                      `json:"latest_logged_date"`
	Days             []moistureReadingDayResponse `json:"days"`
}

type moistureReadingDayResponse struct {
	LoggedDate string                    `json:"logged_date"`
	Readings   []moistureReadingResponse `json:"readings"`
}

type moistureReadingResponse struct {
	ID         string   `json:"id"`
	Material   string   `json:"material"`
	Percentage *float64 `json:"percentage"`
}

func TestMoistureReadingsAPI(t *testing.T) {
	jobID := createJobAs(t, tenantID, userID, "Moisture", "Tester")
	roomID := appendMoistureTestRoom(t, tenantID, userID, jobID, "Living Room")
	secondJobID := createJobAs(t, tenantID, userID, "Second", "Job")
	secondRoomID := appendMoistureTestRoom(t, tenantID, userID, secondJobID, "Kitchen")
	otherTenantID, otherUserID := createHumidityReadingsTestTenant(t)

	olderDate := time.Now().UTC().AddDate(0, 0, -4).Format("2006-01-02")
	newerDate := time.Now().UTC().AddDate(0, 0, -3).Format("2006-01-02")
	concurrentDateOne := time.Now().UTC().AddDate(0, 0, -2).Format("2006-01-02")
	concurrentDateTwo := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
	rowOneID := "11111111-1111-4111-8111-111111111111"
	rowTwoID := "22222222-2222-4222-8222-222222222222"
	rowThreeID := "33333333-3333-4333-8333-333333333333"

	t.Run("migration default returns canonical empty history", func(t *testing.T) {
		history := getMoistureReadings(t, tenantID, userID, jobID, roomID, http.StatusOK)
		assert.Equal(t, roomID, history.RoomID)
		assert.Zero(t, history.DayCount)
		assert.Nil(t, history.LatestLoggedDate)
		assert.NotNil(t, history.Days)
		assert.Empty(t, history.Days)
	})

	t.Run("strict body rejects malformed and incomplete requests", func(t *testing.T) {
		path := moistureReadingsDayPath(jobID, roomID, olderDate)
		cases := []struct {
			name string
			body []byte
		}{
			{name: "unknown field", body: []byte(`{"time_zone":"UTC","readings":[{"id":"` + rowOneID + `","material":"Drywall","percentage":10}],"other":true}`)},
			{name: "missing timezone", body: []byte(`{"readings":[{"id":"` + rowOneID + `","material":"Drywall","percentage":10}]}`)},
			{name: "missing readings", body: []byte(`{"time_zone":"UTC"}`)},
			{name: "malformed JSON", body: []byte(`{"time_zone":"UTC","readings":`)},
			{name: "trailing JSON", body: []byte(`{"time_zone":"UTC","readings":[{"id":"` + rowOneID + `","material":"Drywall","percentage":10}]}{}`)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				resp := doRawRequestAs(t, tenantID, userID, http.MethodPut, path, tc.body, "application/json")
				defer resp.Body.Close()
				assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
			})
		}

		history := getMoistureReadings(t, tenantID, userID, jobID, roomID, http.StatusOK)
		assert.Empty(t, history.Days)
	})

	t.Run("complete day create retry replacement and ordering", func(t *testing.T) {
		olderBody := moistureReadingDayBody([]map[string]interface{}{
			{"id": rowOneID, "material": "  Drywall  ", "percentage": 10.5},
			{"id": rowTwoID, "material": "Drywall", "percentage": nil},
		})
		created := putMoistureReadingDay(t, tenantID, userID, jobID, roomID, olderDate, olderBody, http.StatusOK)
		require.Len(t, created.Readings, 2)
		assert.Equal(t, "Drywall", created.Readings[0].Material)
		assert.Equal(t, rowOneID, created.Readings[0].ID)
		assert.Equal(t, 10.5, *created.Readings[0].Percentage)
		assert.Nil(t, created.Readings[1].Percentage)

		retried := putMoistureReadingDay(t, tenantID, userID, jobID, roomID, olderDate, olderBody, http.StatusOK)
		assert.Equal(t, created, retried)

		replaced := putMoistureReadingDay(
			t, tenantID, userID, jobID, roomID, olderDate,
			moistureReadingDayBody([]map[string]interface{}{
				{"id": rowOneID, "material": "Stud", "percentage": 20},
			}),
			http.StatusOK,
		)
		require.Len(t, replaced.Readings, 1)
		assert.Equal(t, rowOneID, replaced.Readings[0].ID)
		assert.Equal(t, "Stud", replaced.Readings[0].Material)

		putMoistureReadingDay(
			t, tenantID, userID, jobID, roomID, newerDate,
			moistureReadingDayBody([]map[string]interface{}{
				{"id": rowThreeID, "material": "Carpet", "percentage": 30.25},
			}),
			http.StatusOK,
		)

		history := getMoistureReadings(t, tenantID, userID, jobID, roomID, http.StatusOK)
		require.Len(t, history.Days, 2)
		assert.Equal(t, 2, history.DayCount)
		require.NotNil(t, history.LatestLoggedDate)
		assert.Equal(t, newerDate, *history.LatestLoggedDate)
		assert.Equal(t, newerDate, history.Days[0].LoggedDate)
		assert.Equal(t, olderDate, history.Days[1].LoggedDate)
		assert.Equal(t, rowOneID, history.Days[1].Readings[0].ID)
		assert.Len(t, history.Days[1].Readings, 1)
	})

	t.Run("cross-date row conflict leaves both dates unchanged", func(t *testing.T) {
		before := getMoistureReadings(t, tenantID, userID, jobID, roomID, http.StatusOK)
		putMoistureReadingDay(
			t, tenantID, userID, jobID, roomID, newerDate,
			moistureReadingDayBody([]map[string]interface{}{
				{"id": rowOneID, "material": "Conflict", "percentage": 99},
			}),
			http.StatusConflict,
		)
		after := getMoistureReadings(t, tenantID, userID, jobID, roomID, http.StatusOK)
		assert.Equal(t, before, after)
	})

	t.Run("mismatched job room and tenant scopes are hidden", func(t *testing.T) {
		validBody := moistureReadingDayBody([]map[string]interface{}{
			{"id": "44444444-4444-4444-8444-444444444444", "material": "Wood", "percentage": 12},
		})
		cases := []struct {
			name   string
			tid    string
			uid    string
			method string
			path   string
			body   interface{}
		}{
			{name: "mismatched read", tid: tenantID, uid: userID, method: http.MethodGet, path: moistureReadingsPath(secondJobID, roomID)},
			{name: "mismatched write", tid: tenantID, uid: userID, method: http.MethodPut, path: moistureReadingsDayPath(secondJobID, roomID, olderDate), body: validBody},
			{name: "mismatched delete", tid: tenantID, uid: userID, method: http.MethodDelete, path: moistureReadingsDayPath(secondJobID, roomID, olderDate)},
			{name: "cross tenant read", tid: otherTenantID, uid: otherUserID, method: http.MethodGet, path: moistureReadingsPath(jobID, roomID)},
			{name: "cross tenant write", tid: otherTenantID, uid: otherUserID, method: http.MethodPut, path: moistureReadingsDayPath(jobID, roomID, olderDate), body: validBody},
			{name: "cross tenant delete", tid: otherTenantID, uid: otherUserID, method: http.MethodDelete, path: moistureReadingsDayPath(jobID, roomID, olderDate)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				resp := doRequestAs(t, tc.tid, tc.uid, tc.method, tc.path, tc.body)
				defer resp.Body.Close()
				assert.Equal(t, http.StatusNotFound, resp.StatusCode)
			})
		}

		secondHistory := getMoistureReadings(t, tenantID, userID, secondJobID, secondRoomID, http.StatusOK)
		assert.Empty(t, secondHistory.Days)
	})

	t.Run("concurrent writes to different dates retain both days", func(t *testing.T) {
		concurrentJobID := createJobAs(t, tenantID, userID, "Concurrent", "Writer")
		concurrentRoomID := appendMoistureTestRoom(t, tenantID, userID, concurrentJobID, "Office")
		bodies := []map[string]interface{}{
			moistureReadingDayBody([]map[string]interface{}{
				{"id": "55555555-5555-4555-8555-555555555555", "material": "Drywall", "percentage": 11},
			}),
			moistureReadingDayBody([]map[string]interface{}{
				{"id": "66666666-6666-4666-8666-666666666666", "material": "Stud", "percentage": 22},
			}),
		}
		dates := []string{concurrentDateOne, concurrentDateTwo}

		start := make(chan struct{})
		results := make(chan concurrentMoistureResult, 2)
		var ready sync.WaitGroup
		ready.Add(2)
		for index := range dates {
			go func(index int) {
				ready.Done()
				<-start
				status, err := sendMoistureReadingDay(
					tenantID, userID, concurrentJobID, concurrentRoomID, dates[index], bodies[index],
				)
				results <- concurrentMoistureResult{status: status, err: err}
			}(index)
		}
		ready.Wait()
		close(start)
		for range 2 {
			result := <-results
			require.NoError(t, result.err)
			assert.Equal(t, http.StatusOK, result.status)
		}

		history := getMoistureReadings(t, tenantID, userID, concurrentJobID, concurrentRoomID, http.StatusOK)
		require.Len(t, history.Days, 2)
		assert.Equal(t, concurrentDateTwo, history.Days[0].LoggedDate)
		assert.Equal(t, concurrentDateOne, history.Days[1].LoggedDate)
	})

	t.Run("deletion is idempotent", func(t *testing.T) {
		path := moistureReadingsDayPath(jobID, roomID, newerDate)
		for range 2 {
			resp := doRequest(t, http.MethodDelete, path, nil)
			defer resp.Body.Close()
			assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		}
		history := getMoistureReadings(t, tenantID, userID, jobID, roomID, http.StatusOK)
		require.Len(t, history.Days, 1)
		assert.Equal(t, olderDate, history.Days[0].LoggedDate)
	})

	t.Run("public room deletion makes history inaccessible", func(t *testing.T) {
		deleteJobID := createJobAs(t, tenantID, userID, "Delete", "Room")
		deleteRoomID := appendMoistureTestRoom(t, tenantID, userID, deleteJobID, "Bathroom")
		putMoistureReadingDay(
			t, tenantID, userID, deleteJobID, deleteRoomID, olderDate,
			moistureReadingDayBody([]map[string]interface{}{
				{"id": "77777777-7777-4777-8777-777777777777", "material": "Tile", "percentage": 18},
			}),
			http.StatusOK,
		)

		resp := doRequest(t, http.MethodPatch, "/api/v1/jobs/"+deleteJobID, map[string]interface{}{
			"remove_room": map[string]string{"id": deleteRoomID},
		})
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		getMoistureReadings(t, tenantID, userID, deleteJobID, deleteRoomID, http.StatusNotFound)
	})

	t.Run("public job deletion cascades history", func(t *testing.T) {
		deleteJobID := createJobAs(t, tenantID, userID, "Delete", "Job")
		deleteRoomID := appendMoistureTestRoom(t, tenantID, userID, deleteJobID, "Basement")
		putMoistureReadingDay(
			t, tenantID, userID, deleteJobID, deleteRoomID, olderDate,
			moistureReadingDayBody([]map[string]interface{}{
				{"id": "88888888-8888-4888-8888-888888888888", "material": "Concrete", "percentage": 8},
			}),
			http.StatusOK,
		)

		resp := doRequest(t, http.MethodDelete, "/api/v1/jobs/"+deleteJobID, nil)
		defer resp.Body.Close()
		require.Equal(t, http.StatusNoContent, resp.StatusCode)
		getMoistureReadings(t, tenantID, userID, deleteJobID, deleteRoomID, http.StatusNotFound)
	})
}

type concurrentMoistureResult struct {
	status int
	err    error
}

func appendMoistureTestRoom(t *testing.T, tid, uid, jobID, name string) string {
	t.Helper()
	resp := doRequestAs(t, tid, uid, http.MethodPatch, "/api/v1/jobs/"+jobID, map[string]interface{}{
		"room": map[string]string{"name": name},
	})
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var job struct {
		Rooms []struct {
			ID string `json:"id"`
		} `json:"rooms"`
	}
	readJSON(t, resp, &job)
	require.NotEmpty(t, job.Rooms)
	return job.Rooms[len(job.Rooms)-1].ID
}

func moistureReadingsPath(jobID, roomID string) string {
	return "/api/v1/jobs/" + jobID + "/rooms/" + roomID + "/moisture-readings"
}

func moistureReadingsDayPath(jobID, roomID, loggedDate string) string {
	return moistureReadingsPath(jobID, roomID) + "/" + loggedDate
}

func moistureReadingDayBody(readings []map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"time_zone": "UTC", "readings": readings}
}

func getMoistureReadings(
	t *testing.T,
	tid string,
	uid string,
	jobID string,
	roomID string,
	wantStatus int,
) moistureReadingsResponse {
	t.Helper()
	resp := doRequestAs(t, tid, uid, http.MethodGet, moistureReadingsPath(jobID, roomID), nil)
	defer resp.Body.Close()
	require.Equal(t, wantStatus, resp.StatusCode)
	if wantStatus != http.StatusOK {
		return moistureReadingsResponse{}
	}
	var history moistureReadingsResponse
	readJSON(t, resp, &history)
	return history
}

func putMoistureReadingDay(
	t *testing.T,
	tid string,
	uid string,
	jobID string,
	roomID string,
	loggedDate string,
	body map[string]interface{},
	wantStatus int,
) moistureReadingDayResponse {
	t.Helper()
	resp := doRequestAs(t, tid, uid, http.MethodPut, moistureReadingsDayPath(jobID, roomID, loggedDate), body)
	defer resp.Body.Close()
	require.Equal(t, wantStatus, resp.StatusCode)
	if wantStatus != http.StatusOK {
		return moistureReadingDayResponse{}
	}
	var day moistureReadingDayResponse
	readJSON(t, resp, &day)
	return day
}

func sendMoistureReadingDay(
	tid string,
	uid string,
	jobID string,
	roomID string,
	loggedDate string,
	body map[string]interface{},
) (int, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequest(
		http.MethodPut,
		baseURL+moistureReadingsDayPath(jobID, roomID, loggedDate),
		bytes.NewReader(encoded),
	)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Tenant-ID", tid)
	req.Header.Set("X-Test-User-ID", uid)
	req.Header.Set("X-Test-Clerk-User-ID", "user_"+tid)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, fmt.Errorf("unexpected response status %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}
