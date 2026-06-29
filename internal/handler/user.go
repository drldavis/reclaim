package handler

import (
	"net/http"

	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) GetMe(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	userID, _ := middleware.UserIDFromCtx(c)

	me, err := h.svc.GetMe(c.Request().Context(), tenantID, userID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, me)
}

func (h *UserHandler) UpdateMe(c echo.Context) error {
	tenantID, _ := middleware.TenantIDFromCtx(c)
	userID, _ := middleware.UserIDFromCtx(c)
	clerkUserID, _ := middleware.ClerkUserIDFromCtx(c)

	var body struct {
		Name string `json:"name"`
	}
	if err := c.Bind(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if body.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}

	me, err := h.svc.UpdateMe(c.Request().Context(), tenantID, userID, clerkUserID, body.Name)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.JSON(http.StatusOK, me)
}
