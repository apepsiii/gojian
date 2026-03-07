package handler

import (
	"errors"
	"net/http"

	"cbt_apep/internal/auth"
	"cbt_apep/internal/http/response"
	appmiddleware "cbt_apep/internal/http/middleware"
	"cbt_apep/internal/validation"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	service *auth.Service
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RefreshRequest struct {
	AccessToken string `json:"access_token"`
}

func NewAuthHandler(service *auth.Service) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Login(c echo.Context) error {
	var request LoginRequest
	if err := c.Bind(&request); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", nil)
	}
	if errs := validation.Required(map[string]string{
		"username": request.Username,
		"password": request.Password,
	}); validation.HasErrors(errs) {
		return response.Error(c, http.StatusBadRequest, "validation error", errs)
	}

	token, user, err := h.service.Login(c.Request().Context(), request.Username, request.Password)
	if err != nil {
		status := http.StatusUnauthorized
		message := "invalid credentials"
		if errors.Is(err, auth.ErrInactiveUser) {
			status = http.StatusForbidden
			message = "user is inactive"
		}
		return response.Error(c, status, message, nil)
	}

	return response.JSON(c, http.StatusOK, "ok", map[string]interface{}{
		"access_token": token,
		"token_type":   "Bearer",
		"user": map[string]interface{}{
			"id":           user.ID,
			"username":     user.Username,
			"display_name": user.DisplayName,
			"role":         user.Role,
		},
	}, nil)
}

func (h *AuthHandler) Refresh(c echo.Context) error {
	var request RefreshRequest
	if err := c.Bind(&request); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", nil)
	}
	if errs := validation.Required(map[string]string{
		"access_token": request.AccessToken,
	}); validation.HasErrors(errs) {
		return response.Error(c, http.StatusBadRequest, "validation error", errs)
	}

	token, user, err := h.service.Refresh(c.Request().Context(), request.AccessToken)
	if err != nil {
		status := http.StatusUnauthorized
		message := "invalid token"
		if errors.Is(err, auth.ErrInactiveUser) {
			status = http.StatusForbidden
			message = "user is inactive"
		}
		return response.Error(c, status, message, nil)
	}

	return response.JSON(c, http.StatusOK, "ok", map[string]interface{}{
		"access_token": token,
		"token_type":   "Bearer",
		"user": map[string]interface{}{
			"id":           user.ID,
			"username":     user.Username,
			"display_name": user.DisplayName,
			"role":         user.Role,
		},
	}, nil)
}

func (h *AuthHandler) Logout(c echo.Context) error {
	claims, ok := c.Get("auth_claims").(*auth.Claims)
	if !ok || claims == nil {
		return response.Error(c, http.StatusUnauthorized, "unauthorized", nil)
	}
	if err := h.service.Logout(c.Request().Context(), claims); err != nil {
		return response.Error(c, http.StatusUnauthorized, "unauthorized", nil)
	}
	return response.JSON(c, http.StatusOK, "ok", map[string]interface{}{"logged_out": true}, nil)
}

func (h *AuthHandler) Me(c echo.Context) error {
	claims, ok := c.Get("auth_claims").(*auth.Claims)
	if !ok || claims == nil {
		return response.Error(c, http.StatusUnauthorized, "unauthorized", nil)
	}

	user, err := h.service.CurrentUser(c.Request().Context(), claims)
	if err != nil {
		return response.Error(c, http.StatusUnauthorized, "unauthorized", nil)
	}

	return response.JSON(c, http.StatusOK, "ok", map[string]interface{}{
		"id":           user.ID,
		"username":     user.Username,
		"display_name": user.DisplayName,
		"role":         user.Role,
		"is_active":    user.IsActive,
	}, nil)
}

// CSRFToken returns the current CSRF token so the frontend can store it
// and include it in subsequent mutating requests via the X-CSRF-Token header.
// The token is also set as a cookie by the CSRF middleware automatically;
// this endpoint just exposes it in the JSON body for convenience.
func (h *AuthHandler) CSRFToken(c echo.Context) error {
	token := appmiddleware.GetCSRFToken(c)
	return response.JSON(c, http.StatusOK, "ok", map[string]interface{}{
		"csrf_token": token,
	}, nil)
}