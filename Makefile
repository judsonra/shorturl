SHELL := /bin/bash
PROFILE ?= smoke
.PHONY: dev install ui build lint test test-backend test-frontend test-bdd test-integration test-e2e test-race test-coverage test-load test-stress test-soak test-all quality
dev:
	docker compose -f compose.dev.yaml up --build
install:
	cd web && npm ci && npx playwright install chromium
ui:
	cd web && npm run build
build: ui
	mkdir -p reports
	go build -o reports/shorturl ./cmd/shorturl
lint: ui
	go vet ./...
test-backend:
	go test -short ./internal/app
test-frontend:
	cd web && npm test -- --coverage --coverage.include=src/App.tsx --coverage.thresholds.statements=80
test: test-backend test-frontend
test-bdd test-integration:
	go test -count=1 ./internal/app ./tests/deploy
test-e2e: ui
	SUITE=gui go test -v -count=1 -timeout 10m ./internal/app
test-race:
	go test -race -count=1 ./internal/app
test-coverage:
	mkdir -p reports
	go test -count=1 -coverprofile=reports/backend.out ./internal/app
	go tool cover -func=reports/backend.out | tee reports/backend.txt
	awk '/^total:/ {ok=($$3+0>=85)} END {exit !ok}' reports/backend.txt
test-load:
	SUITE=load PROFILE=$(PROFILE) go test -v -count=1 -timeout 3h ./internal/app
test-stress:
	$(MAKE) test-load PROFILE=stress
test-soak:
	$(MAKE) test-load PROFILE=soak
test-all: test test-bdd test-e2e test-race
quality: lint test-all test-coverage
	$(MAKE) test-load PROFILE=quick
	git diff --check
