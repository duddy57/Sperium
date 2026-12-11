.PHONY: up down test test-race lint format proto migrate sqlc

up:
	docker compose up -d --wait

lint:
	GOOS=linux golangci-lint run --fix

format:
	GOOS=linux golangci-lint fmt

migrate:
	go run ./cmd/migrate/main.go

sqlc:
	sqlc generate

down:
	docker compose down -v

run-%:
	go build -o bin/$* ./cmd/$*
	exec bin/$*


test:
	go test ./...

test-race:
	go test -race ./...

proto:
	buf lint
	buf generate
