.PHONY: run import test check fmt build up import-docker down logs

run: ## start the server on http://localhost:8080
	ADDR=127.0.0.1:8080 LOG_LEVEL=debug go run ./cmd/pplexam serve

import: ## load content/ into the local database
	go run ./cmd/pplexam import

test:
	go test -race ./...

check: ## everything that must pass before a commit
	@test -z "$$(gofmt -l .)" || { echo "run 'make fmt'; unformatted files:"; gofmt -l .; exit 1; }
	go vet ./...
	go test -race ./...
	go run ./cmd/pplexam import --dry-run

fmt:
	gofmt -w .

build:
	CGO_ENABLED=0 go build -o bin/pplexam ./cmd/pplexam

up: ## build and start the app in Docker
	mkdir -p data # Docker would create it owned by root
	docker compose up -d --build --wait

import-docker: ## load content/ into the running container's database
	docker compose exec pplexam /pplexam import

down:
	docker compose down

logs:
	docker compose logs -f
