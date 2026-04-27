.PHONY: run build test up down

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./... -count=1 -v

up:
	docker compose up -d --build

down:
	docker compose down -v
