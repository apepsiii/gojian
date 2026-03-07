package handler

import (
	"errors"
	"net/http"

	"cbt_apep/internal/exams"
	"cbt_apep/internal/http/response"
	"cbt_apep/internal/validation"

	"github.com/labstack/echo/v4"
)

type ExamsHandler struct { service *exams.Service }

func NewExamsHandler(service *exams.Service) *ExamsHandler { return &ExamsHandler{service: service} }

func (h *ExamsHandler) List(c echo.Context) error {
	items, err := h.service.List(c.Request().Context())
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to fetch exams", nil) }
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

func (h *ExamsHandler) Get(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	item, err := h.service.Get(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, exams.ErrNotFound) { return response.Error(c, http.StatusNotFound, "exam not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch exam", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *ExamsHandler) Create(c echo.Context) error {
	var request exams.CreateExamInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"title": request.Title, "start_at": request.StartAt, "end_at": request.EndAt}); validation.HasErrors(errs) { return response.Error(c, http.StatusBadRequest, "validation error", errs) }
	actorID, requestID := actorContext(c)
	item, err := h.service.Create(c.Request().Context(), actorID, requestID, request)
	if err != nil {
		if errors.Is(err, exams.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to create exam", nil)
	}
	return response.JSON(c, http.StatusCreated, "created", item, nil)
}

func (h *ExamsHandler) Update(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	var request exams.UpdateExamInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"title": request.Title, "start_at": request.StartAt, "end_at": request.EndAt}); validation.HasErrors(errs) { return response.Error(c, http.StatusBadRequest, "validation error", errs) }
	actorID, requestID := actorContext(c)
	item, err := h.service.Update(c.Request().Context(), actorID, requestID, id, request)
	if err != nil {
		if errors.Is(err, exams.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		if errors.Is(err, exams.ErrNotFound) { return response.Error(c, http.StatusNotFound, "exam not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to update exam", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *ExamsHandler) Delete(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	actorID, requestID := actorContext(c)
	if err := h.service.Delete(c.Request().Context(), actorID, requestID, id); err != nil {
		if errors.Is(err, exams.ErrNotFound) { return response.Error(c, http.StatusNotFound, "exam not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to delete exam", nil)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *ExamsHandler) Activate(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	actorID, requestID := actorContext(c)
	item, err := h.service.Activate(c.Request().Context(), actorID, requestID, id)
	if err != nil {
		if errors.Is(err, exams.ErrNotFound) { return response.Error(c, http.StatusNotFound, "exam not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to activate exam", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *ExamsHandler) Deactivate(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	actorID, requestID := actorContext(c)
	item, err := h.service.Deactivate(c.Request().Context(), actorID, requestID, id)
	if err != nil {
		if errors.Is(err, exams.ErrNotFound) { return response.Error(c, http.StatusNotFound, "exam not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to deactivate exam", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *ExamsHandler) RefreshToken(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	actorID, requestID := actorContext(c)
	token, err := h.service.RefreshToken(c.Request().Context(), actorID, requestID, id)
	if err != nil {
		if errors.Is(err, exams.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		if errors.Is(err, exams.ErrNotFound) { return response.Error(c, http.StatusNotFound, "exam not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to refresh exam token", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", token, nil)
}