package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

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

func (h *ImageHandler) ExportStatus(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")

	status, err := h.svc.ExportStatus(c.Request().Context(), tenantID, jobID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, status)
}

func (h *ImageHandler) ExportZip(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("jobId")
	acknowledge := c.QueryParam("acknowledge_pending") == "true"

	plan, err := h.svc.PrepareExport(
		c.Request().Context(), tenantID, jobID, acknowledge,
	)
	if err != nil {
		var pending *service.PendingUploadsError
		if errors.As(err, &pending) {
			return c.JSON(http.StatusConflict, map[string]any{
				"error":         "pending_uploads",
				"pending_count": pending.Count,
			})
		}
		return mapServiceError(c, err)
	}

	c.Response().Header().Set(echo.HeaderContentType, "application/zip")
	c.Response().Header().Set(
		echo.HeaderContentDisposition,
		fmt.Sprintf(
			"attachment; filename=%q; filename*=UTF-8''%s",
			plan.Filename,
			url.PathEscape(plan.Filename),
		),
	)
	c.Response().WriteHeader(http.StatusOK)
	if err := h.svc.WriteExportZip(c.Request().Context(), plan, c.Response()); err != nil {
		logArgs := []any{"job_id", jobID, "tenant_id", tenantID, "error", err}
		var objectErr *service.ExportObjectError
		if errors.As(err, &objectErr) {
			logArgs = append(logArgs, "key", objectErr.ObjectKey)
		}
		slog.ErrorContext(
			c.Request().Context(), "failed to stream image export", logArgs...,
		)
		panic(http.ErrAbortHandler)
	}
	return nil
}

func (h *ImageHandler) Delete(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	imageID := c.Param("imageId")

	if err := h.svc.Delete(c.Request().Context(), tenantID, imageID); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}
