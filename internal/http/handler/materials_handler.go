package handler

import (
	"errors"
	"net/http"
	"strconv"

	"cbt_apep/internal/http/response"
	"cbt_apep/internal/materials"
	"cbt_apep/internal/validation"

	"github.com/labstack/echo/v4"
)

type MaterialsHandler struct { service *materials.Service }

func NewMaterialsHandler(service *materials.Service) *MaterialsHandler { return &MaterialsHandler{service: service} }

// StudentList — GET /api/v1/me/materials  (any authenticated user)
// Supports optional ?subject_id= query param for filtering.
func (h *MaterialsHandler) StudentList(c echo.Context) error {
	var subjectID int64
	if raw := c.QueryParam("subject_id"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			return response.Error(c, http.StatusBadRequest, "invalid subject_id", nil)
		}
		subjectID = parsed
	}
	items, err := h.service.ListForStudent(c.Request().Context(), subjectID)
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to fetch materials", nil) }
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

// StudentGet — GET /api/v1/me/materials/:id  (any authenticated user)
func (h *MaterialsHandler) StudentGet(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid material id", nil) }
	item, err := h.service.Get(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, materials.ErrMaterialNotFound) { return response.Error(c, http.StatusNotFound, "material not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch material", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *MaterialsHandler) List(c echo.Context) error {
	items, err := h.service.List(c.Request().Context())
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to fetch materials", nil) }
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

func (h *MaterialsHandler) Get(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid material id", nil) }
	item, err := h.service.Get(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, materials.ErrMaterialNotFound) { return response.Error(c, http.StatusNotFound, "material not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch material", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *MaterialsHandler) Create(c echo.Context) error {
	var request materials.CreateMaterialInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"title": request.Title}); validation.HasErrors(errs) { return response.Error(c, http.StatusBadRequest, "validation error", errs) }
	if request.SubjectID <= 0 { return response.Error(c, http.StatusBadRequest, "validation error", []response.ValidationError{{Field: "subject_id", Message: "subject_id must be greater than zero"}}) }
	actorID, requestID := actorContext(c)
	item, err := h.service.Create(c.Request().Context(), actorID, requestID, request)
	if err != nil {
		if errors.Is(err, materials.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to create material", nil)
	}
	return response.JSON(c, http.StatusCreated, "created", item, nil)
}

func (h *MaterialsHandler) Update(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid material id", nil) }
	var request materials.UpdateMaterialInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"title": request.Title}); validation.HasErrors(errs) { return response.Error(c, http.StatusBadRequest, "validation error", errs) }
	if request.SubjectID <= 0 { return response.Error(c, http.StatusBadRequest, "validation error", []response.ValidationError{{Field: "subject_id", Message: "subject_id must be greater than zero"}}) }
	actorID, requestID := actorContext(c)
	item, err := h.service.Update(c.Request().Context(), actorID, requestID, id, request)
	if err != nil {
		if errors.Is(err, materials.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		if errors.Is(err, materials.ErrMaterialNotFound) { return response.Error(c, http.StatusNotFound, "material not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to update material", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *MaterialsHandler) Delete(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid material id", nil) }
	actorID, requestID := actorContext(c)
	if err := h.service.Delete(c.Request().Context(), actorID, requestID, id); err != nil {
		if errors.Is(err, materials.ErrMaterialNotFound) { return response.Error(c, http.StatusNotFound, "material not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to delete material", nil)
	}
	return c.NoContent(http.StatusNoContent)
}