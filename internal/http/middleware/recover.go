package middleware

import (
	"cbt_apep/internal/http/response"
	"cbt_apep/internal/logger"
	"net/http"

	"github.com/labstack/echo/v4"
	middlewareEcho "github.com/labstack/echo/v4/middleware"
)

func Recover(log *logger.Logger) echo.MiddlewareFunc {
	return middlewareEcho.RecoverWithConfig(middlewareEcho.RecoverConfig{
		DisableStackAll: true,
		LogErrorFunc: func(c echo.Context, err error, stack []byte) error {
			requestID, _ := c.Get("request_id").(string)
			log.Error("panic recovered", "request_id", requestID, "error", err)
			return response.Error(c, http.StatusInternalServerError, "internal server error", nil)
		},
	})
}
