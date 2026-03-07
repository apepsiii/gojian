package middleware

import (
	"net/http"
	"strings"

	"cbt_apep/internal/auth"
	"cbt_apep/internal/http/response"

	"github.com/labstack/echo/v4"
)

func Auth(service *auth.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get("Authorization")
			if header == "" {
				return response.Error(c, 401, "missing authorization header", nil)
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				return response.Error(c, 401, "invalid authorization header", nil)
			}

			claims, err := service.ParseAccessToken(parts[1])
			if err != nil {
				return response.Error(c, 401, "invalid token", nil)
			}

			c.Set("auth_claims", claims)
			return next(c)
		}
	}
}

func RequireRoles(roles ...string) echo.MiddlewareFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[strings.ToLower(role)] = struct{}{}
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims, ok := c.Get("auth_claims").(*auth.Claims)
			if !ok || claims == nil {
				return response.Error(c, http.StatusUnauthorized, "unauthorized", nil)
			}

			if _, ok := allowed[strings.ToLower(claims.Role)]; !ok {
				return response.Error(c, http.StatusForbidden, "forbidden", nil)
			}

			return next(c)
		}
	}
}