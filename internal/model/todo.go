package model

import "time"

type TodoItem struct {
	ID        int64     `json:"id"`
	Task      string    `json:"task"`
	DueDate   time.Time `json:"-"`
	Completed bool      `json:"completed,omitempty"`
}

type CreateRequest struct {
	Task    string `json:"task"`
	DueDate string `json:"due_date"`
}

type UpdateRequest struct {
	Task      *string `json:"task,omitempty"`
	DueDate   *string `json:"due_date,omitempty"`
	Completed *bool   `json:"completed,omitempty"`
}

type Response struct {
	ID        int64  `json:"id"`
	Task      string `json:"task"`
	DueDate   string `json:"due_date"`
	Completed bool   `json:"completed,omitempty"`
}

func (t TodoItem) ToResponse() Response {
	return Response{
		ID:        t.ID,
		Task:      t.Task,
		DueDate:   t.DueDate.Format("2006-01-02"),
		Completed: t.Completed,
	}
}
