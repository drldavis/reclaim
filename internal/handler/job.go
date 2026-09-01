package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
)

type JobHandler struct {
	svc *service.JobService
}

func NewJobHandler(svc *service.JobService) *JobHandler {
	return &JobHandler{svc: svc}
}

func (h *JobHandler) List(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	search := c.QueryParam("search")

	limit := int32(20)
	offset := int32(0)
	if v := c.QueryParam("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n > 100 {
				n = 100
			}
			limit = int32(n)
		}
	}
	if v := c.QueryParam("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			offset = int32(n)
		}
	}

	jobs, err := h.svc.ListJobs(c.Request().Context(), tenantID, search, limit, offset)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, jobs)
}

func (h *JobHandler) Create(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	userID, _ := middleware.UserIDFromCtx(c)

	var p service.JobParams
	if err := c.Bind(&p); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	job, err := h.svc.CreateJob(c.Request().Context(), tenantID, userID, p)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusCreated, job)
}

func (h *JobHandler) Get(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("id")

	job, err := h.svc.GetJob(c.Request().Context(), jobID, tenantID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, job)
}

func (h *JobHandler) Update(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("id")

	// Decode raw body to detect operation type
	var body map[string]json.RawMessage
	if err := json.NewDecoder(c.Request().Body).Decode(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid JSON")
	}

	if roomRaw, ok := body["room"]; ok {
		// Append room operation
		var roomReq struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(roomRaw, &roomReq); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid room")
		}
		job, err := h.svc.AppendRoom(c.Request().Context(), jobID, tenantID, service.AppendRoomParams{
			Name: roomReq.Name,
		})
		if err != nil {
			return mapServiceError(c, err)
		}
		return c.JSON(http.StatusOK, job)
	}

	if removeRoomRaw, ok := body["remove_room"]; ok {
		// Remove room operation
		var removeRoomReq struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(removeRoomRaw, &removeRoomReq); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid remove_room")
		}
		job, err := h.svc.RemoveRoom(c.Request().Context(), jobID, tenantID, removeRoomReq.ID)
		if err != nil {
			return mapServiceError(c, err)
		}
		return c.JSON(http.StatusOK, job)
	}

	// Field update operation — re-encode body and bind into JobParams
	rebind, err := json.Marshal(body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid JSON")
	}
	var p service.JobParams
	if err := json.Unmarshal(rebind, &p); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	job, err := h.svc.UpdateJob(c.Request().Context(), jobID, tenantID, p)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, job)
}

func (h *JobHandler) UpdateWaterCategory(c echo.Context) error {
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

func (h *JobHandler) Delete(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	jobID := c.Param("id")

	if err := h.svc.DeleteJob(c.Request().Context(), jobID, tenantID); err != nil {
		return mapServiceError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

// mapServiceError translates a service-layer error into the appropriate HTTP
// response. Expected errors (not found / validation) map to 4xx without logging;
// any unexpected error is logged with request context before returning a bare 500
// so that internal failures are observable but never leaked to the client.
func mapServiceError(c echo.Context, err error) *echo.HTTPError {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound)
	case errors.Is(err, service.ErrValidation):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrConflict):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	default:
		slog.ErrorContext(c.Request().Context(), "unhandled service error",
			"method", c.Request().Method,
			"path", c.Request().URL.Path,
			"error", err,
		)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}
}
