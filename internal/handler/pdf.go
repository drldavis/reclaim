package handler

import (
	"net/http"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
)

type PDFHandler struct {
	svc *service.PDFService
}

func NewPDFHandler(svc *service.PDFService) *PDFHandler {
	return &PDFHandler{svc: svc}
}

func (h *PDFHandler) Generate(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("id")

	result, err := h.svc.Generate(c.Request().Context(), jobID, tenantID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, result)
}

func (h *PDFHandler) GetURL(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("id")

	result, err := h.svc.GetURL(c.Request().Context(), jobID, tenantID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, result)
}
