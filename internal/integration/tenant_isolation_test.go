//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTenantIsolation verifies that one tenant cannot read or modify another
// tenant's data across all job and line-item endpoints. Each subtest builds
// its own dedicated servers so this test has no shared state with TestAPI.
func TestTenantIsolation(t *testing.T) {
	ctx := context.Background()

	// Seed two isolated tenants for this test.
	tA, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_isolation_a",
		Name:       "Isolation Tenant A",
	})
	require.NoError(t, err)
	tB, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_isolation_b",
		Name:       "Isolation Tenant B",
	})
	require.NoError(t, err)

	uA, err := testQueries.UpsertUser(ctx, &store.UpsertUserParams{
		TenantID:    tA.ID,
		ClerkUserID: "user_isolation_a",
		Email:       "a@isolation.test",
		Name:        "User A",
	})
	require.NoError(t, err)
	uB, err := testQueries.UpsertUser(ctx, &store.UpsertUserParams{
		TenantID:    tB.ID,
		ClerkUserID: "user_isolation_b",
		Email:       "b@isolation.test",
		Name:        "User B",
	})
	require.NoError(t, err)

	tidA := pgUUIDToString(tA.ID)
	tidB := pgUUIDToString(tB.ID)

	tsA := httptest.NewServer(buildApp(testQueries, tidA, pgUUIDToString(uA.ID)))
	defer tsA.Close()
	tsB := httptest.NewServer(buildApp(testQueries, tidB, pgUUIDToString(uB.ID)))
	defer tsB.Close()

	// --- Setup: create a job and line item owned by tenant A ---

	jobResp := doRequestTo(t, tsA.URL, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
		"insured_first_name": "Alice",
		"insured_last_name":  "Owner",
		"property_address":   "1 Private Lane",
	})
	defer jobResp.Body.Close()
	require.Equal(t, http.StatusCreated, jobResp.StatusCode)
	var job map[string]interface{}
	readJSON(t, jobResp, &job)
	jobID := job["id"].(string)

	liResp := doRequestTo(t, tsA.URL, http.MethodPost, "/api/v1/jobs/"+jobID+"/line-items", map[string]interface{}{
		"item_name":  "Tear Out Drywall - SF",
		"quantities": map[string]string{"room-1": "50 SF"},
	})
	defer liResp.Body.Close()
	require.Equal(t, http.StatusCreated, liResp.StatusCode)
	var li map[string]interface{}
	readJSON(t, liResp, &li)
	lineItemID := li["id"].(string)

	// --- Tenant B cannot see tenant A's jobs in list ---

	t.Run("GET /jobs returns empty list for tenant B", func(t *testing.T) {
		resp := doRequestTo(t, tsB.URL, http.MethodGet, "/api/v1/jobs", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var jobs []json.RawMessage
		readJSON(t, resp, &jobs)
		assert.Empty(t, jobs, "tenant B must not see tenant A's jobs")
	})

	// --- Tenant B cannot access tenant A's job by ID ---

	t.Run("GET /jobs/:id returns 404 for tenant B", func(t *testing.T) {
		resp := doRequestTo(t, tsB.URL, http.MethodGet, "/api/v1/jobs/"+jobID, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("PATCH /jobs/:id returns 404 for tenant B", func(t *testing.T) {
		resp := doRequestTo(t, tsB.URL, http.MethodPatch, "/api/v1/jobs/"+jobID, map[string]interface{}{
			"insured_first_name": "Hacker",
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("DELETE /jobs/:id returns 404 for tenant B", func(t *testing.T) {
		resp := doRequestTo(t, tsB.URL, http.MethodDelete, "/api/v1/jobs/"+jobID, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	// --- Tenant B cannot access tenant A's line items ---

	// ListLineItems JOINs on tenant_id, so the result is an empty list rather
	// than 404 — tenant B learns nothing about the job or its contents.
	t.Run("GET /jobs/:id/line-items returns empty list for tenant B", func(t *testing.T) {
		resp := doRequestTo(t, tsB.URL, http.MethodGet, "/api/v1/jobs/"+jobID+"/line-items", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var items []json.RawMessage
		readJSON(t, resp, &items)
		assert.Empty(t, items, "tenant B must not see tenant A's line items")
	})

	t.Run("POST /jobs/:id/line-items returns 404 for tenant B", func(t *testing.T) {
		resp := doRequestTo(t, tsB.URL, http.MethodPost, "/api/v1/jobs/"+jobID+"/line-items", map[string]interface{}{
			"item_name": "Stolen Item",
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("PATCH /line-items/:id returns 404 for tenant B", func(t *testing.T) {
		resp := doRequestTo(t, tsB.URL, http.MethodPatch, "/api/v1/line-items/"+lineItemID, map[string]string{
			"room-1": "999 SF",
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("DELETE /line-items/:id returns 404 for tenant B", func(t *testing.T) {
		resp := doRequestTo(t, tsB.URL, http.MethodDelete, "/api/v1/line-items/"+lineItemID, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	// --- Verify tenant A's data is untouched after all of tenant B's attempts ---

	t.Run("tenant A job is unchanged after tenant B attempts", func(t *testing.T) {
		resp := doRequestTo(t, tsA.URL, http.MethodGet, "/api/v1/jobs/"+jobID, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var got map[string]interface{}
		readJSON(t, resp, &got)
		assert.Equal(t, "Alice", got["insured_first_name"])
		assert.Equal(t, "1 Private Lane", got["property_address"])
	})

	t.Run("tenant A line item is unchanged after tenant B attempts", func(t *testing.T) {
		resp := doRequestTo(t, tsA.URL, http.MethodGet, "/api/v1/jobs/"+jobID+"/line-items", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var items []map[string]interface{}
		readJSON(t, resp, &items)
		require.Len(t, items, 1)
		quantities := items[0]["quantities"].(map[string]interface{})
		assert.Equal(t, "50 SF", quantities["room-1"])
	})
}
