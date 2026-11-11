package validator

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

func FormatErrors(err error) map[string]string {
	errors := make(map[string]string)

	validationError, ok := err.(validator.ValidationErrors)
	if !ok {
		return errors
	}

	for _, field := range validationError {
		name := strings.ToLower(field.Field())

		switch field.Tag() {
		case "required":
			errors[name] = "This field is required"
		case "email":
			errors[name] = "Invalid email format"
		case "min":
			errors[name] = "Value is too short"
		case "max":
			errors[name] = "Value is too long"
		default:
			errors[name] = "Invalid value"
		}
	}

	return errors
}
