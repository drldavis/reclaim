//go:build integration

package integration

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	clerk "github.com/clerk/clerk-sdk-go/v2"
	"github.com/drldavis/reclaim/internal/handler"
	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/go-jose/go-jose/v3"
	"github.com/go-jose/go-jose/v3/jwt"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// validIssuer satisfies the Clerk SDK's issuer check (prefix "https://clerk.").
const validIssuer = "https://clerk.example.com"

var authSubCounter int64

// uniqueSub returns a Clerk user ID unused by other tests. With no org claim in
// the token, this doubles as the tenant's clerk_org_id (personal-account path).
func uniqueSub() string {
	return fmt.Sprintf("user_authflow_%d", atomic.AddInt64(&authSubCounter, 1))
}

// fakeClerk stands in for Clerk's HTTP API: it serves a JWKS built from a key we
// control and canned /users responses, and counts hits so tests can assert on
// caching and read-first behavior. It signs the JWTs the tests present, so the
// real verification path (signature, expiry, issuer) runs unmodified.
type fakeClerk struct {
	server   *httptest.Server
	priv     *rsa.PrivateKey
	kid      string
	jwksJSON []byte

	jwksHits  int32
	usersHits int32
	// userResp returns the (status, body) the fake serves for a given user ID.
	userResp func(id string) (int, string)
}

func newFakeClerk(t *testing.T) *fakeClerk {
	t.Helper()

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	fc := &fakeClerk{priv: priv, kid: "test-key-1"}

	jwks := jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{
		Key:       &priv.PublicKey,
		KeyID:     fc.kid,
		Algorithm: "RS256",
		Use:       "sig",
	}}}
	fc.jwksJSON, err = json.Marshal(jwks)
	require.NoError(t, err)

	mux := http.NewServeMux()
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&fc.jwksHits, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fc.jwksJSON)
	})
	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&fc.usersHits, 1)
		id := strings.TrimPrefix(r.URL.Path, "/users/")
		status, body := http.StatusOK, "{}"
		if fc.userResp != nil {
			status, body = fc.userResp(id)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
	fc.server = httptest.NewServer(mux)
	t.Cleanup(fc.server.Close)

	// Point the Clerk SDK's global backend at the fake for the duration of the
	// test, then restore it so we don't leak into other integration tests.
	orig := clerk.GetBackend()
	clerk.SetKey("sk_test_fake")
	url := fc.server.URL
	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{URL: &url}))
	t.Cleanup(func() { clerk.SetBackend(orig) })

	return fc
}

func (fc *fakeClerk) reset() {
	atomic.StoreInt32(&fc.jwksHits, 0)
	atomic.StoreInt32(&fc.usersHits, 0)
	fc.userResp = nil
}

// sign serializes claims into a signed JWT carrying the fake's key ID.
func (fc *fakeClerk) sign(t *testing.T, claims jwt.Claims) string {
	t.Helper()
	signer, err := jose.NewSigner(
		jose.SigningKey{
			Algorithm: jose.RS256,
			Key:       jose.JSONWebKey{Key: fc.priv, KeyID: fc.kid, Algorithm: string(jose.RS256)},
		},
		(&jose.SignerOptions{}).WithType("JWT"),
	)
	require.NoError(t, err)
	raw, err := jwt.Signed(signer).Claims(claims).CompactSerialize()
	require.NoError(t, err)
	return raw
}

// mintToken produces a valid, unexpired token for sub.
func (fc *fakeClerk) mintToken(t *testing.T, sub string) string {
	now := time.Now()
	return fc.sign(t, jwt.Claims{
		Issuer:    validIssuer,
		Subject:   sub,
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now.Add(-time.Minute)),
		Expiry:    jwt.NewNumericDate(now.Add(time.Hour)),
	})
}

// validUserJSON is a Clerk user payload with a resolvable primary email.
func validUserJSON(id string) string {
	return fmt.Sprintf(
		`{"id":%q,"first_name":"Ada","last_name":"Lovelace",`+
			`"primary_email_address_id":"eaid-1",`+
			`"email_addresses":[{"id":"eaid-1","email_address":"ada@example.com"}]}`,
		id,
	)
}

// buildAuthApp builds an Echo app wired with the REAL auth middleware (unlike the
// main suite, which bypasses it) plus a probe that echoes the resolved identity.
func buildAuthApp() *echo.Echo {
	e := echo.New()
	e.HideBanner = true

	api := e.Group("/api/v1")
	api.Use(middleware.Auth(testQueries))
	api.GET("/probe", func(c echo.Context) error {
		tid, _ := middleware.TenantIDFromCtx(c)
		uid, _ := middleware.UserIDFromCtx(c)
		cuid, _ := middleware.ClerkUserIDFromCtx(c)
		return c.JSON(http.StatusOK, map[string]string{
			"tenant_id":     tid,
			"user_id":       uid,
			"clerk_user_id": cuid,
		})
	})

	userH := handler.NewUserHandler(service.NewUserService(testQueries))
	api.GET("/me", userH.GetMe)

	return e
}

func newAuthServer(t *testing.T) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(buildAuthApp())
	t.Cleanup(ts.Close)
	return ts
}

