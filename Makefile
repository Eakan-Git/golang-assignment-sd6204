COMPOSE := docker compose
# Shell expression, evaluated once the API is running.
API_URL = http://$$($(COMPOSE) port api 8080 | sed 's/127\.0\.0\.1/localhost/')

.DEFAULT_GOAL := help
.PHONY: help run build migrate migrate-down start stop clean logs test smoke

help: ## List available commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-13s %s\n", $$1, $$2}'

run: ## Build, migrate and start the whole app
	@$(MAKE) build
	@$(MAKE) migrate
	@$(MAKE) start

build: ## Build the API image
	$(COMPOSE) build api

migrate: ## Apply pending migrations (starts the database if needed)
	$(COMPOSE) run --rm migrate up

migrate-down: ## Roll back the last migration
	$(COMPOSE) run --rm migrate down 1

start: ## Start the app and wait until it is healthy
	$(COMPOSE) up -d --wait api
	@echo "Swagger UI: $(API_URL)/swagger/"

stop: ## Stop the app, keep the data
	$(COMPOSE) down

clean: ## Stop the app and delete the data
	$(COMPOSE) down --volumes

logs: ## Follow the API logs
	$(COMPOSE) logs -f api

test: ## Run unit tests (needs Go installed)
	go test ./...

smoke: ## Check every endpoint of the running app
	bash scripts/smoke_test.sh "$(API_URL)"
