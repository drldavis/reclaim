//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTenantIsolation verifies that one tenant cannot read or modify another
// tenant's data across all job and line-item endpoints.
func TestTenantIsolation(t *testing.T) {
	ctx := context.Background()

	// Seed a second tenant. Tenant A is the existing global test tenant.
	otherTenant, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_isolation_b",
		Name:       "Isolation Tenant B",
	})
	require.NoError(t, err)
	otherUser, err := testQueries.UpsertUser(ctx, &store.UpsertUserParams{
		TenantID:    otherTenant.ID,
		ClerkUserID: "user_isolation_b",
		Email:       "b@isolation.test",
		Name:        "User B",
	})
	require.NoError(t, err)

	otherTenantID := pgUUIDToString(otherTenant.ID)
	otherUserID := pgUUIDToString(otherUser.ID)

	// --- Setup: create a job and line item as tenant A ---

	jobID := mustCreate(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
		"insured_first_name": "Alice",
		"insured_last_name":  "Owner",
		"property_address":   "1 Private Lane",
	})
	roomID := appendImageTestRoom(t, jobID, "Private Room")
	lineItemID := mustCreate(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/line-items", map[string]interface{}{
		"item_name": "Tear Out Drywall - SF",
		"item_data": map[string]interface{}{
			roomID: map[string]interface{}{"count": "50 SF", "booleans": map[string]interface{}{}, "selections": map[string]interface{}{}},
		},
	})

	// --- Tenant B cannot see tenant A's jobs in the list ---

	t.Run("GET /jobs returns empty list for other tenant", func(t *testing.T) {
		resp := doRequestAs(t, otherTenantID, otherUserID, http.MethodGet, "/api/v1/jobs", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var jobs []json.RawMessage
		readJSON(t, resp, &jobs)
		assert.Empty(t, jobs)
	})

	// ListLineItems JOINs on tenant_id, so the result is an empty list rather
	// than 404 — the other tenant learns nothing about the job or its contents.
	t.Run("GET /jobs/:id/line-items returns empty list for other tenant", func(t *testing.T) {
		resp := doRequestAs(t, otherTenantID, otherUserID, http.MethodGet, "/api/v1/jobs/"+jobID+"/line-items", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var items []json.RawMessage
		readJSON(t, resp, &items)
		assert.Empty(t, items)
	})

	// --- All write and direct-read endpoints return 404 for the other tenant ---

	crossTenantCases := []struct {
		method string
		path   string
		body   interface{}
	}{
		{http.MethodGet, "/api/v1/jobs/" + jobID, nil},
		{http.MethodPatch, "/api/v1/jobs/" + jobID, map[string]interface{}{"insured_first_name": "Hacker"}},
		{http.MethodDelete, "/api/v1/jobs/" + jobID, nil},
		{http.MethodPost, "/api/v1/jobs/" + jobID + "/line-items", map[string]interface{}{"item_name": "Stolen Item"}},
		{http.MethodPut, "/api/v1/line-items/" + lineItemID + "/values/" + roomID, map[string]interface{}{
			"count": "999 SF", "booleans": map[string]interface{}{}, "selections": map[string]interface{}{},
		}},
		{http.MethodDelete, "/api/v1/line-items/" + lineItemID, nil},
	}
	for _, tc := range crossTenantCases {
		t.Run(tc.method+" "+tc.path+" returns 404 for other tenant", func(t *testing.T) {
			resp := doRequestAs(t, otherTenantID, otherUserID, tc.method, tc.path, tc.body)
			defer resp.Body.Close()
			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		})
	}

	// --- Verify tenant A's data is untouched after all of the other tenant's attempts ---

	t.Run("tenant A job is unchanged", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID, nil)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var got map[string]interface{}
		readJSON(t, resp, &got)
		assert.Equal(t, "Alice", got["insured_first_name"])
		assert.Equal(t, "1 Private Lane", got["property_address"])
	})

	t.Run("tenant A line item is unchanged", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/line-items", nil)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var items []map[string]interface{}
		readJSON(t, resp, &items)
		require.Len(t, items, 1)
		room1 := items[0]["item_data"].(map[string]interface{})[roomID].(map[string]interface{})
		assert.Equal(t, "50 SF", room1["count"])
	})
}

// mustCreate posts to path as the default tenant and returns the created resource's id.
func mustCreate(t *testing.T, method, path string, body interface{}) string {
	t.Helper()
	resp := doRequest(t, method, path, body)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var result map[string]interface{}
	readJSON(t, resp, &result)
	return result["id"].(string)
}
