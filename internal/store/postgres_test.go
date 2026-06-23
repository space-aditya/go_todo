package store

import (
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/space-aditya/go_todo/internal/model"
)

func newPostgresStore(t *testing.T) (*PostgresStore, sqlmock.Sqlmock, func()) {
	t.Helper()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("failed to open sqlmock database: %v", err)
	}

	cleanup := func() {
		_ = db.Close()
	}

	return NewPostgresStore(db), mock, cleanup
}

func TestPostgresStore_Create(t *testing.T) {
	dueDate := time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC)
	store, mock, cleanup := newPostgresStore(t)
	defer cleanup()

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO todos (task, due_date) VALUES ($1, $2) RETURNING id, task, due_date, completed`)).
		WithArgs("task", dueDate).
		WillReturnRows(sqlmock.NewRows([]string{"id", "task", "due_date", "completed"}).AddRow(1, "task", dueDate, false))

	item, err := store.Create("task", dueDate)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if item.ID != 1 || item.Task != "task" {
		t.Fatalf("unexpected item returned: %+v", item)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected mock expectations to be met: %v", err)
	}
}

func TestPostgresStore_Get_NotFound(t *testing.T) {
	store, mock, cleanup := newPostgresStore(t)
	defer cleanup()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, task, due_date, completed FROM todos WHERE id = $1`)).
		WithArgs(int64(42)).
		WillReturnError(sql.ErrNoRows)

	_, ok, err := store.Get(42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if ok {
		t.Fatal("expected ok to be false for missing row")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected mock expectations to be met: %v", err)
	}
}

func TestPostgresStore_Get_Success(t *testing.T) {
	dueDate := time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC)
	store, mock, cleanup := newPostgresStore(t)
	defer cleanup()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, task, due_date, completed FROM todos WHERE id = $1`)).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "task", "due_date", "completed"}).AddRow(1, "task", dueDate, true))

	item, ok, err := store.Get(1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !ok {
		t.Fatal("expected ok to be true")
	}
	if item.Task != "task" || !item.Completed {
		t.Fatalf("unexpected item returned: %+v", item)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected mock expectations to be met: %v", err)
	}
}

func TestPostgresStore_List(t *testing.T) {
	dueDate1 := time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC)
	dueDate2 := dueDate1.Add(24 * time.Hour)
	store, mock, cleanup := newPostgresStore(t)
	defer cleanup()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, task, due_date, completed FROM todos WHERE completed = false ORDER BY due_date ASC`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "task", "due_date", "completed"}).
			AddRow(1, "task1", dueDate1, false).
			AddRow(2, "task2", dueDate2, false))

	items, err := store.List(false)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(items))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected mock expectations to be met: %v", err)
	}
}

func TestPostgresStore_Update(t *testing.T) {
	dueDate := time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC)
	newDueDate := dueDate.Add(48 * time.Hour)
	store, mock, cleanup := newPostgresStore(t)
	defer cleanup()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, task, due_date, completed FROM todos WHERE id = $1`)).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "task", "due_date", "completed"}).AddRow(1, "task", dueDate, false))

	mock.ExpectQuery(regexp.QuoteMeta(`UPDATE todos SET task = $1, due_date = $2, completed = $3
         WHERE id = $4
         RETURNING id, task, due_date, completed`)).
		WithArgs("updated", newDueDate, true, int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "task", "due_date", "completed"}).AddRow(1, "updated", newDueDate, true))

	req := model.UpdateRequest{
		Task:      ptrString("updated"),
		DueDate:   ptrString(newDueDate.Format("2006-01-02")),
		Completed: ptrBool(true),
	}

	item, ok, err := store.Update(1, req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !ok {
		t.Fatal("expected ok to be true")
	}
	if item.Task != "updated" || !item.Completed {
		t.Fatalf("unexpected item returned: %+v", item)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected mock expectations to be met: %v", err)
	}
}

func TestPostgresStore_Delete(t *testing.T) {
	store, mock, cleanup := newPostgresStore(t)
	defer cleanup()

	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM todos WHERE id = $1`)).
		WithArgs(int64(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	deleted, err := store.Delete(1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !deleted {
		t.Fatal("expected deleted to be true")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected mock expectations to be met: %v", err)
	}
}

func ptrString(value string) *string {
	return &value
}

func ptrBool(value bool) *bool {
	return &value
}
