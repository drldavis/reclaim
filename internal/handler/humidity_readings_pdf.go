package handler

import (
	"net/http"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
)

type HumidityReadingsPDFHandler struct {
	svc *service.HumidityReadingsPDFService
}

func NewHumidityReadingsPDFHandler(svc *service.HumidityReadingsPDFService) *HumidityReadingsPDFHandler {
	return &HumidityReadingsPDFHandler{svc: svc}
}

func (h *HumidityReadingsPDFHandler) Generate(c echo.Context) error {
	var body struct {
		TimeZone string `json:"time_zone"`
	}
	if err := decodeStrictJSON(c.Request().Body, &body); err != nil || body.TimeZone == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "time_zone is required")
	}

	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")
	result, err := h.svc.Generate(
		c.Request().Context(), jobID, tenantID, body.TimeZone,
	)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, result)
}
