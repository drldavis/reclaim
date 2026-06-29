package middleware

import (
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	clerkjwt "github.com/clerk/clerk-sdk-go/v2/jwt"
	"github.com/drldavis/reclaim/internal/store"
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

// Auth returns middleware that validates the Clerk JWT and upserts tenant/user records.
func Auth(q *store.Queries) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing or invalid token")
			}
			token := strings.TrimPrefix(authHeader, "Bearer ")

			claims, err := clerkjwt.Verify(c.Request().Context(), &clerkjwt.VerifyParams{
				Token: token,
			})
			if err != nil {
				// Client-side auth failure (expired/malformed/invalid signature).
				// Log at Warn for audit/debugging without leaking the token itself.
				slog.WarnContext(c.Request().Context(), "jwt verification failed",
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

			tenant, err := q.UpsertTenant(c.Request().Context(), &store.UpsertTenantParams{
				ClerkOrgID: tenantClerkID,
				Name:       tenantName,
			})
			if err != nil {
				slog.ErrorContext(c.Request().Context(), "failed to upsert tenant",
					"clerk_org_id", tenantClerkID,
					"error", err,
				)
				return echo.NewHTTPError(http.StatusInternalServerError, "failed to resolve tenant")
			}

			user, err := q.UpsertUser(c.Request().Context(), &store.UpsertUserParams{
				TenantID:    tenant.ID,
				ClerkUserID: clerkUserID,
				Email:       "",
				Name:        "",
			})
			if err != nil {
				slog.ErrorContext(c.Request().Context(), "failed to upsert user",
					"clerk_user_id", clerkUserID,
					"error", err,
				)
				return echo.NewHTTPError(http.StatusInternalServerError, "failed to resolve user")
			}

			c.Set(ContextKeyTenantID, pgUUIDToString(tenant.ID))
			c.Set(ContextKeyUserID, pgUUIDToString(user.ID))
			c.Set(ContextKeyClerkUserID, clerkUserID)
			return next(c)
		}
	}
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
