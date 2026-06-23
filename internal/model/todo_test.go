package model

import (
	"testing"
	"time"
)

func TestTodoItem_ToResponse(t *testing.T) {
	item := TodoItem{
		ID:        42,
		Task:      "test task",
		DueDate:   time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC),
		Completed: true,
	}

	resp := item.ToResponse()
	if resp.ID != 42 {
		t.Fatalf("expected id 42, got %d", resp.ID)
	}
	if resp.Task != "test task" {
		t.Fatalf("expected task %q, got %q", item.Task, resp.Task)
	}
	if resp.DueDate != "2026-06-23" {
		t.Fatalf("expected due_date 2026-06-23, got %q", resp.DueDate)
	}
	if !resp.Completed {
		t.Fatal("expected completed true")
	}
}
