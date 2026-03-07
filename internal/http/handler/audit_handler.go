package handler

import (
	"net/http"
	"strconv"

	"cbt_apep/internal/audit"
	"cbt_apep/internal/http/response"

	"github.com/labstack/echo/v4"
)

// AuditHandler handles admin endpoints for reading audit log entries.
type AuditHandler struct {
	service *audit.Service
}

// NewAuditHandler constructs a new AuditHandler.
func NewAuditHandler(service *audit.Service) *AuditHandler {
	return &AuditHandler{service: service}
}

// List handles GET /admin/audit-logs
//
// Optional query parameters:
//   - event_name  – filter by exact event name (e.g. "user.created")
//   - entity_type – filter by entity type (e.g. "user", "exam")
//   - actor_id    – filter by actor user ID (numeric)
//   - limit       – max results per page, default 50, max 200
//   - offset      – pagination offset, default 0
func (h *AuditHandler) List(c echo.Context) error {
	filter := audit.ListFilter{
		EventName:  c.QueryParam("event_name"),
		EntityType: c.QueryParam("entity_type"),
	}

	if raw := c.QueryParam("actor_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return response.Error(c, http.StatusBadRequest, "invalid actor_id: must be a positive integer", nil)
		}
		filter.ActorID = &id
	}

	if raw := c.QueryParam("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return response.Error(c, http.StatusBadRequest, "invalid limit: must be a positive integer", nil)
		}
		filter.Limit = n
	}

	if raw := c.QueryParam("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return response.Error(c, http.StatusBadRequest, "invalid offset: must be a non-negative integer", nil)
		}
		filter.Offset = n
	}

	entries, err := h.service.List(c.Request().Context(), filter)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "failed to fetch audit logs", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", entries, nil)
}
