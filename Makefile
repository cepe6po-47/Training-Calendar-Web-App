.PHONY: run build migrate-up migrate-down test

run:
	go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

migrate-up:
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/training_calendar?sslmode=disable" up

migrate-down:
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/training_calendar?sslmode=disable" down

test:
	go test -v ./...