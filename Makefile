SHELL := /bin/bash
export GOTOOLCHAIN := local
export PATH := /usr/local/go/bin:$(PATH)

gen:
	goa gen example.com/goa-todo/design

test:
	go test ./...

run:
	go run ./cmd/todo

