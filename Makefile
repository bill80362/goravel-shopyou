.PHONY: env up down restart logs migrate seed test lint fmt shell reset

APP_PORT ?= 3000
COMPOSE := docker compose

env:
	@test -f .env || cp .env.example .env
	@if ! grep -qE '^APP_KEY=.{32,}$$' .env; then \
		$(COMPOSE) run --rm app go run . artisan key:generate; \
	fi
	@grep -qE '^APP_KEY=.{32,}$$' .env || { echo "Failed to initialize APP_KEY in .env" >&2; exit 1; }

up: env
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down

restart: down up

logs:
	$(COMPOSE) logs --tail=200 app mariadb mariadb-test

migrate: env
	$(COMPOSE) run --rm app go run . artisan migrate

seed: env
	$(COMPOSE) run --rm app go run . artisan db:seed

test: env
	$(COMPOSE) run --rm app go test ./...

lint:
	docker run --rm -v "$(CURDIR):/app" -w /app golangci/golangci-lint:v2.16.0 golangci-lint run

fmt:
	$(COMPOSE) run --rm app sh -lc 'find app bootstrap config database routes tests -name "*.go" -print0 | xargs -0 gofmt -w'

shell: env
	$(COMPOSE) run --rm app /bin/sh

reset:
	@if [ "$(CONFIRM_RESET)" != "reset-all-data" ]; then \
		echo "Refusing to reset data. Run: make reset CONFIRM_RESET=reset-all-data" >&2; \
		exit 1; \
	fi
	$(COMPOSE) down -v
