include .env.example
-include .env
export

.PHONY: dev-up dev-down sqlc migrate-up migrate-down seed test swag build run-api run-worker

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

seed:
	docker compose exec -T postgres psql -U orderflow -d orderflow -v ON_ERROR_STOP=1 < db/seeds/seed.sql

test:
	go test ./... -race -count=1

swag:
	swag init -g cmd/api/main.go -o docs --parseInternal

build:
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker

run-api:
	go run ./cmd/api

run-worker:
	go run ./cmd/worker
