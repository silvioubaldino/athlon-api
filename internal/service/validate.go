package service

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/org/athlon/internal/repository"
)

var validate = validator.New()

// validateStruct validates a struct using go-playground/validator tags.
// Returns ErrValidation if validation fails.
func validateStruct(v any) error {
	if err := validate.Struct(v); err != nil {
		return fmt.Errorf("%s: %w", err.Error(), repository.ErrValidation)
	}
	return nil
}
