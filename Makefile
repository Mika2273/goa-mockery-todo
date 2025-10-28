# -----------------------------------------
# Makefile for goa-todo project
# -----------------------------------------

# Goツールの設定
export GOTOOLCHAIN := local
export PATH := /usr/local/go/bin:$(PATH)

# =========================================
# Database settings
# =========================================
# パスワード中の "!" は URLエンコードで "%21" にする必要があります。
DB_USER := sa
DB_PASS := YourStrong%21Passw0rd
DB_HOST := 127.0.0.1
DB_PORT := 1435
DB_NAME := todo

DB_URL := sqlserver://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)?database=$(DB_NAME)

# =========================================
# Migration settings
# =========================================
MIGRATIONS_DIR := internal/infrastructure/migrations

# =========================================
# Targets
# =========================================
.PHONY: gen test run mock migrate-up migrate-down migrate-new

gen:
	goa gen example.com/goa-todo/design

test:
	go test ./...

run:
	go run ./cmd/todo

mock:
	mockery --config .mockery.yml

migrate-up:
	migrate -database "$(DB_URL)" -source "file://$(MIGRATIONS_DIR)" up

migrate-down:
	migrate -database "$(DB_URL)" -source "file://$(MIGRATIONS_DIR)" down 1

migrate-new:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-new name=create_users"; exit 1; fi
	@ts=$$(date +%Y%m%d%H%M%S); \
	touch $(MIGRATIONS_DIR)/$${ts}_$(name).up.sql; \
	touch $(MIGRATIONS_DIR)/$${ts}_$(name).down.sql; \
	echo "created: $(MIGRATIONS_DIR)/$${ts}_$(name).up.sql (and .down.sql)"

