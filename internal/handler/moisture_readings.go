package handler

import (
	"encoding/json"
	"net/http"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
)

type MoistureReadingsHandler struct {
	svc *service.MoistureReadingsService
}

func NewMoistureReadingsHandler(svc *service.MoistureReadingsService) *MoistureReadingsHandler {
	return &MoistureReadingsHandler{svc: svc}
}

func (h *MoistureReadingsHandler) Get(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)

	history, err := h.svc.Get(
		c.Request().Context(),
		c.Param("jobId"),
		c.Param("roomId"),
		tenantID,
	)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, history)
}

func (h *MoistureReadingsHandler) ReplaceDay(c echo.Context) error {
	params, err := decodeMoistureReadingDayParams(c)
	if err != nil {
		return err
	}
	tenantID, _ := middleware.TenantIDFromCtx(c)

	day, serviceErr := h.svc.ReplaceDay(
		c.Request().Context(),
		c.Param("jobId"),
		c.Param("roomId"),
		tenantID,
		c.Param("loggedDate"),
		params,
	)
	if serviceErr != nil {
		return mapServiceError(c, serviceErr)
	}
	return c.JSON(http.StatusOK, day)
}

func (h *MoistureReadingsHandler) DeleteDay(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)

	if err := h.svc.DeleteDay(
		c.Request().Context(),
		c.Param("jobId"),
		c.Param("roomId"),
		tenantID,
		c.Param("loggedDate"),
	); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func decodeMoistureReadingDayParams(c echo.Context) (service.MoistureReadingDayParams, error) {
	var body struct {
		TimeZone string          `json:"time_zone"`
		Readings json.RawMessage `json:"readings"`
	}
	if err := decodeStrictJSON(c.Request().Body, &body); err != nil {
		return service.MoistureReadingDayParams{}, echo.NewHTTPError(
			http.StatusBadRequest,
			"invalid moisture reading day",
		)
	}
	return service.MoistureReadingDayParams{
		TimeZone: body.TimeZone,
		Readings: body.Readings,
	}, nil
}
