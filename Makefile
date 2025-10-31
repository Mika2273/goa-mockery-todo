# -----------------------------------------
# Makefile for goa-todo project (multi-DB)
# -----------------------------------------

export GOTOOLCHAIN := local
export PATH := /usr/local/go/bin:$(PATH)

# =========================================
# Choose database: mssql or postgres (default)
# Usage: make migrate-up db=postgres
# =========================================
DB ?= postgres

# ---------- DB Profiles ----------
ifeq ($(DB),mssql)
  DB_USER := sa
  # "!" must be URL-encoded as %21 for URLs
  DB_PASS := YourStrong%21Passw0rd
  DB_HOST := 127.0.0.1
  DB_PORT := 1435
  DB_NAME := todo
  DB_URL  := sqlserver://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)?database=$(DB_NAME)
  MIGRATIONS_DIR := internal/infrastructure/migrations/mssql
endif

ifeq ($(DB),postgres)
  DB_USER := appuser
  # If your password contains "!", also encode it as %21 (or set via env var)
  DB_PASS := YourStrong%21Passw0rd
  DB_HOST := 127.0.0.1
  DB_PORT := 5435
  DB_NAME := appdb
  DB_SSLMODE ?= disable
  DB_URL  := postgres://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)
  MIGRATIONS_DIR := internal/infrastructure/migrations/postgres
endif

# Guard: error if DB is not recognized
ifeq ($(filter $(DB),mssql postgres),)
  $(error Unsupported DB="$(DB)". Use db=mssql or db=postgres)
endif

# =========================================
# Targets
# =========================================
.PHONY: gen test run mock migrate-up migrate-down migrate-new print-db

gen:
	goa gen example.com/goa-todo/design

test:
	go test ./...

run:
	go run ./cmd/todo

mock:
	mockery --config .mockery.yml

print-db:
	@echo "DB=$(DB)"
	@echo "DB_URL=$(DB_URL)"
	@echo "MIGRATIONS_DIR=$(MIGRATIONS_DIR)"

migrate-up:
	migrate -database "$(DB_URL)" -source "file://$(MIGRATIONS_DIR)" up

migrate-down:
	migrate -database "$(DB_URL)" -source "file://$(MIGRATIONS_DIR)" down 1

migrate-new:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-new name=create_users [db=mssql|postgres]"; exit 1; fi
	@mkdir -p $(MIGRATIONS_DIR)
	@ts=$$(date +%Y%m%d%H%M%S); \
	touch $(MIGRATIONS_DIR)/$${ts}_$(name).up.sql; \
	touch $(MIGRATIONS_DIR)/$${ts}_$(name).down.sql; \
	echo "created: $(MIGRATIONS_DIR)/$${ts}_$(name).up.sql (and .down.sql)"
