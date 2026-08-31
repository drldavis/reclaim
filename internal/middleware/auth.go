package middleware

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	clerk "github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/jwks"
	clerkjwt "github.com/clerk/clerk-sdk-go/v2/jwt"
	clerkorg "github.com/clerk/clerk-sdk-go/v2/organization"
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

// jwkCacheTTL bounds how long a fetched signing key is trusted before we
// re-fetch it. Clerk rotates signing keys rarely, and a rotation changes the
// token's key ID (which misses the cache and triggers a fresh fetch on its own),
// so this is just a safety net to bound staleness and memory.
const jwkCacheTTL = time.Hour

// errUnknownKeyID means Clerk returned a usable key set but it contains no key
// with the ID the token names — a forged, stale, rotated-out, or
// foreign-instance token. The client's fault.
var errUnknownKeyID = errors.New("unknown jwt key id")

// errEmptyKeySet means Clerk answered without usable keys. Never the client's
// fault, so it must not produce a 401.
var errEmptyKeySet = errors.New("empty jwt key set")

// jwkFetcher fetches the signing key for a given key ID. It's a seam: production
// wires it to Clerk (fetchJSONWebKey), and tests substitute a fake so the cache's
// hit/miss/expiry/prune behavior can be exercised without any network.
type jwkFetcher func(ctx context.Context, kid string) (*clerk.JSONWebKey, error)

// jwkCache memoizes Clerk's JSON Web Keys by key ID. Without it, verifying a
// token fetches Clerk's whole key set over the network on every request (the SDK
// does no caching of its own), putting a synchronous call to Clerk on the hot
// path of every authenticated request. Keying by the token's key ID means a key
// rotation — which mints a new key ID — misses the cache and re-fetches
// automatically, so no explicit invalidation is needed.

