include .env.example
-include .env
export

.PHONY: dev-up dev-down sqlc migrate-up migrate-down test swag build run-api run-worker

dev-up:
	docker compose up -d postgres redis

dev-down:
	docker compose down

sqlc:
	sqlc generate

migrate-up:
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DATABASE_URL)" down 1

test:
	go test ./... -race -count=1

swag:
	swag init -g cmd/api/main.go -o docs

build:
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker

run-api:
	go run ./cmd/api

run-worker:
	go run ./cmd/worker
