package store

import (
	"testing"
	"time"

	"github.com/space-aditya/go_todo/internal/model"
)

func TestMemoryStore_CreateGetDelete(t *testing.T) {
	store := NewMemoryStore()
	dueDate := time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC)

	item, err := store.Create("buy milk", dueDate)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if item.ID != 1 {
		t.Fatalf("expected id 1, got %d", item.ID)
	}
	if item.Task != "buy milk" {
		t.Fatalf("expected task buy milk, got %q", item.Task)
	}

	got, ok, err := store.Get(item.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !ok {
		t.Fatal("expected item to exist")
	}
	if got.Task != item.Task {
		t.Fatalf("expected task %q, got %q", item.Task, got.Task)
	}

	deleted, err := store.Delete(item.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !deleted {
		t.Fatal("expected item to be deleted")
	}

	_, ok, _ = store.Get(item.ID)
	if ok {
		t.Fatal("expected item to be absent after delete")
	}
}

func TestMemoryStore_ListFiltersAndSorts(t *testing.T) {
	store := NewMemoryStore()
	today := time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC)

	_, _ = store.Create("task later", today.Add(48*time.Hour))
	first, _ := store.Create("task first", today)
	second, _ := store.Create("task second", today.Add(24*time.Hour))
	second.Completed = true
	store.items[second.ID] = second

	items, err := store.List(false)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].ID != first.ID {
		t.Fatalf("expected first item %d, got %d", first.ID, items[0].ID)
	}

	itemsWithCompleted, err := store.List(true)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(itemsWithCompleted) != 3 {
		t.Fatalf("expected 3 items, got %d", len(itemsWithCompleted))
	}
}

func TestMemoryStore_Update(t *testing.T) {
	store := NewMemoryStore()
	dueDate := time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC)
	item, _ := store.Create("initial task", dueDate)

	newTask := "updated task"
	newDue := "2026-06-25"
	completed := true

	updated, ok, err := store.Update(item.ID, model.UpdateRequest{
		Task:      &newTask,
		DueDate:   &newDue,
		Completed: &completed,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !ok {
		t.Fatal("expected item to exist")
	}
	if updated.Task != newTask {
		t.Fatalf("expected task %q, got %q", newTask, updated.Task)
	}
	if !updated.Completed {
		t.Fatal("expected completed to be true")
	}
	if updated.DueDate.Format("2006-01-02") != newDue {
		t.Fatalf("expected due date %q, got %q", newDue, updated.DueDate.Format("2006-01-02"))
	}
}
