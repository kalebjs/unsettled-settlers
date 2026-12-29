.PHONY: build dev-server dev-web proto lint test test-go test-web e2e up down clean

build: ## Build the web bundle and the single Go binary at bin/server
	cd web && pnpm install --frozen-lockfile && pnpm build
	go build -o bin/server ./cmd/server

dev-server: ## Run the Go server with in-memory storage (no Docker needed)
	go run ./cmd/server

dev-web: ## Run Vite on :5173, proxying /api and WebSockets to :8080
	cd web && pnpm dev

proto: ## Regenerate TypeScript protocol types from Go
	go tool tygo generate

lint: ## Go + web linters and formatters check
	golangci-lint run ./...
	cd web && pnpm lint

test-go: ## Go unit, simulation, HTTP/WebSocket and Postgres integration tests
	go test -race -count=1 -timeout 180s ./...

test-web: ## Vitest unit and component tests
	cd web && pnpm test

test: test-go test-web

e2e: ## Playwright multi-device browser tests against the built server
	cd web && pnpm e2e

up: ## Build and start the LAN stack (app + Postgres)
	docker compose up --build -d

down: ## Stop the LAN stack (data stays in the pgdata volume)
	docker compose down

clean:
	rm -rf bin web/dist/assets web/test-results web/playwright-report
