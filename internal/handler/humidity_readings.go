package handler

import (
	"encoding/json"
	"net/http"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
)

type HumidityReadingsHandler struct {
	svc *service.HumidityReadingsService
}

func NewHumidityReadingsHandler(svc *service.HumidityReadingsService) *HumidityReadingsHandler {
	return &HumidityReadingsHandler{svc: svc}
}

func (h *HumidityReadingsHandler) Get(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")

	log, err := h.svc.Get(c.Request().Context(), jobID, tenantID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, log)
}

func (h *HumidityReadingsHandler) CreateReading(c echo.Context) error {
	params, err := decodeDailyHumidityReadingParams(c)
	if err != nil {
		return err
	}
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")

	entry, serviceErr := h.svc.CreateReading(c.Request().Context(), jobID, tenantID, params)
	if serviceErr != nil {
		return mapServiceError(c, serviceErr)
	}
	return c.JSON(http.StatusCreated, entry)
}

func (h *HumidityReadingsHandler) ReplaceReading(c echo.Context) error {
	params, err := decodeDailyHumidityReadingParams(c)
	if err != nil {
		return err
	}
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")
	readingID := c.Param("readingId")

	entry, serviceErr := h.svc.ReplaceReading(
		c.Request().Context(), jobID, readingID, tenantID, params,
	)
	if serviceErr != nil {
		return mapServiceError(c, serviceErr)
	}
	return c.JSON(http.StatusOK, entry)
}

func (h *HumidityReadingsHandler) DeleteReading(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")
	readingID := c.Param("readingId")

	if err := h.svc.DeleteReading(c.Request().Context(), jobID, readingID, tenantID); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func decodeDailyHumidityReadingParams(c echo.Context) (service.DailyHumidityReadingParams, error) {
	var body struct {
		LoggedDate string          `json:"logged_date"`
		TimeZone   string          `json:"time_zone"`
		Readings   json.RawMessage `json:"readings"`
	}
	if err := decodeStrictJSON(c.Request().Body, &body); err != nil {
		return service.DailyHumidityReadingParams{}, echo.NewHTTPError(
			http.StatusBadRequest, "invalid humidity reading",
		)
	}
	return service.DailyHumidityReadingParams{
		LoggedDate: body.LoggedDate,
		TimeZone:   body.TimeZone,
		Readings:   body.Readings,
	}, nil
}
