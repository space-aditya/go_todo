package model

import "errors"

var (
	ErrMissingTask    = errors.New("task is required")
	ErrInvalidDueDate = errors.New("due_date must be in YYYY-MM-DD or RFC3339 format")
	ErrNotFound       = errors.New("not found")
	ErrInvalidPayload = errors.New("invalid payload")
)
