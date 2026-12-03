COMPOSE := docker compose
DEV     := docker compose -f compose.yaml -f compose.dev.yaml
SEED_ENV = $(if $(SEED_CUSTOMERS),-e SEED_CUSTOMERS=$(SEED_CUSTOMERS))

.DEFAULT_GOAL := help
.PHONY: help up dev down logs ps seed fresh test test-go test-frontend

help: ## List targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-15s %s\n", $$1, $$2}'

up: ## Start the production-like stack (built image)
	$(COMPOSE) up -d --build

dev: ## Start the development stack (air + vite, source mounted)
	$(DEV) up -d --build

down: ## Stop every service (volumes are kept)
	$(DEV) down

logs: ## Follow logs; pick services with s="app worker"
	$(DEV) logs -f --tail=100 $(s)

ps: ## Show service status
	$(DEV) ps

seed: ## Seed fake customers into the dev database; size with SEED_CUSTOMERS=n
	$(DEV) exec $(SEED_ENV) app go run . db:seed

fresh: ## Drop every table, migrate and seed the dev database again
	$(DEV) exec $(SEED_ENV) app go run . migrate:fresh --seed --force

test: test-go test-frontend ## Build, vet and test Go; typecheck and lint the frontend

test-go:
	$(DEV) up -d --wait postgres
	$(DEV) run --rm --no-deps -e OTEL_SDK_DISABLED=true app sh -c 'go build ./... && go vet ./... && go test ./...'

test-frontend:
	$(DEV) run --rm --no-deps vite sh -c 'docker/node/ensure-deps.sh && npm run types:check && npm run check'
