package response

import "github.com/labstack/echo/v4"

type SuccessEnvelope struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Meta    interface{} `json:"meta,omitempty"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorEnvelope struct {
	Success   bool              `json:"success"`
	Message   string            `json:"message"`
	RequestID string            `json:"request_id,omitempty"`
	Errors    []ValidationError `json:"errors,omitempty"`
}

func JSON(c echo.Context, code int, message string, data interface{}, meta interface{}) error {
	return c.JSON(code, SuccessEnvelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

func Error(c echo.Context, code int, message string, errors []ValidationError) error {
	requestID, _ := c.Get("request_id").(string)
	return c.JSON(code, ErrorEnvelope{
		Success:   false,
		Message:   message,
		RequestID: requestID,
		Errors:    errors,
	})
}
