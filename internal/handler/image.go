package handler

import (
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

func (h *ImageHandler) Presign(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	userID, _ := middleware.UserIDFromCtx(c)
	jobID := c.Param("jobId")

	var body struct {
		RoomID        string `json:"room_id"`
		ContentType   string `json:"content_type"`
		ContentLength int64  `json:"content_length"`
	}
	if err := c.Bind(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	result, err := h.svc.Presign(
		c.Request().Context(), tenantID, userID, jobID,
		body.RoomID, body.ContentType, body.ContentLength,
	)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusCreated, result)
}

func (h *ImageHandler) Confirm(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")
	imageID := c.Param("imageId")

	img, err := h.svc.Confirm(c.Request().Context(), tenantID, jobID, imageID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, img)
}

func (h *ImageHandler) List(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")

	images, err := h.svc.List(c.Request().Context(), tenantID, jobID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, images)
}

func (h *ImageHandler) JobReportStatus(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")

	status, err := h.svc.JobReportStatus(c.Request().Context(), tenantID, jobID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, status)
}

func (h *ImageHandler) Delete(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	imageID := c.Param("imageId")

	if err := h.svc.Delete(c.Request().Context(), tenantID, imageID); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *ImageHandler) DiscardPending(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")
	imageID := c.Param("imageId")

	if err := h.svc.DiscardPending(c.Request().Context(), tenantID, jobID, imageID); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}
