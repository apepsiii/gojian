package middleware

import (
	"time"

	"cbt_apep/internal/logger"

	"github.com/labstack/echo/v4"
)

func RequestLogger(log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			latency := time.Since(start)

			requestID, _ := c.Get("request_id").(string)
			log.Info("http request completed",
				"request_id", requestID,
				"method", c.Request().Method,
				"path", c.Path(),
				"status", c.Response().Status,
				"latency_ms", latency.Milliseconds(),
			)
			return err
		}
	}
}
