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

# Load tests (design.md §10). k6 runs in a one-off container on the compose network, not as a
# compose service, and writes its metrics to Prometheus for the "Yük testi" dashboard.
K6_IMAGE   := grafana/k6:2.4.0
LOAD_DIR   := storage/app/private/loadtest
LOAD_IDS   := $(LOAD_DIR)/provider-ids.json
RATE       ?= 300
VUS        ?= 20
CAMPAIGN_ID ?= 1
# Only the webhook secret is passed to k6, read from the local env file.
WEBHOOK_SECRET ?= $(shell sed -n 's/^WEBHOOK_SECRET=//p' .env 2>/dev/null)
K6 = docker run --rm -i --network smart-campaign-composer_default \
	-v "$(CURDIR)/loadtest/k6:/scripts:ro" -v "$(CURDIR)/$(LOAD_DIR):/data:ro" \
	-e K6_PROMETHEUS_RW_SERVER_URL=http://prometheus:9090/api/v1/write \
	-e 'K6_PROMETHEUS_RW_TREND_STATS=p(50),p(95),p(99),max' \
	$(K6_IMAGE) run --no-usage-report -o experimental-prometheus-rw

.PHONY: load-send k6-webhooks k6-reads

load-send: ## Send a load-test campaign without Claude; options with LOAD_ARGS="--channels=sms --cities=Ankara --ab"
	$(DEV) exec app go run . campaign:load-test --export=$(LOAD_IDS) $(LOAD_ARGS)

k6-webhooks: ## Signed webhook events at RATE per second (default 300) for the last load-send campaign
	$(K6) --tag testid=webhooks -e WEBHOOK_SECRET=$(WEBHOOK_SECRET) -e RATE=$(RATE) /scripts/webhooks.js

k6-reads: ## Dashboard, campaign page (CAMPAIGN_ID) and segment previews with VUS users (default 20)
	$(K6) --tag testid=reads -e CAMPAIGN_ID=$(CAMPAIGN_ID) -e VUS=$(VUS) /scripts/reads.js
