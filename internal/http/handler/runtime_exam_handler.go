package handler

import (
	"errors"
	"net/http"

	"cbt_apep/internal/auth"
	"cbt_apep/internal/http/response"
	"cbt_apep/internal/runtimeexam"

	"github.com/labstack/echo/v4"
)

type RuntimeExamHandler struct { service *runtimeexam.Service }

func NewRuntimeExamHandler(service *runtimeexam.Service) *RuntimeExamHandler { return &RuntimeExamHandler{service: service} }

func (h *RuntimeExamHandler) ListActive(c echo.Context) error {
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	items, err := h.service.ListActiveExams(c.Request().Context(), studentID)
	if err != nil {
		if errors.Is(err, runtimeexam.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch active exams", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

func (h *RuntimeExamHandler) Start(c echo.Context) error {
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	examID, err := parseID(c.Param("examId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	actorID, requestID := actorContext(c)
	attempt, err := h.service.StartOrResume(c.Request().Context(), actorID, requestID, studentID, examID)
	if err != nil {
		if errors.Is(err, runtimeexam.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to start exam", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", attempt, nil)
}

func (h *RuntimeExamHandler) ListQuestions(c echo.Context) error {
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	examID, err := parseID(c.Param("examId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	items, err := h.service.ListQuestions(c.Request().Context(), studentID, examID)
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to fetch questions", nil) }
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

func (h *RuntimeExamHandler) GetQuestion(c echo.Context) error {
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	examID, err := parseID(c.Param("examId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	questionID, err := parseID(c.Param("questionId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid question id", nil) }
	item, err := h.service.GetQuestion(c.Request().Context(), studentID, examID, questionID)
	if err != nil {
		if errors.Is(err, runtimeexam.ErrQuestionNotFound) { return response.Error(c, http.StatusNotFound, "question not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch question", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *RuntimeExamHandler) SaveAnswer(c echo.Context) error {
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	examID, err := parseID(c.Param("examId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	questionID, err := parseID(c.Param("questionId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid question id", nil) }
	var request runtimeexam.SaveAnswerInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	actorID, requestID := actorContext(c)
	item, err := h.service.SaveAnswer(c.Request().Context(), actorID, requestID, studentID, examID, questionID, request)
	if err != nil {
		if errors.Is(err, runtimeexam.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		if errors.Is(err, runtimeexam.ErrQuestionNotFound) { return response.Error(c, http.StatusNotFound, "question not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to save answer", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *RuntimeExamHandler) MarkDoubtful(c echo.Context) error {
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	examID, err := parseID(c.Param("examId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	questionID, err := parseID(c.Param("questionId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid question id", nil) }
	actorID, requestID := actorContext(c)
	item, err := h.service.MarkDoubtful(c.Request().Context(), actorID, requestID, studentID, examID, questionID, true)
	if err != nil {
		if errors.Is(err, runtimeexam.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		if errors.Is(err, runtimeexam.ErrQuestionNotFound) { return response.Error(c, http.StatusNotFound, "question not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to update doubtful flag", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *RuntimeExamHandler) Submit(c echo.Context) error {
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	examID, err := parseID(c.Param("examId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	actorID, requestID := actorContext(c)
	attempt, err := h.service.Submit(c.Request().Context(), actorID, requestID, studentID, examID)
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to submit exam", nil) }
	return response.JSON(c, http.StatusOK, "ok", attempt, nil)
}

func (h *RuntimeExamHandler) Recovery(c echo.Context) error {
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	examID, err := parseID(c.Param("examId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	state, err := h.service.RecoveryState(c.Request().Context(), studentID, examID)
	if err != nil {
		if errors.Is(err, runtimeexam.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to recover exam state", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", state, nil)
}

func (h *RuntimeExamHandler) Sync(c echo.Context) error {
	studentID, ok := studentActorID(c)
	if !ok { return response.Error(c, http.StatusUnauthorized, "unauthorized", nil) }
	examID, err := parseID(c.Param("examId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	var request runtimeexam.SyncRequest
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	actorID, requestID := actorContext(c)
	result, err := h.service.Sync(c.Request().Context(), actorID, requestID, studentID, examID, request)
	if err != nil {
		if errors.Is(err, runtimeexam.ErrInvalidInput) || errors.Is(err, runtimeexam.ErrQuestionNotFound) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to sync exam state", nil)
	}
	return response.JSON(c, http.StatusOK, "synced", result, nil)
}

func studentActorID(c echo.Context) (int64, bool) {
	claims, ok := c.Get("auth_claims").(*auth.Claims)
	if !ok || claims == nil { return 0, false }
	if claims.Role != "student" { return 0, false }
	return claims.UserID, true
}

func (h *RuntimeExamHandler) ParticipantStatuses(c echo.Context) error {
	examID, err := parseID(c.Param("examId"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam id", nil) }
	items, err := h.service.GetParticipantStatuses(c.Request().Context(), examID)
	if err != nil {
		if errors.Is(err, runtimeexam.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch participant statuses", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}