module github.com/space-aditya/go_todo

go 1.26.3

replace github.com/space-aditya/go_todo => .

require (
	github.com/DATA-DOG/go-sqlmock v1.5.2
	github.com/go-chi/chi/v5 v5.3.0
	github.com/go-chi/cors v1.2.2
	github.com/golang-migrate/migrate/v4 v4.19.1
	github.com/lib/pq v1.12.3
	go.uber.org/zap v1.28.0
)

require go.uber.org/multierr v1.10.0 // indirect
