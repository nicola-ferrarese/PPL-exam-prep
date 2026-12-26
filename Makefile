# The container writes to ./data as the user who runs make.
export APP_UID := $(shell id -u)
export APP_GID := $(shell id -g)

.PHONY: help run import test check fmt build up import-docker admin backup down logs docs

help: ## show this list
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | sed -E 's/:.*## /\t/' | expand -t 16

run: ## start the server with Go, on http://localhost:8080
	ADDR=127.0.0.1:8080 LOG_LEVEL=debug COOKIE_SECURE=false go run ./cmd/pplexam serve

import: ## load content/ into the database with Go
	go run ./cmd/pplexam import

test: ## run the tests
	go test -race ./...

check: ## run everything that must pass before a commit
	@test -z "$$(gofmt -l .)" || { echo "run 'make fmt'; unformatted files:"; gofmt -l .; exit 1; }
	go vet ./...
	go test -race ./...
	go run ./cmd/pplexam import --dry-run

fmt: ## format the code
	gofmt -w .

build: ## build bin/pplexam
	CGO_ENABLED=0 go build -o bin/pplexam ./cmd/pplexam

up: ## build and start the app in Docker
	mkdir -p data # Docker would create it owned by root
	docker compose up -d --build --wait

import-docker: ## load content/ into the running container
	docker compose exec pplexam /pplexam import

admin: ## create an admin in the running container: make admin NAME=nico
	docker compose exec pplexam /pplexam user create --admin --username "$(NAME)"

backup: ## copy the running app's database to data/backups, keeping the newest 30
	docker compose exec pplexam /pplexam backup --keep 30

down: ## stop everything; the data stays in ./data
	docker compose --profile docs down

logs: ## follow the container's log
	docker compose logs -f

docs: ## build the documentation and serve it on http://localhost:8090
	docker compose up -d --build --wait docs