func doAuth(t *testing.T, server *httptest.Server, method, path, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, server.URL+path, nil)
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func TestAuthFlow(t *testing.T) {
	fc := newFakeClerk(t)

	// A brand-new user (no DB row) with a working Clerk profile endpoint: the
	// middleware provisions the tenant/user AND fills email/name from Clerk. The
	// profile is fetched exactly once, at creation.
	t.Run("provisions a new user and enriches email/name from Clerk", func(t *testing.T) {
		fc.reset()
		sub := uniqueSub()
		fc.userResp = func(id string) (int, string) { return http.StatusOK, validUserJSON(id) }
		server := newAuthServer(t)

		resp := doAuth(t, server, http.MethodGet, "/api/v1/me", fc.mintToken(t, sub))
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)

		var me map[string]interface{}
		readJSON(t, resp, &me)
		assert.Equal(t, "ada@example.com", me["email"])
		assert.Equal(t, "Ada Lovelace", me["name"])
		assert.NotEmpty(t, me["id"])

		// The profile is fetched exactly once, at creation.
		assert.Equal(t, int32(1), atomic.LoadInt32(&fc.usersHits))
	})

	// The read-first optimization: the first request provisions and fetches the
	// profile; the second finds the existing row and returns immediately. Same
	// user resolved both times, and the profile endpoint is hit only once total —
	// proof the steady-state request skips the upsert/enrich path.
	t.Run("read-first: a second request neither re-provisions nor re-fetches the profile", func(t *testing.T) {
		fc.reset()
		sub := uniqueSub()
		fc.userResp = func(id string) (int, string) { return http.StatusOK, validUserJSON(id) }
		server := newAuthServer(t)

		first := doAuth(t, server, http.MethodGet, "/api/v1/probe", fc.mintToken(t, sub))
		defer first.Body.Close()
		require.Equal(t, http.StatusOK, first.StatusCode)
		var p1 map[string]string
		readJSON(t, first, &p1)

		second := doAuth(t, server, http.MethodGet, "/api/v1/probe", fc.mintToken(t, sub))
		defer second.Body.Close()
		require.Equal(t, http.StatusOK, second.StatusCode)
		var p2 map[string]string
		readJSON(t, second, &p2)

		assert.NotEmpty(t, p1["user_id"])
		assert.Equal(t, p1["user_id"], p2["user_id"], "same user resolved on both requests")
		assert.Equal(t, p1["tenant_id"], p2["tenant_id"])

		// Only the first (creating) request fetched the profile; the read-first
		// second request skipped the upsert path entirely.
		assert.Equal(t, int32(1), atomic.LoadInt32(&fc.usersHits))
	})

	// Clerk's profile endpoint is down (500). The token was already verified, so
	// the request must still succeed and provision the user — enrichment just
	// falls back to empty email/name. Encodes "a failed profile fetch must never
	// lock out an already-authenticated user"; flipping this to a hard failure
	// turns the test red.
	t.Run("best-effort: a profile-fetch failure still provisions and authenticates", func(t *testing.T) {
		fc.reset()
		sub := uniqueSub()
		fc.userResp = func(string) (int, string) { return http.StatusInternalServerError, `{"errors":[]}` }
		server := newAuthServer(t)

		resp := doAuth(t, server, http.MethodGet, "/api/v1/me", fc.mintToken(t, sub))
		defer resp.Body.Close()

		// The request succeeds despite the Clerk failure — the token was already
		// verified, so a missing profile must not lock the user out.
		require.Equal(t, http.StatusOK, resp.StatusCode)

		var me map[string]interface{}
		readJSON(t, resp, &me)
		assert.NotEmpty(t, me["id"])
		assert.Equal(t, "", me["email"], "email falls back to empty on fetch failure")
		assert.Equal(t, "", me["name"], "name falls back to empty on fetch failure")
		assert.GreaterOrEqual(t, atomic.LoadInt32(&fc.usersHits), int32(1), "the fetch was attempted")
	})

	// A fresh app (cold key cache) serving three requests should fetch Clerk's
	// signing key set exactly once — the guardrail on the JWKS-caching fix.
	// Before that fix this count would be 3 (one fetch per request).
	t.Run("JWKS is fetched once and then served from cache", func(t *testing.T) {
		fc.reset()
		fc.userResp = func(id string) (int, string) { return http.StatusOK, validUserJSON(id) }
		server := newAuthServer(t) // fresh app => cold JWK cache

		for i := 0; i < 3; i++ {
			resp := doAuth(t, server, http.MethodGet, "/api/v1/probe", fc.mintToken(t, uniqueSub()))
			require.Equal(t, http.StatusOK, resp.StatusCode)
			resp.Body.Close()
		}

		assert.Equal(t, int32(1), atomic.LoadInt32(&fc.jwksHits),
			"the signing key set should be fetched once and cached for later requests")
	})

	// A validly-signed but expired token: passing the cached key into Verify must
	// still run full claim validation, so an expired token is rejected.
	t.Run("rejects an expired token", func(t *testing.T) {
		fc.reset()
		fc.userResp = func(id string) (int, string) { return http.StatusOK, validUserJSON(id) }
		server := newAuthServer(t)

		now := time.Now()
		expired := fc.sign(t, jwt.Claims{
			Issuer:   validIssuer,
			Subject:  uniqueSub(),
			IssuedAt: jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			Expiry:   jwt.NewNumericDate(now.Add(-time.Hour)),
		})

		resp := doAuth(t, server, http.MethodGet, "/api/v1/probe", expired)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	// A properly-signed, unexpired token from a non-Clerk issuer must still be
	// rejected — confirms issuer validation wasn't weakened by our changes.
	t.Run("rejects a token from an untrusted issuer", func(t *testing.T) {
		fc.reset()
		fc.userResp = func(id string) (int, string) { return http.StatusOK, validUserJSON(id) }
		server := newAuthServer(t)

		now := time.Now()
		badIssuer := fc.sign(t, jwt.Claims{
			Issuer:   "https://evil.example.com",
			Subject:  uniqueSub(),
			IssuedAt: jwt.NewNumericDate(now),
			Expiry:   jwt.NewNumericDate(now.Add(time.Hour)),
		})

		resp := doAuth(t, server, http.MethodGet, "/api/v1/probe", badIssuer)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}
