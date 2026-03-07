package validation

import (
	"strings"

	"cbt_apep/internal/http/response"
)

func Required(fields map[string]string) []response.ValidationError {
	errors := make([]response.ValidationError, 0)
	for field, value := range fields {
		if strings.TrimSpace(value) == "" {
			errors = append(errors, response.ValidationError{
				Field:   field,
				Message: field + " is required",
			})
		}
	}
	return errors
}

func HasErrors(errors []response.ValidationError) bool {
	return len(errors) > 0
}