//go:build integration

package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJobReportUpsertTenantScoped(t *testing.T) {
	ctx := context.Background()

	// Create a job under the default integration tenant.
	jobResp := doRequest(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
		"insured_first_name": "Report",
		"insured_last_name":  "Owner",
	})
	defer jobResp.Body.Close()
	require.Equal(t, http.StatusCreated, jobResp.StatusCode)
	var job map[string]interface{}
	readJSON(t, jobResp, &job)
	jobID := job["id"].(string)

	jobUUID, err := pgUUIDFromString(jobID)
	require.NoError(t, err)
	tenantUUID, err := pgUUIDFromString(tenantID)
	require.NoError(t, err)

	// Seed an initial report row for the default tenant.
	initial, err := testQueries.UpsertJobReport(ctx, &store.UpsertJobReportParams{
		JobID:       jobUUID,
		TenantID:    tenantUUID,
		ObjectKey:   "reports/initial.pdf",
		Filename:    "initial-job-report.pdf",
		GeneratedAt: pgtype.Timestamptz{Time: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.NoError(t, err)
	assert.Equal(t, "reports/initial.pdf", initial.ObjectKey)

	// A different tenant cannot upsert over that row, even for the same job_id.
	otherTenant, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_report_isolation",
		Name:       "Report Isolation Tenant",
	})
	require.NoError(t, err)

	_, err = testQueries.UpsertJobReport(ctx, &store.UpsertJobReportParams{
		JobID:       jobUUID,
		TenantID:    otherTenant.ID,
		ObjectKey:   "reports/hijacked.pdf",
		Filename:    "hijacked-job-report.pdf",
		GeneratedAt: pgtype.Timestamptz{Time: time.Date(2026, 8, 2, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, pgx.ErrNoRows,
		"mismatched tenant_id must not match the jobs row, so no report row is returned")

	// Verify the owning tenant's existing report is untouched.
	unchanged, err := testQueries.GetJobReport(ctx, &store.GetJobReportParams{
		JobID:    jobUUID,
		TenantID: tenantUUID,
	})
	require.NoError(t, err)
	assert.Equal(t, "reports/initial.pdf", unchanged.ObjectKey)

	// The owning tenant can still update its own report.
	final, err := testQueries.UpsertJobReport(ctx, &store.UpsertJobReportParams{
		JobID:       jobUUID,
		TenantID:    tenantUUID,
		ObjectKey:   "reports/updated.pdf",
		Filename:    "updated-job-report.pdf",
		GeneratedAt: pgtype.Timestamptz{Time: time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.NoError(t, err)
	assert.Equal(t, "reports/updated.pdf", final.ObjectKey)
}

func TestJobReportInitialInsertTenantScoped(t *testing.T) {
	ctx := context.Background()

	// Create a job under the default integration tenant.
	jobResp := doRequest(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
		"insured_first_name": "Insert",
		"insured_last_name":  "Owner",
	})
	defer jobResp.Body.Close()
	require.Equal(t, http.StatusCreated, jobResp.StatusCode)
	var job map[string]interface{}
	readJSON(t, jobResp, &job)
	jobID := job["id"].(string)

	jobUUID, err := pgUUIDFromString(jobID)
	require.NoError(t, err)

	// A different tenant cannot perform the initial insert for that job_id.
	otherTenant, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_initial_insert",
		Name:       "Initial Insert Tenant",
	})
	require.NoError(t, err)

	_, err = testQueries.UpsertJobReport(ctx, &store.UpsertJobReportParams{
		JobID:       jobUUID,
		TenantID:    otherTenant.ID,
		ObjectKey:   "reports/wrong.pdf",
		Filename:    "wrong-job-report.pdf",
		GeneratedAt: pgtype.Timestamptz{Time: time.Date(2026, 8, 4, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, pgx.ErrNoRows)

	// The owning tenant can still perform the initial insert.
	tenantUUID, err := pgUUIDFromString(tenantID)
	require.NoError(t, err)

	created, err := testQueries.UpsertJobReport(ctx, &store.UpsertJobReportParams{
		JobID:       jobUUID,
		TenantID:    tenantUUID,
		ObjectKey:   "reports/owner.pdf",
		Filename:    "owner-job-report.pdf",
		GeneratedAt: pgtype.Timestamptz{Time: time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.NoError(t, err)
	assert.Equal(t, "reports/owner.pdf", created.ObjectKey)
}
