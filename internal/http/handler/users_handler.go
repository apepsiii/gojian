package handler

import (
	"errors"
	"net/http"
	"strconv"

	"cbt_apep/internal/auth"
	"cbt_apep/internal/http/response"
	"cbt_apep/internal/validation"
	"cbt_apep/internal/users"

	"github.com/labstack/echo/v4"
)

type UsersHandler struct {
	service *users.Service
}

func NewUsersHandler(service *users.Service) *UsersHandler {
	return &UsersHandler{service: service}
}

func (h *UsersHandler) List(c echo.Context) error {
	items, err := h.service.List(c.Request().Context())
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "failed to fetch users", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", items, nil)
}

func (h *UsersHandler) Get(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid user id", nil)
	}
	item, err := h.service.Get(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, users.ErrNotFound) {
			return response.Error(c, http.StatusNotFound, "user not found", nil)
		}
		return response.Error(c, http.StatusInternalServerError, "failed to fetch user", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *UsersHandler) Create(c echo.Context) error {
	var request users.CreateUserInput
	if err := c.Bind(&request); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", nil)
	}
	if errs := validation.Required(map[string]string{
		"username":     request.Username,
		"password":     request.Password,
		"display_name": request.DisplayName,
		"role":         request.Role,
	}); validation.HasErrors(errs) {
		return response.Error(c, http.StatusBadRequest, "validation error", errs)
	}
	actorID, requestID := actorContext(c)
	item, err := h.service.Create(c.Request().Context(), actorID, requestID, request)
	if err != nil {
		if errors.Is(err, users.ErrInvalidInput) {
			return response.Error(c, http.StatusBadRequest, "validation error", nil)
		}
		return response.Error(c, http.StatusInternalServerError, "failed to create user", nil)
	}
	return response.JSON(c, http.StatusCreated, "created", item, nil)
}

func (h *UsersHandler) Update(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid user id", nil)
	}
	var request users.UpdateUserInput
	if err := c.Bind(&request); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", nil)
	}
	if errs := validation.Required(map[string]string{
		"display_name": request.DisplayName,
		"role":         request.Role,
	}); validation.HasErrors(errs) {
		return response.Error(c, http.StatusBadRequest, "validation error", errs)
	}
	actorID, requestID := actorContext(c)
	item, err := h.service.Update(c.Request().Context(), actorID, requestID, id, request)
	if err != nil {
		if errors.Is(err, users.ErrInvalidInput) {
			return response.Error(c, http.StatusBadRequest, "validation error", nil)
		}
		if errors.Is(err, users.ErrNotFound) {
			return response.Error(c, http.StatusNotFound, "user not found", nil)
		}
		return response.Error(c, http.StatusInternalServerError, "failed to update user", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", item, nil)
}

func (h *UsersHandler) Delete(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid user id", nil)
	}
	actorID, requestID := actorContext(c)
	if err := h.service.Delete(c.Request().Context(), actorID, requestID, id); err != nil {
		if errors.Is(err, users.ErrNotFound) {
			return response.Error(c, http.StatusNotFound, "user not found", nil)
		}
		return response.Error(c, http.StatusInternalServerError, "failed to delete user", nil)
	}
	return c.NoContent(http.StatusNoContent)
}

func parseID(value string) (int64, error) {
	return strconv.ParseInt(value, 10, 64)
}

func actorContext(c echo.Context) (*int64, string) {
	requestID, _ := c.Get("request_id").(string)
	claims, _ := c.Get("auth_claims").(*auth.Claims)
	if claims == nil {
		return nil, requestID
	}
	return &claims.UserID, requestID
}