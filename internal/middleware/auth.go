package middleware

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	clerkjwt "github.com/clerk/clerk-sdk-go/v2/jwt"
	clerkuser "github.com/clerk/clerk-sdk-go/v2/user"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

const (
	ContextKeyTenantID    = "tenantID"
	ContextKeyUserID      = "userID"
	ContextKeyClerkUserID = "clerkUserID"
)

// TenantIDFromCtx retrieves the resolved tenant UUID from the Echo context.
func TenantIDFromCtx(c echo.Context) (string, bool) {
	v, ok := c.Get(ContextKeyTenantID).(string)
	return v, ok
}

// UserIDFromCtx retrieves the resolved user UUID from the Echo context.
func UserIDFromCtx(c echo.Context) (string, bool) {
	v, ok := c.Get(ContextKeyUserID).(string)
	return v, ok
}

// ClerkUserIDFromCtx retrieves the Clerk user ID string from the Echo context.
func ClerkUserIDFromCtx(c echo.Context) (string, bool) {
	v, ok := c.Get(ContextKeyClerkUserID).(string)
	return v, ok
}

// Auth returns middleware that validates the Clerk JWT and resolves the internal
// tenant/user records. Resolution is read-first: a single read serves the common
// case, and it only falls back to upserts when the user is new or their active
// org changed. This keeps the steady-state request off the write path.
func Auth(q *store.Queries) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()

			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing or invalid token")
			}
			token := strings.TrimPrefix(authHeader, "Bearer ")

			claims, err := clerkjwt.Verify(ctx, &clerkjwt.VerifyParams{
				Token: token,
			})
			if err != nil {
				// Client-side auth failure (expired/malformed/invalid signature).
				// Log at Warn for audit/debugging without leaking the token itself.
				slog.WarnContext(ctx, "jwt verification failed",
					"path", c.Request().URL.Path,
					"error", err,
				)
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
			}

			clerkUserID := claims.Subject
			clerkOrgID := claims.ActiveOrganizationID
			orgSlug := claims.ActiveOrganizationSlug

			// Use org ID as name placeholder if slug is absent; user email/name
			// is not in the JWT and will be enriched via webhooks later.
			tenantName := orgSlug
			if tenantName == "" {
				tenantName = clerkOrgID
			}
			if tenantName == "" {
				tenantName = clerkUserID
			}

			tenantClerkID := clerkOrgID
			if tenantClerkID == "" {
				tenantClerkID = clerkUserID
			}

			tenantID, userID, err := resolveIdentity(ctx, q, clerkUserID, tenantClerkID, tenantName)
			if err != nil {
				slog.ErrorContext(ctx, "failed to resolve identity",
					"clerk_user_id", clerkUserID,
					"clerk_org_id", tenantClerkID,
					"error", err,
				)
				return echo.NewHTTPError(http.StatusInternalServerError, "failed to resolve identity")
			}

			c.Set(ContextKeyTenantID, tenantID)
			c.Set(ContextKeyUserID, userID)
			c.Set(ContextKeyClerkUserID, clerkUserID)
			return next(c)
		}
	}
}

// resolveIdentity maps a Clerk (user, org) pair to the internal tenant/user
// UUIDs. It reads first: if the user already exists and is attached to the
// tenant for this request's active org, the stored IDs are returned without any
// write. Only a missing user or a changed active org falls through to the
// upsert path that provisions the rows.
func resolveIdentity(ctx context.Context, q *store.Queries, clerkUserID, tenantClerkID, tenantName string) (tenantID, userID string, err error) {
	row, err := q.GetUserWithTenantByClerkID(ctx, clerkUserID)
	switch {
	case err == nil && row.ClerkOrgID == tenantClerkID:
		return pgUUIDToString(row.TenantID), pgUUIDToString(row.ID), nil
	case err != nil && !errors.Is(err, pgx.ErrNoRows):
		return "", "", fmt.Errorf("lookup user %s: %w", clerkUserID, err)
	}

	// We reach here in two cases: the user doesn't exist yet (ErrNoRows), or the
	// user exists but their active org changed. userExists distinguishes them —
	// it gates the Clerk profile fetch below so we only pay for it when actually
	// provisioning a new user, not on every org switch.
	userExists := err == nil

	// First request for this user, or the active org changed since we last saw
	// them — provision (or re-point) the tenant and user rows.
	tenant, err := q.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: tenantClerkID,
		Name:       tenantName,
	})
	if err != nil {
		return "", "", fmt.Errorf("upsert tenant %s: %w", tenantClerkID, err)
	}

	// The JWT doesn't carry email/name, so for a brand-new user we enrich from
	// the Clerk Backend API. This runs at most once per user (read-first serves
	// every later request), so it never touches the steady-state hot path. On an
	// org switch the row already exists and UpsertUser's ON CONFLICT preserves
	// its email/name, so we skip the fetch and pass empty values.
	var email, name string
	if !userExists {
		email, name = fetchClerkProfile(ctx, clerkUserID)
	}

	user, err := q.UpsertUser(ctx, &store.UpsertUserParams{
		TenantID:    tenant.ID,
		ClerkUserID: clerkUserID,
		Email:       email,
		Name:        name,
	})
	if err != nil {
		return "", "", fmt.Errorf("upsert user %s: %w", clerkUserID, err)
	}

	return pgUUIDToString(tenant.ID), pgUUIDToString(user.ID), nil
}

// fetchClerkProfile best-effort fetches a user's primary email and display name
// from the Clerk Backend API. It is only called when provisioning a new user, so
// the extra round-trip happens once per user rather than per request. Any
// failure is logged and yields empty strings rather than blocking sign-in — an
// unenriched row is preferable to a failed auth.
func fetchClerkProfile(ctx context.Context, clerkUserID string) (email, name string) {
	u, err := clerkuser.Get(ctx, clerkUserID)
	if err != nil {
		slog.WarnContext(ctx, "failed to fetch clerk user profile; provisioning with empty email/name",
			"clerk_user_id", clerkUserID,
			"error", err,
		)
		return "", ""
	}

	if u.PrimaryEmailAddressID != nil {
		for _, e := range u.EmailAddresses {
			if e != nil && e.ID == *u.PrimaryEmailAddressID {
				email = e.EmailAddress
				break
			}
		}
	}

	var parts []string
	if u.FirstName != nil && *u.FirstName != "" {
		parts = append(parts, *u.FirstName)
	}
	if u.LastName != nil && *u.LastName != "" {
		parts = append(parts, *u.LastName)
	}
	name = strings.Join(parts, " ")

	return email, name
}

func pgUUIDToString(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	b := id.Bytes
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	)
}
