include .env.local
export

.PHONY: dev docker-up docker-down migrate-up migrate-down

docker-up:
	docker compose --env-file .env.local up -d

docker-down:
	docker compose --env-file .env.local down

dev:
	go run ./cmd/api

migrate-up:
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DATABASE_URL)" down 1
