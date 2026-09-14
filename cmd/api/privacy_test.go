package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func TestPrivacyPolicyIsPubliclyAvailable(t *testing.T) {
	e := echo.New()
	registerPublicRoutes(e)
	request := httptest.NewRequest(http.MethodGet, "/privacy", nil)
	recorder := httptest.NewRecorder()

	e.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Contains(t, recorder.Header().Get(echo.HeaderContentType), echo.MIMETextHTML)
	require.Contains(t, recorder.Body.String(), "Dallin Davis")
	require.Contains(t, recorder.Body.String(), "Utah, United States")
	require.Contains(t, recorder.Body.String(), "support@reclaim.construction")
}
