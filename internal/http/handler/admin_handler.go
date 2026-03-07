package handler

import (
	"net/http"

	"cbt_apep/internal/http/response"

	"github.com/labstack/echo/v4"
)

type AdminHandler struct{}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{}
}

func (h *AdminHandler) GetDashboard(c echo.Context) error {
	return response.JSON(c, http.StatusOK, "ok", map[string]interface{}{
		"scope": "admin",
		"status": "authorized",
	}, nil)
}