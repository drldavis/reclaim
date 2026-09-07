package handler

import (
	"net/http"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
)

type JobReportHandler struct {
	svc *service.JobReportPublicationService
}

func NewJobReportHandler(svc *service.JobReportPublicationService) *JobReportHandler {
	return &JobReportHandler{svc: svc}
}

// Generate renders and publishes a fresh Job Report. The request must carry
// the device's resolved IANA time zone.
func (h *JobReportHandler) Generate(c echo.Context) error {
	var body struct {
		TimeZone string `json:"time_zone"`
	}
	if err := c.Bind(&body); err != nil || body.TimeZone == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "time_zone is required")
	}

	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")

	result, err := h.svc.Generate(c.Request().Context(), jobID, tenantID, body.TimeZone)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, result)
}

// GetCurrent returns the current published report's signed URL, filename, and
// generation timestamp.
func (h *JobReportHandler) GetCurrent(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")

	result, err := h.svc.GetCurrent(c.Request().Context(), jobID, tenantID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, result)
}
