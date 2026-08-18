SERVICE ?= api-gateway

.PHONY: fmt test build run docker-up docker-down proto

fmt:
	go fmt ./...

test:
	go test ./...

build:
	go build ./cmd/...

run:
	go run ./cmd/$(SERVICE)

docker-up:
	docker compose up --build

docker-down:
	docker compose down

proto:
	buf generate
