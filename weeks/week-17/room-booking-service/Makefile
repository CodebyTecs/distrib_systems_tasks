SHELL := /bin/bash

GO ?= go
COMPOSE := $(shell docker compose version >/dev/null 2>&1 && echo "docker compose" || echo "docker-compose")
GO_ENV := GOWORK=off GOTOOLCHAIN=local GOCACHE=/tmp/go-build-week17 GOMODCACHE=/tmp/go-mod-week17
LINT_ENV := $(GO_ENV) GOLANGCI_LINT_CACHE=/tmp/golangci-lint-cache
SWAG_ENV := GOCACHE=/tmp/go-build-swagger GOMODCACHE=/tmp/go-mod-swagger
DOCKER_ARCH := $(shell docker info --format '{{.Architecture}}' 2>/dev/null | sed 's/aarch64/arm64/;s/x86_64/amd64/')
DOCKER_GOARCH ?= $(if $(DOCKER_ARCH),$(DOCKER_ARCH),arm64)

.PHONY: run build-linux up down logs seed swagger load-test test test-cover fmt lint lint-fix clean

run:
	HTTP_PORT=$${HTTP_PORT:-8152} $(GO_ENV) $(GO) run ./cmd/server

build-linux:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=$(DOCKER_GOARCH) $(GO_ENV) $(GO) build -o bin/booking-service ./cmd/server
	CGO_ENABLED=0 GOOS=linux GOARCH=$(DOCKER_GOARCH) $(GO_ENV) $(GO) build -o bin/notification-service ./cmd/notification

up: build-linux
	$(COMPOSE) up --build

down:
	$(COMPOSE) down -v

logs:
	$(COMPOSE) logs -f bookings-svc-s19 notification

seed:
	DB_URL=$${DB_URL:-postgres://postgres:postgres@localhost:5432/room_booking?sslmode=disable} $(GO_ENV) $(GO) run ./cmd/seed

swagger:
	$(SWAG_ENV) $(GO) run github.com/swaggo/swag/cmd/swag@v1.16.4 init -g cmd/server/main.go -o docs/swagger --parseInternal --outputTypes json,yaml

load-test:
	$(GO_ENV) $(GO) run -tags=loadtest ./cmd/loadtest

test:
	$(GO_ENV) $(GO) test ./...

test-cover:
	$(GO_ENV) $(GO) test -cover ./...

fmt:
	$(GO) fmt ./...

lint:
	$(LINT_ENV) golangci-lint run ./...

lint-fix:
	$(LINT_ENV) golangci-lint run --fix ./...

clean:
	rm -rf bin
	rm -f coverage.* *.out *.test
