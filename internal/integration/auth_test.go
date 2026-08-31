//go:build integration

package integration

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// buildAuthServer builds a minimal Echo server with the real Auth middleware so
// we can exercise rejection paths that testAuthMiddleware bypasses.
func buildAuthServer() *httptest.Server {
	e := echo.New()
	e.HideBanner = true

	api := e.Group("/api/v1")
	api.Use(middleware.Auth(testQueries))
	api.GET("/probe", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"ok": "true"})
	})

	return httptest.NewServer(e)
}

func TestAuthMiddlewareBehavior(t *testing.T) {
	ts := buildAuthServer()
	defer ts.Close()

	probeURL := ts.URL + "/api/v1/probe"

	cases := []struct {
		name       string
		header     string // empty string means no Authorization header
		wantStatus int
	}{
		{"no Authorization header", "", http.StatusUnauthorized},
		{"wrong scheme (Basic)", "Basic dXNlcjpwYXNz", http.StatusUnauthorized},
		{"scheme only, no space or token", "Bearer", http.StatusUnauthorized},
		{"Bearer with empty token", "Bearer ", http.StatusUnauthorized},
		{"Bearer with plaintext non-JWT", "Bearer not-a-jwt-at-all", http.StatusUnauthorized},
		{"Bearer with malformed JWT segments", "Bearer bad.jwt.sig", http.StatusUnauthorized},
		// A plausible JWT forces the middleware to fetch Clerk's JWKS. In this
		// integration environment Clerk is unreachable, so the failure surfaces as
		// 503 Service Unavailable rather than 401. AD-5 deliberately maps JWKS
		// fetch failures to 503 to distinguish auth-service outages from invalid
		// credentials.
		{"Bearer with plausible JWT but unreachable Clerk JWKS", "Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ1c2VyX3Rlc3QiLCJpYXQiOjE2MDAwMDAwMDB9.invalidsignature", http.StatusServiceUnavailable},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, probeURL, nil)
			require.NoError(t, err)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}

			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tc.wantStatus, resp.StatusCode)
		})
	}
}