// findKeyByID returns the key matching kid from set, or an error describing why
// it cannot be found.
func findKeyByID(set *clerk.JSONWebKeySet, kid string) (*clerk.JSONWebKey, error) {
	if set == nil || len(set.Keys) == 0 {
		return nil, errEmptyKeySet
	}
	for _, k := range set.Keys {
		if k.KeyID == kid {
			return k, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", errUnknownKeyID, kid)
}

// fetchJSONWebKey is the production jwkFetcher — it asks Clerk for the key set.
func fetchJSONWebKey(ctx context.Context, kid string) (*clerk.JSONWebKey, error) {
	// We call the JWKS endpoint directly rather than using clerkjwt.GetJSONWebKey
	// because the latter collapses transport failures and "key not in set" into
	// indistinguishable plain errors. We need to separate them to return 503 for
	// Clerk being unreachable and 401 for an unknown key ID.
	set, err := (&jwks.Client{Backend: clerk.GetBackend()}).Get(ctx, &jwks.GetParams{})
	if err != nil {
		return nil, fmt.Errorf("fetch jwks: %w", err)
	}
	return findKeyByID(set, kid)
}

// jwkFetchErrorStatus maps a JWKS fetch/lookup error to the correct HTTP status.
// Only errUnknownKeyID yields 401; everything else (transport failure, empty set,
// API error) yields 503 because it's not the client's fault.
func jwkFetchErrorStatus(err error) int {
	if errors.Is(err, errUnknownKeyID) {
		return http.StatusUnauthorized
	}
	return http.StatusServiceUnavailable
}

type jwkCache struct {
	mu      sync.RWMutex
	ttl     time.Duration
	fetch   jwkFetcher
	entries map[string]jwkCacheEntry
}

type jwkCacheEntry struct {
	key       *clerk.JSONWebKey
	expiresAt time.Time
}

func newJWKCache(ttl time.Duration, fetch jwkFetcher) *jwkCache {
	return &jwkCache{ttl: ttl, fetch: fetch, entries: make(map[string]jwkCacheEntry)}
}

// get returns the signing key for kid, fetching it and caching it on a miss (or
// once the cached copy has expired).
func (c *jwkCache) get(ctx context.Context, kid string) (*clerk.JSONWebKey, error) {
	c.mu.RLock()
	e, ok := c.entries[kid]
	c.mu.RUnlock()
	if ok && time.Now().Before(e.expiresAt) {
		return e.key, nil
	}

	key, err := c.fetch(ctx, kid)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	// Drop expired entries before inserting so key IDs that rotate out of use
	// (a rotation mints a new key ID, so the old one is never refreshed) don't
	// linger forever. Writes only happen on a miss/expiry, so this is cheap.
	now := time.Now()
	for k, e := range c.entries {
		if now.After(e.expiresAt) {
			delete(c.entries, k)
		}
	}
	c.entries[kid] = jwkCacheEntry{key: key, expiresAt: now.Add(c.ttl)}
	c.mu.Unlock()
	return key, nil
}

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
	// Auth is the middleware constructor: Echo evaluates it once at startup
	// (api.Use in main.go), so this cache is created a single time and shared by
	// every request the returned handler serves — not created per request.
	keys := newJWKCache(jwkCacheTTL, fetchJSONWebKey)
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()

			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing or invalid token")
			}
			token := strings.TrimPrefix(authHeader, "Bearer ")

			// Decode (without verifying) to read the token's key ID, then verify
			// against a cached signing key. Passing the key to Verify skips the
			// SDK's built-in per-request fetch of Clerk's key set. Decode does not
			// trust the token — Verify below still checks the signature.
			unverified, err := clerkjwt.Decode(ctx, &clerkjwt.DecodeParams{Token: token})
			if err != nil {
				slog.WarnContext(ctx, "jwt decode failed",
					"path", c.Request().URL.Path,
					"error", err,
				)
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
			}

			jwk, err := keys.get(ctx, unverified.KeyID)
			if err != nil {
				status := jwkFetchErrorStatus(err)
				if status == http.StatusUnauthorized {
					slog.WarnContext(ctx, "jwt key id not found in clerk key set",
						"path", c.Request().URL.Path,
						"error", err,
					)
					return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
				}
				slog.ErrorContext(ctx, "could not fetch clerk jwks",
					"path", c.Request().URL.Path,
					"error", err,
				)
				return echo.NewHTTPError(http.StatusServiceUnavailable, "authentication service unavailable")
			}

			claims, err := clerkjwt.Verify(ctx, &clerkjwt.VerifyParams{
				Token: token,
				JWK:   jwk,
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

			tenantID, userID, err := resolveIdentity(ctx, q, clerkUserID, clerkOrgID)
			if err != nil {
				slog.ErrorContext(ctx, "failed to resolve identity",
					"clerk_user_id", clerkUserID,
					"clerk_org_id", clerkOrgID,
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
func resolveIdentity(ctx context.Context, q *store.Queries, clerkUserID, clerkOrgID string) (tenantID, userID string, err error) {
	// A tenant's stable Clerk identity is its org ID when the user has an active
	// organization, and the user's own ID for a personal (org-less) account.
	tenantClerkID := clerkOrgID
	if tenantClerkID == "" {
		tenantClerkID = clerkUserID
	}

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

	// The JWT carries the org's ID but not its display name, so fetch the real
	// company name from the Clerk Backend API when provisioning. A personal
	// account has no organization and no company name, so it's left blank. Like
	// the profile fetch below, this only runs on the provisioning/org-switch
	// path — never on the steady-state hot path served by the read above.
	var tenantName string
	if clerkOrgID != "" {
		tenantName = fetchClerkOrgName(ctx, clerkOrgID)
	}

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
	return extractClerkProfile(u)
}

// fetchClerkOrgName best-effort fetches an organization's display name from the
// Clerk Backend API. Like fetchClerkProfile, it only runs when provisioning a
// tenant, so the round-trip happens once per tenant (or org switch) rather than
// per request. Any failure is logged and yields an empty name rather than
// blocking sign-in — an unnamed tenant is preferable to a failed auth.
func fetchClerkOrgName(ctx context.Context, clerkOrgID string) string {
	org, err := clerkorg.Get(ctx, clerkOrgID)
	if err != nil {
		slog.WarnContext(ctx, "failed to fetch clerk organization; provisioning with empty company name",
			"clerk_org_id", clerkOrgID,
			"error", err,
		)
		return ""
	}
	return org.Name
}

// extractClerkProfile pulls the primary email and display name out of a Clerk
// user. Split from the fetch above so its selection logic — picking the primary
// address out of the list, joining the name parts — can be unit-tested directly.
func extractClerkProfile(u *clerk.User) (email, name string) {
	if u == nil {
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
