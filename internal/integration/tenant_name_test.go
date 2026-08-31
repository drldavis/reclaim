//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUpsertTenantPreservesName verifies that UpsertTenant does not overwrite
// an existing non-empty company name when a subsequent Clerk lookup fails and
// returns an empty string.
func TestUpsertTenantPreservesName(t *testing.T) {
	ctx := context.Background()

	// 1. Upsert a tenant with a non-empty name.
	first, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_preserve_name",
		Name:       "Acme Restoration",
	})
	require.NoError(t, err)
	assert.Equal(t, "Acme Restoration", first.Name)

	// 2. Upsert the same clerk_org_id with an empty name (simulating a failed
	//    Clerk org lookup on the second employee's sign-in).
	second, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_preserve_name",
		Name:       "",
	})
	require.NoError(t, err)
	assert.Equal(t, "Acme Restoration", second.Name, "empty incoming name must not blank the stored name")

	// 3. Upsert the same clerk_org_id with a new non-empty name (simulating an
	//    org rename in Clerk).
	third, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_preserve_name",
		Name:       "Acme Water Damage",
	})
	require.NoError(t, err)
	assert.Equal(t, "Acme Water Damage", third.Name, "non-empty incoming name must still overwrite")
}
