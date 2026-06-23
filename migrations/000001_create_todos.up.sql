CREATE TABLE IF NOT EXISTS todos (
    id          BIGSERIAL PRIMARY KEY,
    task        TEXT NOT NULL CHECK (task <> ''),
    due_date    TIMESTAMP WITH TIME ZONE NOT NULL,
    completed   BOOLEAN NOT NULL DEFAULT FALSE
);
CREATE INDEX idx_todos_due_date ON todos (due_date);