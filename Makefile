.PHONY: run run-server run-worker up down test fmt tidy migrate

run:
	@echo "Start both processes in separate terminals"
	@echo "make run-server"
	@echo "make run-worker"

run-server:
	go run ./cmd/bot-server

run-worker:
	go run ./cmd/worker

up:
	docker compose up --build -d

down:
	docker compose down -v

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal ./test

tidy:
	go mod tidy

migrate:
	@echo "TODO: wire migration tool (goose/atlas)"
