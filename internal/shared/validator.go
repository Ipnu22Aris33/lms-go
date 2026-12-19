package shared

import (
	"errors"
	"strings"

	"github.com/go-playground/validator"
)

func ValidationErrors(err error) map[string]string {
	result := make(map[string]string)

	var validationErrors validator.ValidationErrors

	if errors.As(err, &validationErrors) {
		for _, field := range validationErrors {
			name := strings.ToLower(field.Field())

			switch field.Tag() {
			case "required":
				result[name] = "This field is required"
			case "email":
				result[name] = "Invalid email format"
			case "min":
				result[name] = "Minimum length is " + field.Param()
			case "max":
				result[name] = "Maximum length is " + field.Param()
			default:
				result[name] = "Invalid value"

			}
		}
	}
	return result
}