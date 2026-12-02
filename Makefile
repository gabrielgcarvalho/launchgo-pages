BIN := bin/launchgo
PKG := ./...

COMPOSE_PROJECT ?= launchgo-pages
COMPOSE_NETWORK := $(COMPOSE_PROJECT)_default
PG_URL := postgres://launchgo:launchgo@postgres:5432/launchgo?sslmode=disable

DOCKER_SQLC := docker run --rm \
	-v $(CURDIR):/src -w /src \
	sqlc/sqlc:latest

DOCKER_MIGRATE := docker run --rm \
	--network $(COMPOSE_NETWORK) \
	-v $(CURDIR)/migrations:/migrations \
	migrate/migrate:latest \
	-path=/migrations -database "$(PG_URL)"

.PHONY: help build run-api run-worker run-serve test vet fmt tidy clean \
	up down logs ps psql sqlc migrate-up migrate-down migrate-create \
	install-hooks

help:
	@echo "Go:"
	@echo "  build            compile ./cmd/launchgo to $(BIN)"
	@echo "  run-api          go run ./cmd/launchgo api"
	@echo "  run-worker       go run ./cmd/launchgo worker"
	@echo "  run-serve        go run ./cmd/launchgo serve"
	@echo "  test             go test $(PKG) -race"
	@echo "  vet              go vet $(PKG)"
	@echo "  fmt              gofmt -w on the repo"
	@echo "  tidy             go mod tidy"
	@echo "  clean            remove $(BIN)"
	@echo ""
	@echo "Infra (docker compose):"
	@echo "  up               start postgres + versitygw + bucket"
	@echo "  down             stop and remove containers"
	@echo "  logs             follow logs from all services"
	@echo "  ps               list compose services"
	@echo "  psql             open psql shell in the postgres container"
	@echo ""
	@echo "Database:"
	@echo "  sqlc             regenerate Go code from sql/queries/*.sql"
	@echo "  migrate-up       apply all pending migrations"
	@echo "  migrate-down     revert the last migration"
	@echo "  migrate-create NAME=<name>  create a new timestamped migration pair"
	@echo ""
	@echo "Dev setup:"
	@echo "  install-hooks    point git at .githooks/ (commit-msg + pre-commit)"

build:
	go build -o $(BIN) ./cmd/launchgo

run-api:
	go run ./cmd/launchgo api

run-worker:
	go run ./cmd/launchgo worker

run-serve:
	go run ./cmd/launchgo serve

test:
	go test -race $(PKG)

vet:
	go vet $(PKG)

fmt:
	gofmt -w .

tidy:
	go mod tidy

clean:
	rm -f $(BIN)

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

ps:
	docker compose ps

psql:
	docker compose exec postgres psql -U launchgo -d launchgo

sqlc:
	$(DOCKER_SQLC) generate

migrate-up:
	$(DOCKER_MIGRATE) up

migrate-down:
	$(DOCKER_MIGRATE) down 1

migrate-create:
	@test -n "$(NAME)" || (echo "usage: make migrate-create NAME=some_name"; exit 1)
	docker run --rm -v $(CURDIR)/migrations:/migrations migrate/migrate:latest \
		create -ext sql -dir /migrations -seq $(NAME)

install-hooks:
	chmod +x .githooks/commit-msg .githooks/pre-commit
	git config core.hooksPath .githooks
	@echo "git hooks installed (core.hooksPath=.githooks)"
