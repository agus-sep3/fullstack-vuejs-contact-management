package validator

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

// Validate validates a struct based on the validator tags
func Validate(s interface{}) error {
	err := validate.Struct(s)
	if err != nil {
		if _, ok := err.(*validator.InvalidValidationError); ok {
			return err
		}

		var errMessages []string
		for _, err := range err.(validator.ValidationErrors) {
			field := err.Field()
			tag := err.Tag()
			errMessages = append(errMessages, fmt.Sprintf("%s failed on the '%s' tag", field, tag))
		}

		return fmt.Errorf(strings.Join(errMessages, ", "))
	}
	return nil
}

// ValidateVar validates a single variable
func ValidateVar(field interface{}, tag string) error {
	err := validate.Var(field, tag)
	if err != nil {
		return err
	}
	return nil
}

// RegisterCustomValidation registers a custom validation function
func RegisterCustomValidation(tag string, fn validator.Func) error {
	return validate.RegisterValidation(tag, fn)
}

// GetValidator returns the validator instance
func GetValidator() *validator.Validate {
	return validate
}