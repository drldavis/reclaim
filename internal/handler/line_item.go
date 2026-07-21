package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
)

type LineItemHandler struct {
	svc *service.LineItemService
}

func NewLineItemHandler(svc *service.LineItemService) *LineItemHandler {
	return &LineItemHandler{svc: svc}
}

func (h *LineItemHandler) List(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("id")

	items, err := h.svc.ListLineItems(c.Request().Context(), jobID, tenantID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, items)
}

func (h *LineItemHandler) Create(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("id")

	var body struct {
		ItemName string          `json:"item_name"`
		ItemData json.RawMessage `json:"item_data"`
	}
	if err := c.Bind(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	item, err := h.svc.CreateLineItem(c.Request().Context(), jobID, tenantID, body.ItemName, body.ItemData)
	if err != nil {
		// Name the offending item: the client posts several items in parallel,
		// so "one of them already exists" is not actionable on its own.
		if errors.Is(err, service.ErrConflict) {
			return echo.NewHTTPError(http.StatusConflict,
				fmt.Sprintf("%q is already on this job", body.ItemName))
		}
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusCreated, item)
}

func (h *LineItemHandler) UpdateValues(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	lineItemID := c.Param("id")

	raw, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "failed to read body")
	}
	if !json.Valid(raw) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid JSON")
	}

	item, err := h.svc.UpdateLineItemValues(c.Request().Context(), lineItemID, tenantID, json.RawMessage(raw))
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, item)
}

func (h *LineItemHandler) Delete(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	lineItemID := c.Param("id")

	if err := h.svc.DeleteLineItem(c.Request().Context(), lineItemID, tenantID); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}
