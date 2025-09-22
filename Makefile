.PHONY: up down test lint build

up:
	docker-compose up --build

down:
	docker-compose down -v

test:
	go test ./... -v

lint:
	@echo "Lint placeholder (configure golangci-lint if desejado)"

build:
	go build ./...
