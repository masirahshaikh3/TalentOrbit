# TalentOrbit — common development tasks.
# Every target works without Docker except the Docker Compose db targets.

.DEFAULT_GOAL := help

.PHONY: help api ai frontend frontend-build install migrate migrate-docker db-up db-down fmt vet test build check typecheck smoke e2e e2e-browser

help: ## Show this help
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'

# ---------------------------------------------------------------- backend ----
api: ## Run the Go API server (http://localhost:8080)
	go run ./backend/cmd/server

fmt: ## Format Go source code
	gofmt -w ./backend

test: ## Run Go tests
	go test ./...

vet: ## Run go vet
	go vet ./...

build: ## Build the Go API binary into backend/bin
	mkdir -p backend/bin && go build -o backend/bin/talentorbit-api ./backend/cmd/server

check: fmt vet test build ## Format, vet, test and build the Go API
	@echo "Backend check passed."

# ------------------------------------------------------------- ai-service ----
ai: ## Run the FastAPI AI service (http://localhost:8000)
	cd ai-service && python3 -m uvicorn app.main:app --reload --host 0.0.0.0 --port $${AI_SERVICE_PORT:-8000}

# --------------------------------------------------------------- frontend ----
frontend: ## Run the Vite dev server (http://localhost:5173)
	cd frontend && npm run dev

frontend-build: ## Production build of the frontend
	cd frontend && npm run build

typecheck: ## TypeScript type-check only
	cd frontend && npm run typecheck

smoke: ## SSR-render every route as a regression check
	cd frontend && npm run smoke

# ------------------------------------------------------------ live checks ----
# Both suites need the API running on :8080 (make api); the browser suite also
# needs the Vite dev server on :5173 (make frontend) and Google Chrome.
e2e: ## Live API end-to-end suite (76 checks, real PostgreSQL)
	./scripts/e2e_api.sh

e2e-browser: ## Real-browser end-to-end suite (19 checks, headless Chrome)
	node scripts/e2e_browser.mjs

# --------------------------------------------------------------- database ----
# Applies database/migrations/*.up.sql in order using psql against DATABASE_URL.
# The API also applies pending migrations automatically at startup
# (AUTO_MIGRATE=true), so this target is for manual/CI use.
migrate: ## Apply migrations to DATABASE_URL with psql (no Docker needed)
	@set -e; \
	if [ -z "$$DATABASE_URL" ] && [ -f .env ]; then . ./.env; fi; \
	if [ -z "$$DATABASE_URL" ]; then echo "DATABASE_URL is not set (add it to .env)"; exit 1; fi; \
	for f in $$(ls database/migrations/*.up.sql | sort); do \
		echo "Applying $$f"; \
		psql "$$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$$f"; \
	done

migrate-docker: ## Apply migrations through the Docker Compose PostgreSQL
	@for f in $$(ls database/migrations/*.up.sql | sort); do \
		echo "Applying $$f"; \
		docker compose exec -T postgres psql -U $${POSTGRES_USER:-talentorbit} -d $${POSTGRES_DB:-talentorbit} -v ON_ERROR_STOP=1 -f - < "$$f"; \
	done

db-up: ## Start PostgreSQL with Docker Compose
	docker compose up -d

db-down: ## Stop PostgreSQL (keeps data)
	docker compose down
