package store

import (
	"strings"
	"time"

	"github.com/space-aditya/go_todo/internal/model"
)

// Storer defines the complete storage contract.
type Storer interface {
	Create(task string, dueDate time.Time) (model.TodoItem, error)
	Get(id int64) (model.TodoItem, bool, error)
	List(includeCompleted bool) ([]model.TodoItem, error)
	Update(id int64, req model.UpdateRequest) (model.TodoItem, bool, error)
	Delete(id int64) (bool, error)
}

// parseDueDate is shared by all implementations.
func parseDueDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, model.ErrInvalidDueDate
	}
	if t, err := time.Parse("2006-01-02", value); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, model.ErrInvalidDueDate
}
