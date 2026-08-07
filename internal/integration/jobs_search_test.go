//go:build integration

package integration

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type searchJobResponse struct {
	ID string `json:"id"`
}

func TestJobsSearch(t *testing.T) {
	ctx := context.Background()
	searchTenant, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_jobs_search_a",
		Name:       "Jobs Search Tenant A",
	})
	require.NoError(t, err)
	searchUser, err := testQueries.UpsertUser(ctx, &store.UpsertUserParams{
		TenantID:    searchTenant.ID,
		ClerkUserID: "user_jobs_search_a",
		Email:       "search-a@example.com",
		Name:        "Search User A",
	})
	require.NoError(t, err)

	otherTenant, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_jobs_search_b",
		Name:       "Jobs Search Tenant B",
	})
	require.NoError(t, err)
	otherUser, err := testQueries.UpsertUser(ctx, &store.UpsertUserParams{
		TenantID:    otherTenant.ID,
		ClerkUserID: "user_jobs_search_b",
		Email:       "search-b@example.com",
		Name:        "Search User B",
	})
	require.NoError(t, err)

	searchTenantID := pgUUIDToString(searchTenant.ID)
	searchUserID := pgUUIDToString(searchUser.ID)
	otherTenantID := pgUUIDToString(otherTenant.ID)
	otherUserID := pgUUIDToString(otherUser.ID)

	createJob := func(t *testing.T, body map[string]interface{}) string {
		t.Helper()
		resp := doRequestAs(t, searchTenantID, searchUserID, http.MethodPost, "/api/v1/jobs", body)
		defer resp.Body.Close()
		require.Equal(t, http.StatusCreated, resp.StatusCode)
		var job searchJobResponse
		readJSON(t, resp, &job)
		require.NotEmpty(t, job.ID)
		return job.ID
	}
	listJobsAs := func(t *testing.T, tid, uid, path string) []searchJobResponse {
		t.Helper()
		resp := doRequestAs(t, tid, uid, http.MethodGet, path, nil)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var jobs []searchJobResponse
		readJSON(t, resp, &jobs)
		return jobs
	}
	listJobs := func(t *testing.T, term string) []searchJobResponse {
		t.Helper()
		return listJobsAs(t, searchTenantID, searchUserID, "/api/v1/jobs?search="+url.QueryEscape(term))
	}
	jobIDs := func(jobs []searchJobResponse) []string {
		ids := make([]string, len(jobs))
		for i, job := range jobs {
			ids[i] = job.ID
		}
		return ids
	}

	aliceID := createJob(t, map[string]interface{}{
		"insured_first_name": "Alice",
		"insured_last_name":  "Smith",
		"property_address":   "101 Maple Street",
		"claim_number":       "CLM-ALPHA",
	})
	bobID := createJob(t, map[string]interface{}{
		"insured_first_name": "Bob",
		"insured_last_name":  "Jones",
		"property_address":   "202 Percent Plaza",
		"claim_number":       "CLAIM-50%LITERAL",
	})
	carolID := createJob(t, map[string]interface{}{
		"insured_first_name": "Carol",
		"insured_last_name":  "Smith",
		"property_address":   "303 Oak Road",
		"claim_number":       "CLM-CAROL",
	})

	t.Run("omitted search returns all jobs newest first", func(t *testing.T) {
		jobs := listJobsAs(t, searchTenantID, searchUserID, "/api/v1/jobs")
		assert.Equal(t, []string{carolID, bobID, aliceID}, jobIDs(jobs))
	})

	t.Run("blank search is a no-op", func(t *testing.T) {
		expected := []string{carolID, bobID, aliceID}
		assert.Equal(t, expected, jobIDs(listJobs(t, "")))
		assert.Equal(t, expected, jobIDs(listJobs(t, "   ")))
	})

	t.Run("matches first name", func(t *testing.T) {
		assert.Equal(t, []string{aliceID}, jobIDs(listJobs(t, "Alice")))
	})

	t.Run("matches last name", func(t *testing.T) {
		assert.Equal(t, []string{bobID}, jobIDs(listJobs(t, "Jones")))
	})

	t.Run("matches tokens spanning name columns", func(t *testing.T) {
		assert.Equal(t, []string{aliceID}, jobIDs(listJobs(t, "Alice Smith")))
	})

	t.Run("matches property address fragment", func(t *testing.T) {
		assert.Equal(t, []string{carolID}, jobIDs(listJobs(t, "303 Oak")))
	})

	t.Run("matches claim number", func(t *testing.T) {
		assert.Equal(t, []string{bobID}, jobIDs(listJobs(t, "CLAIM-50")))
	})

	t.Run("matches case insensitively", func(t *testing.T) {
		assert.Equal(t, []string{aliceID}, jobIDs(listJobs(t, "aLiCe")))
	})

	t.Run("treats percent as a literal", func(t *testing.T) {
		assert.Equal(t, []string{bobID}, jobIDs(listJobs(t, "%")))
	})

	t.Run("requires every token across fields", func(t *testing.T) {
		assert.Equal(t, []string{aliceID}, jobIDs(listJobs(t, "Smith Maple")))
	})

	t.Run("preserves tenant isolation", func(t *testing.T) {
		jobs := listJobsAs(t, otherTenantID, otherUserID, "/api/v1/jobs?search=Alice")
		assert.Empty(t, jobs)
	})

	// Must stay last: unlike every subtest above, this one adds jobs to the
	// shared fixture tenant. The earlier "omitted search returns all jobs"
	// case asserts an exact three-element list, so a subtest appended after
	// this one — or a t.Parallel() anywhere in this function — fails there
	// rather than here, which is a confusing place to land.
	t.Run("composes with pagination", func(t *testing.T) {
		oldestID := createJob(t, map[string]interface{}{
			"insured_first_name": "PageMarker",
			"insured_last_name":  "Oldest",
		})
		createJob(t, map[string]interface{}{
			"insured_first_name": "PageMarker",
			"insured_last_name":  "Middle",
		})
		createJob(t, map[string]interface{}{
			"insured_first_name": "PageMarker",
			"insured_last_name":  "Newest",
		})

		jobs := listJobsAs(t, searchTenantID, searchUserID,
			"/api/v1/jobs?search=PageMarker&limit=2&offset=2")
		require.Len(t, jobs, 1)
		assert.Equal(t, oldestID, jobs[0].ID)
	})
}
