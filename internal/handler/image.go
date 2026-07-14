package handler

import (
	"io"
	"net/http"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
)

type ImageHandler struct {
	svc *service.ImageService
}

func NewImageHandler(svc *service.ImageService) *ImageHandler {
	return &ImageHandler{svc: svc}
}

func (h *ImageHandler) Upload(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	userID, _ := middleware.UserIDFromCtx(c)
	jobID := c.Param("id")

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "file is required")
	}
	roomID := c.FormValue("room_id")

	file, err := fileHeader.Open()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "failed to open file")
	}
	defer file.Close() //nolint:errcheck

	data, err := io.ReadAll(file)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "failed to read file")
	}

	contentType := fileHeader.Header.Get("Content-Type")

	img, err := h.svc.Upload(c.Request().Context(), tenantID, userID, jobID, roomID, contentType, data)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusCreated, img)
}

func (h *ImageHandler) List(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("id")

	images, err := h.svc.List(c.Request().Context(), tenantID, jobID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, images)
}

func (h *ImageHandler) Delete(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	imageID := c.Param("id")

	if err := h.svc.Delete(c.Request().Context(), tenantID, imageID); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}
