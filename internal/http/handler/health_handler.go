package handler

import (
	"net/http"
	"time"

	"cbt_apep/internal/config"
	"cbt_apep/internal/db"
	"cbt_apep/internal/http/response"

	"github.com/labstack/echo/v4"
)

type HealthHandler struct {
	config *config.Config
	db     *db.Client
}

func NewHealthHandler(cfg *config.Config, database *db.Client) *HealthHandler {
	return &HealthHandler{config: cfg, db: database}
}

func (h *HealthHandler) GetHealth(c echo.Context) error {
	databaseStatus := "disabled"
	if h.db != nil && h.db.Enabled() {
		databaseStatus = "configured"
	}

	return response.JSON(c, http.StatusOK, "ok", map[string]interface{}{
		"service":    h.config.App.Name,
		"environment": h.config.App.Env,
		"timestamp":  time.Now().UTC(),
		"status":     "up",
		"database":   databaseStatus,
	}, nil)
}
