package handler

import (
	"errors"
	"net/http"
	"strconv"

	"cbt_apep/internal/assignments"
	"cbt_apep/internal/http/response"
	"cbt_apep/internal/validation"

	"github.com/labstack/echo/v4"
)

type AssignmentsHandler struct{ service *assignments.Service }

func NewAssignmentsHandler(service *assignments.Service) *AssignmentsHandler {
	return &AssignmentsHandler{service: service}
}

func (h *AssignmentsHandler) List(c echo.Context) error {
	var subjectID int64
	if raw := c.QueryParam("subject_id"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			return response.Error(c, http.StatusBadRequest, "invalid subject_id", nil)
		}
		subjectID = parsed
	}
	items, err := h.service.List(c.Request().Context(), subjectID)
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to fetch assignments", nil) }
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

func (h *AssignmentsHandler) Get(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid assignment id", nil) }
	item, err := h.service.Get(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, assignments.ErrNotFound) { return response.Error(c, http.StatusNotFound, "assignment not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch assignment", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *AssignmentsHandler) Create(c echo.Context) error {
	var req assignments.CreateAssignmentInput
	if err := c.Bind(&req); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"title": req.Title}); validation.HasErrors(errs) {
		return response.Error(c, http.StatusBadRequest, "validation error", errs)
	}
	if req.SubjectID <= 0 {
		return response.Error(c, http.StatusBadRequest, "validation error", []response.ValidationError{{Field: "subject_id", Message: "subject_id must be greater than zero"}})
	}
	actorID, requestID := actorContext(c)
	item, err := h.service.Create(c.Request().Context(), actorID, requestID, req)
	if err != nil {
		if errors.Is(err, assignments.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to create assignment", nil)
	}
	return response.JSON(c, http.StatusCreated, "created", item, nil)
}

func (h *AssignmentsHandler) Update(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid assignment id", nil) }
	var req assignments.UpdateAssignmentInput
	if err := c.Bind(&req); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"title": req.Title}); validation.HasErrors(errs) {
		return response.Error(c, http.StatusBadRequest, "validation error", errs)
	}
	if req.SubjectID <= 0 {
		return response.Error(c, http.StatusBadRequest, "validation error", []response.ValidationError{{Field: "subject_id", Message: "subject_id must be greater than zero"}})
	}
	actorID, requestID := actorContext(c)
	item, err := h.service.Update(c.Request().Context(), actorID, requestID, id, req)
	if err != nil {
		if errors.Is(err, assignments.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		if errors.Is(err, assignments.ErrNotFound) { return response.Error(c, http.StatusNotFound, "assignment not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to update assignment", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *AssignmentsHandler) Delete(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid assignment id", nil) }
	actorID, requestID := actorContext(c)
	if err := h.service.Delete(c.Request().Context(), actorID, requestID, id); err != nil {
		if errors.Is(err, assignments.ErrNotFound) { return response.Error(c, http.StatusNotFound, "assignment not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to delete assignment", nil)
	}
	return c.NoContent(http.StatusNoContent)
}

// Submit — POST /me/assignments/:id/submissions (student)
func (h *AssignmentsHandler) Submit(c echo.Context) error {
	assignmentID, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid assignment id", nil) }
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	var req assignments.SubmitAssignmentInput
	if err := c.Bind(&req); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	actorID, requestID := actorContext(c)
	sub, err := h.service.Submit(c.Request().Context(), actorID, requestID, assignmentID, studentID, req)
	if err != nil {
		if errors.Is(err, assignments.ErrNotFound) { return response.Error(c, http.StatusNotFound, "assignment not found", nil) }
		if errors.Is(err, assignments.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "invalid input", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to submit assignment", nil)
	}
	return response.JSON(c, http.StatusCreated, "submitted", sub, nil)
}

// ListSubmissions — GET /admin/assignments/:id/submissions
func (h *AssignmentsHandler) ListSubmissions(c echo.Context) error {
	assignmentID, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid assignment id", nil) }
	items, err := h.service.ListSubmissions(c.Request().Context(), assignmentID)
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to fetch submissions", nil) }
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

// GradeSubmission — PUT /admin/submissions/:id/grade
func (h *AssignmentsHandler) GradeSubmission(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid submission id", nil) }
	var req assignments.GradeSubmissionInput
	if err := c.Bind(&req); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	actorID, requestID := actorContext(c)
	sub, err := h.service.GradeSubmission(c.Request().Context(), actorID, requestID, id, req.Score)
	if err != nil {
		if errors.Is(err, assignments.ErrSubmissionNotFound) { return response.Error(c, http.StatusNotFound, "submission not found", nil) }
		if errors.Is(err, assignments.ErrInvalidScore) { return response.Error(c, http.StatusUnprocessableEntity, "score must be between 0 and 100", nil) }
		if errors.Is(err, assignments.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "invalid input", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to grade submission", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", sub, nil)
}
