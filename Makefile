.PHONY: run build test test-cover migrate-up migrate-down clean mocks

run:
	go run cmd/main.go

build:
	go build -o bin/expense-tracker cmd/main.go

test:
	go test ./... -v

test-cover:
	go test ./... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

mocks:
	mockgen -source=internal/domain/interfaces.go -destination=tests/mocks/mock_interfaces.go -package=mocks

migrate-up:
	psql -h localhost -U postgres -d expense_tracker -f migrations/001_create_expenses_table.sql

migrate-down:
	psql -h localhost -U postgres -d expense_tracker -c "DROP TABLE IF EXISTS expenses;"

clean:
	rm -rf bin/ coverage.out coverage.html

deps:
	go mod download
	go mod tidy

init-db:
	psql -h localhost -U postgres -c "CREATE DATABASE expense_tracker;"
