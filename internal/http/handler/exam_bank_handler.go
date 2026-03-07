package handler

import (
	"errors"
	"net/http"

	"cbt_apep/internal/exambanks"
	"cbt_apep/internal/http/response"
	"cbt_apep/internal/validation"

	"github.com/labstack/echo/v4"
)

type ExamBankHandler struct { service *exambanks.Service }

func NewExamBankHandler(service *exambanks.Service) *ExamBankHandler { return &ExamBankHandler{service: service} }

func (h *ExamBankHandler) ListExamBanks(c echo.Context) error {
	items, err := h.service.ListExamBanks(c.Request().Context())
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to fetch exam banks", nil) }
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

func (h *ExamBankHandler) GetExamBank(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam bank id", nil) }
	item, err := h.service.GetExamBank(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, exambanks.ErrExamBankNotFound) { return response.Error(c, http.StatusNotFound, "exam bank not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch exam bank", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *ExamBankHandler) CreateExamBank(c echo.Context) error {
	var request exambanks.CreateExamBankInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"title": request.Title}); validation.HasErrors(errs) { return response.Error(c, http.StatusBadRequest, "validation error", errs) }
	if request.SubjectID <= 0 { return response.Error(c, http.StatusBadRequest, "validation error", []response.ValidationError{{Field: "subject_id", Message: "subject_id must be greater than zero"}}) }
	actorID, requestID := actorContext(c)
	item, err := h.service.CreateExamBank(c.Request().Context(), actorID, requestID, request)
	if err != nil {
		if errors.Is(err, exambanks.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to create exam bank", nil)
	}
	return response.JSON(c, http.StatusCreated, "created", item, nil)
}

func (h *ExamBankHandler) UpdateExamBank(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam bank id", nil) }
	var request exambanks.UpdateExamBankInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"title": request.Title}); validation.HasErrors(errs) { return response.Error(c, http.StatusBadRequest, "validation error", errs) }
	if request.SubjectID <= 0 { return response.Error(c, http.StatusBadRequest, "validation error", []response.ValidationError{{Field: "subject_id", Message: "subject_id must be greater than zero"}}) }
	actorID, requestID := actorContext(c)
	item, err := h.service.UpdateExamBank(c.Request().Context(), actorID, requestID, id, request)
	if err != nil {
		if errors.Is(err, exambanks.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		if errors.Is(err, exambanks.ErrExamBankNotFound) { return response.Error(c, http.StatusNotFound, "exam bank not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to update exam bank", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *ExamBankHandler) DeleteExamBank(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam bank id", nil) }
	actorID, requestID := actorContext(c)
	if err := h.service.DeleteExamBank(c.Request().Context(), actorID, requestID, id); err != nil {
		if errors.Is(err, exambanks.ErrExamBankNotFound) { return response.Error(c, http.StatusNotFound, "exam bank not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to delete exam bank", nil)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *ExamBankHandler) ListQuestions(c echo.Context) error {
	examBankID, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam bank id", nil) }
	items, err := h.service.ListQuestions(c.Request().Context(), examBankID)
	if err != nil { return response.Error(c, http.StatusInternalServerError, "failed to fetch questions", nil) }
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

func (h *ExamBankHandler) GetQuestion(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid question id", nil) }
	item, err := h.service.GetQuestion(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, exambanks.ErrQuestionNotFound) { return response.Error(c, http.StatusNotFound, "question not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to fetch question", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *ExamBankHandler) CreateQuestion(c echo.Context) error {
	examBankID, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid exam bank id", nil) }
	var request exambanks.CreateQuestionInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"question_type": request.QuestionType, "prompt": request.Prompt}); validation.HasErrors(errs) { return response.Error(c, http.StatusBadRequest, "validation error", errs) }
	actorID, requestID := actorContext(c)
	item, err := h.service.CreateQuestion(c.Request().Context(), actorID, requestID, examBankID, request)
	if err != nil {
		if errors.Is(err, exambanks.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to create question", nil)
	}
	return response.JSON(c, http.StatusCreated, "created", item, nil)
}

func (h *ExamBankHandler) UpdateQuestion(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid question id", nil) }
	var request exambanks.UpdateQuestionInput
	if err := c.Bind(&request); err != nil { return response.Error(c, http.StatusBadRequest, "invalid request body", nil) }
	if errs := validation.Required(map[string]string{"question_type": request.QuestionType, "prompt": request.Prompt}); validation.HasErrors(errs) { return response.Error(c, http.StatusBadRequest, "validation error", errs) }
	actorID, requestID := actorContext(c)
	item, err := h.service.UpdateQuestion(c.Request().Context(), actorID, requestID, id, request)
	if err != nil {
		if errors.Is(err, exambanks.ErrInvalidInput) { return response.Error(c, http.StatusBadRequest, "validation error", nil) }
		if errors.Is(err, exambanks.ErrQuestionNotFound) { return response.Error(c, http.StatusNotFound, "question not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to update question", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *ExamBankHandler) DeleteQuestion(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil { return response.Error(c, http.StatusBadRequest, "invalid question id", nil) }
	actorID, requestID := actorContext(c)
	if err := h.service.DeleteQuestion(c.Request().Context(), actorID, requestID, id); err != nil {
		if errors.Is(err, exambanks.ErrQuestionNotFound) { return response.Error(c, http.StatusNotFound, "question not found", nil) }
		return response.Error(c, http.StatusInternalServerError, "failed to delete question", nil)
	}
	return c.NoContent(http.StatusNoContent)
}