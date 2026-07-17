package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestMapServiceErrorMapsUnavailableTo503(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jobs/job/images/image/confirm", nil)
	ctx := e.NewContext(req, httptest.NewRecorder())

	httpErr := mapServiceError(ctx, fmt.Errorf("confirmation fenced: %w", service.ErrUnavailable))

	assert.Equal(t, http.StatusServiceUnavailable, httpErr.Code)
}
