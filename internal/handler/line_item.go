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

func (h *LineItemHandler) UpdateValue(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	lineItemID := c.Param("id")
	roomID := c.Param("roomId")

	var body struct {
		Count      *string           `json:"count"`
		Booleans   map[string]bool   `json:"booleans"`
		Selections map[string]string `json:"selections"`
	}
	decoder := json.NewDecoder(c.Request().Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid line item value")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid line item value")
	}
	if body.Count == nil || body.Booleans == nil || body.Selections == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "count, booleans, and selections are required")
	}

	item, err := h.svc.UpdateLineItemValue(c.Request().Context(), lineItemID, tenantID, roomID, service.LineItemValue{
		Count:      *body.Count,
		Booleans:   body.Booleans,
		Selections: body.Selections,
	})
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
