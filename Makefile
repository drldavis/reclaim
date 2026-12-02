include .env.local
export

.PHONY: dev ai-dev docker-up docker-down migrate-up migrate-down build docker-build test-integration sign-in release-ios

docker-up:
	docker compose --env-file .env.local up -d

docker-down:
	docker compose --env-file .env.local down

dev:
	go run ./cmd/api | tee /tmp/reclaim-api.log

ai-dev:
	wt step tether -- sh -c "go run ./cmd/api | tee /tmp/reclaim-api.log"

migrate-up:
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DATABASE_URL)" down 1

build:
	go build ./...

docker-build:
	docker build -t reclaim-api .

test-integration:
	go test -tags=integration -v -count=1 -timeout=120s ./internal/integration/...

sign-in:
	@set -eu; cd mobile; set -a; . ./.env.development; set +a; \
		: "$${EMAIL:?Set EMAIL in mobile/.env.development}"; \
		: "$${PASSWORD:?Set PASSWORD in mobile/.env.development}"; \
		maestro --device "$$SIMULATOR_UDID" test maestro/sign-in.yaml -e "EMAIL=$$EMAIL" -e "PASSWORD=$$PASSWORD"

release-ios:
	cd mobile && ./scripts/release-ios.sh
