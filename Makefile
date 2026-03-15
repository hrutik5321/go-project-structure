APP_NAME=server

.PHONY: run build test tidy fmt swagger sqlc up down \
        migrate-up migrate-down migrate-down-all migrate-version migrate-force migrate-create \
        release release-skip-tests release-migrate-only

run:
	go run ./cmd/server

build:
	go build -o bin/$(APP_NAME) ./cmd/server

test:
	go test ./...

tidy:
	go mod tidy

fmt:
	gofmt -w ./cmd ./internal ./pkg

swagger:
	swag init -g cmd/server/main.go -o docs/swagger

sqlc:
	"$(shell go env GOPATH)/bin/sqlc" generate

up:
	docker compose up -d --build

down:
	docker compose down

migrate-up:
	go run ./cmd/migrate -command up

migrate-down:
	go run ./cmd/migrate -command down -steps 1

migrate-down-all:
	go run ./cmd/migrate -command down-all

migrate-version:
	go run ./cmd/migrate -command version

migrate-force:
	@if [ -z "$(VERSION)" ]; then echo "VERSION is required. Usage: make migrate-force VERSION=1"; exit 1; fi
	go run ./cmd/migrate -command force -version $(VERSION)

migrate-create:
	@if [ -z "$(NAME)" ]; then echo "NAME is required. Usage: make migrate-create NAME=add_users_index"; exit 1; fi
	bash ./scripts/new_migration.sh $(NAME)

# Build → test → migrate → deploy
release:
	@bash ./scripts/release.sh

# Build → migrate → deploy (skip tests)
release-skip-tests:
	@bash ./scripts/release.sh --skip-tests

# Migrate only (no build/deploy)
release-migrate-only:
	@bash ./scripts/release.sh --migrate-only
