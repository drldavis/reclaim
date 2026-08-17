package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
)

type MoistureLogHandler struct {
	svc *service.MoistureLogService
}

func NewMoistureLogHandler(svc *service.MoistureLogService) *MoistureLogHandler {
	return &MoistureLogHandler{svc: svc}
}

func (h *MoistureLogHandler) Get(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")

	log, err := h.svc.Get(c.Request().Context(), jobID, tenantID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, log)
}

func (h *MoistureLogHandler) UpdateWaterCategory(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")

	var body struct {
		WaterCategory json.RawMessage `json:"water_category"`
	}
	if err := decodeStrictJSON(c.Request().Body, &body); err != nil || len(body.WaterCategory) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "water_category is required")
	}

	var category *string
	if !bytes.Equal(bytes.TrimSpace(body.WaterCategory), []byte("null")) {
		var value string
		if err := json.Unmarshal(body.WaterCategory, &value); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid water_category")
		}
		category = &value
	}

	result, err := h.svc.UpdateWaterCategory(c.Request().Context(), jobID, tenantID, category)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, result)
}

func (h *MoistureLogHandler) CreateEntry(c echo.Context) error {
	params, err := decodeDailyMoistureEntryParams(c)
	if err != nil {
		return err
	}
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")

	entry, serviceErr := h.svc.CreateEntry(c.Request().Context(), jobID, tenantID, params)
	if serviceErr != nil {
		return mapServiceError(c, serviceErr)
	}
	return c.JSON(http.StatusCreated, entry)
}

func (h *MoistureLogHandler) ReplaceEntry(c echo.Context) error {
	params, err := decodeDailyMoistureEntryParams(c)
	if err != nil {
		return err
	}
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")
	entryID := c.Param("entryId")

	entry, serviceErr := h.svc.ReplaceEntry(
		c.Request().Context(), jobID, entryID, tenantID, params,
	)
	if serviceErr != nil {
		return mapServiceError(c, serviceErr)
	}
	return c.JSON(http.StatusOK, entry)
}

func (h *MoistureLogHandler) DeleteEntry(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")
	entryID := c.Param("entryId")

	if err := h.svc.DeleteEntry(c.Request().Context(), jobID, entryID, tenantID); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func decodeDailyMoistureEntryParams(c echo.Context) (service.DailyMoistureEntryParams, error) {
	var body struct {
		LoggedDate string          `json:"logged_date"`
		TimeZone   string          `json:"time_zone"`
		Readings   json.RawMessage `json:"readings"`
	}
	if err := decodeStrictJSON(c.Request().Body, &body); err != nil {
		return service.DailyMoistureEntryParams{}, echo.NewHTTPError(
			http.StatusBadRequest, "invalid moisture entry",
		)
	}
	return service.DailyMoistureEntryParams{
		LoggedDate: body.LoggedDate,
		TimeZone:   body.TimeZone,
		Readings:   body.Readings,
	}, nil
}

func decodeStrictJSON(body io.Reader, target any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON value")
	}
	return nil
}
