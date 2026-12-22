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
	@attempt=0; \
	until $(COMPOSE) exec -T app bash -c 'exec 3<>/dev/tcp/127.0.0.1/3000; printf "GET /health HTTP/1.0\r\nHost: localhost\r\n\r\n" >&3; grep -q "200 OK" <&3' >/dev/null 2>&1; do \
		attempt=$$((attempt + 1)); \
		if [ $$attempt -ge 180 ]; then \
			$(COMPOSE) logs --tail=100 app; \
			echo "Application did not become healthy within 3 minutes" >&2; \
			exit 1; \
		fi; \
		sleep 1; \
	done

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
	DB_CONNECTION=mariadb_test $(COMPOSE) run --rm app go test ./...

lint:
	docker run --rm -v "$(CURDIR):/app" -w /app golangci/golangci-lint:v2.16.0 golangci-lint run

fmt:
	$(COMPOSE) run --rm app sh -c 'find app bootstrap config database routes tests -name "*.go" -print0 | xargs -0 gofmt -w'

shell: env
	$(COMPOSE) run --rm app /bin/sh

reset:
	@if [ "$(CONFIRM_RESET)" != "reset-all-data" ]; then \
		echo "Refusing to reset data. Run: make reset CONFIRM_RESET=reset-all-data" >&2; \
		exit 1; \
	fi
	$(COMPOSE) down -v
