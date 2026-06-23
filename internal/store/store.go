package store

import (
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
