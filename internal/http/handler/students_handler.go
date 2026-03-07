package handler

import (
	"errors"
	"net/http"

	"cbt_apep/internal/http/response"
	"cbt_apep/internal/students"
	"cbt_apep/internal/validation"

	"github.com/labstack/echo/v4"
)

type StudentsHandler struct { service *students.Service }

func NewStudentsHandler(service *students.Service) *StudentsHandler { return &StudentsHandler{service: service} }

func (h *StudentsHandler) List(c echo.Context) error {
	items, err := h.service.List(c.Request().Context())
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to fetch students", nil) }
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

func (h *StudentsHandler) Get(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid student id", nil) }
	item, err := h.service.Get(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, students.ErrNotFound) { return response.Error(c, http.StatusNotFound, "student not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch student", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *StudentsHandler) Create(c echo.Context) error {
	var request students.CreateStudentInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"student_number": request.StudentNumber, "full_name": request.FullName, "username": request.Username, "password": request.Password}); validation.HasErrors(errs) {
		return response.Error(c, http.StatusBadRequest, "validation error", errs)
	}
	if request.ClassID <= 0 || request.LevelID <= 0 || request.DepartmentID <= 0 {
		return response.Error(c, http.StatusBadRequest, "validation error", []response.ValidationError{{Field: "class_id", Message: "class_id, level_id, and department_id must be greater than zero"}})
	}
	actorID, requestID := actorContext(c)
	item, err := h.service.Create(c.Request().Context(), actorID, requestID, request)
	if err != nil {
		if errors.Is(err, students.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to create student", nil)
	}
	return response.JSON(c, http.StatusCreated, "created", item, nil)
}

func (h *StudentsHandler) Update(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid student id", nil) }
	var request students.UpdateStudentInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"full_name": request.FullName}); validation.HasErrors(errs) {
		return response.Error(c, http.StatusBadRequest, "validation error", errs)
	}
	if request.ClassID <= 0 || request.LevelID <= 0 || request.DepartmentID <= 0 {
		return response.Error(c, http.StatusBadRequest, "validation error", []response.ValidationError{{Field: "class_id", Message: "class_id, level_id, and department_id must be greater than zero"}})
	}
	actorID, requestID := actorContext(c)
	item, err := h.service.Update(c.Request().Context(), actorID, requestID, id, request)
	if err != nil {
		if errors.Is(err, students.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		if errors.Is(err, students.ErrNotFound) { return response.Error(c, http.StatusNotFound, "student not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to update student", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *StudentsHandler) Delete(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid student id", nil) }
	actorID, requestID := actorContext(c)
	if err := h.service.Delete(c.Request().Context(), actorID, requestID, id); err != nil {
		if errors.Is(err, students.ErrNotFound) { return response.Error(c, http.StatusNotFound, "student not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to delete student", nil)
	}
	return c.NoContent(http.StatusNoContent)
}