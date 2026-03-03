package repository

import "errors"

var (
	ErrNotFound     = errors.New("record not found")
	ErrDuplicate    = errors.New("duplicate record")
	ErrBusinessRule = errors.New("business rule violation")
	ErrValidation   = errors.New("validation error")
)
