package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"

	"github.com/space-aditya/go_todo/internal/model"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) Create(task string, dueDate time.Time) (model.TodoItem, error) {
	var item model.TodoItem
	err := s.db.QueryRow(
		`INSERT INTO todos (task, due_date) VALUES ($1, $2) RETURNING id, task, due_date, completed`,
		task, dueDate,
	).Scan(&item.ID, &item.Task, &item.DueDate, &item.Completed)
	if err != nil {
		return model.TodoItem{}, fmt.Errorf("insert todo: %w", err)
	}
	return item, nil
}

func (s *PostgresStore) Get(id int64) (model.TodoItem, bool, error) {
	var item model.TodoItem
	err := s.db.QueryRow(
		`SELECT id, task, due_date, completed FROM todos WHERE id = $1`, id,
	).Scan(&item.ID, &item.Task, &item.DueDate, &item.Completed)
	if err == sql.ErrNoRows {
		return model.TodoItem{}, false, nil
	}
	if err != nil {
		return model.TodoItem{}, false, fmt.Errorf("get todo %d: %w", id, err)
	}
	return item, true, nil
}

func (s *PostgresStore) List(includeCompleted bool) ([]model.TodoItem, error) {
	query := `SELECT id, task, due_date, completed FROM todos`
	if !includeCompleted {
		query += ` WHERE completed = false`
	}
	query += ` ORDER BY due_date ASC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("list todos: %w", err)
	}
	defer rows.Close()

	items := make([]model.TodoItem, 0)
	for rows.Next() {
		var item model.TodoItem
		if err := rows.Scan(&item.ID, &item.Task, &item.DueDate, &item.Completed); err != nil {
			return nil, fmt.Errorf("scan todo: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PostgresStore) Update(id int64, req model.UpdateRequest) (model.TodoItem, bool, error) {
	// fetch existing
	existing, ok, err := s.Get(id)
	if err != nil {
		return model.TodoItem{}, false, err
	}
	if !ok {
		return model.TodoItem{}, false, nil
	}

	if req.Task != nil {
		existing.Task = *req.Task
	}
	if req.DueDate != nil {
		dueDate, err := parseDueDate(*req.DueDate)
		if err != nil {
			return model.TodoItem{}, false, err
		}
		existing.DueDate = dueDate
	}
	if req.Completed != nil {
		existing.Completed = *req.Completed
	}

	var updated model.TodoItem
	err = s.db.QueryRow(
		`UPDATE todos SET task = $1, due_date = $2, completed = $3
         WHERE id = $4
         RETURNING id, task, due_date, completed`,
		existing.Task, existing.DueDate, existing.Completed, id,
	).Scan(&updated.ID, &updated.Task, &updated.DueDate, &updated.Completed)
	if err != nil {
		return model.TodoItem{}, false, fmt.Errorf("update todo %d: %w", id, err)
	}
	return updated, true, nil
}

func (s *PostgresStore) Delete(id int64) (bool, error) {
	result, err := s.db.Exec(`DELETE FROM todos WHERE id = $1`, id)
	if err != nil {
		return false, fmt.Errorf("delete todo %d: %w", id, err)
	}
	n, _ := result.RowsAffected()
	return n > 0, nil
}
