package handler

import (
	"errors"
	"net/http"

	"cbt_apep/internal/http/response"
	"cbt_apep/internal/results"

	"github.com/labstack/echo/v4"
)

type ResultsHandler struct { service *results.Service }

func NewResultsHandler(service *results.Service) *ResultsHandler { return &ResultsHandler{service: service} }

func (h *ResultsHandler) MyResult(c echo.Context) error {
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	examID, err := parseID(c.Param("examId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	item, err := h.service.GetMyResult(c.Request().Context(), studentID, examID)
	if err != nil {
		if errors.Is(err, results.ErrResultHidden) { return response.Error(c, http.StatusForbidden, "result not published", nil) }
		if errors.Is(err, results.ErrNotFound) { return response.Error(c, http.StatusNotFound, "result not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch result", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *ResultsHandler) ScoreExam(c echo.Context) error {
	studentID, err := parseID(c.Param("studentId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid student id", nil) }
	examID, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	actorID, requestID := actorContext(c)
	item, err := h.service.ScoreAttempt(c.Request().Context(), actorID, requestID, examID, studentID)
	if err != nil {
		if errors.Is(err, results.ErrNotFound) { return response.Error(c, http.StatusNotFound, "attempt not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to score exam", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *ResultsHandler) ListExamResults(c echo.Context) error {
	examID, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	items, err := h.service.ListExamResults(c.Request().Context(), examID)
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to fetch exam results", nil) }
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

type essayGradeRequest struct {
	Score float64 `json:"score"`
}

func (h *ResultsHandler) GradeEssay(c echo.Context) error {
	examID, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	studentID, err := parseID(c.Param("studentId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid student id", nil) }
	var req essayGradeRequest
	if err := c.Bind(&req); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	actorID, requestID := actorContext(c)
	item, err := h.service.GradeEssay(c.Request().Context(), actorID, requestID, examID, studentID, req.Score)
	if err != nil {
		if errors.Is(err, results.ErrNotFound) { return response.Error(c, http.StatusNotFound, "result not found", nil) }
		if errors.Is(err, results.ErrInvalidScore) { return response.Error(c, http.StatusUnprocessableEntity, "essay score must be between 0 and 100", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to grade essay", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}