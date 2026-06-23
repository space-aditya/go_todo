package store

import (
	"sync"
	"time"

	"github.com/space-aditya/go_todo/internal/model"
)

// MemoryStore is an in‑memory implementation of Storer.
type MemoryStore struct {
	mu     sync.Mutex
	nextID int64
	items  map[int64]model.TodoItem
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextID: 1,
		items:  make(map[int64]model.TodoItem),
	}
}

func (s *MemoryStore) Create(task string, dueDate time.Time) (model.TodoItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := model.TodoItem{
		ID:      s.nextID,
		Task:    task,
		DueDate: dueDate,
	}
	s.items[item.ID] = item
	s.nextID++
	return item, nil
}

func (s *MemoryStore) Get(id int64) (model.TodoItem, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, ok := s.items[id]
	return item, ok, nil
}

func (s *MemoryStore) List(includeCompleted bool) ([]model.TodoItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	res := make([]model.TodoItem, 0, len(s.items))
	for _, item := range s.items {
		if !includeCompleted && item.Completed {
			continue
		}
		res = append(res, item)
	}
	// sort by due date ascending
	for i := range res {
		for j := i + 1; j < len(res); j++ {
			if res[j].DueDate.Before(res[i].DueDate) {
				res[i], res[j] = res[j], res[i]
			}
		}
	}
	return res, nil
}

func (s *MemoryStore) Update(id int64, req model.UpdateRequest) (model.TodoItem, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, ok := s.items[id]
	if !ok {
		return model.TodoItem{}, false, nil
	}

	if req.Task != nil {
		item.Task = *req.Task
	}
	if req.DueDate != nil {
		dueDate, err := parseDueDate(*req.DueDate)
		if err != nil {
			return model.TodoItem{}, false, err
		}
		item.DueDate = dueDate
	}
	if req.Completed != nil {
		item.Completed = *req.Completed
	}

	s.items[id] = item
	return item, true, nil
}

func (s *MemoryStore) Delete(id int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[id]; !ok {
		return false, nil
	}
	delete(s.items, id)
	return true, nil
}
