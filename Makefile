.PHONY: run test check fmt build up down logs

run: ## start the server on http://localhost:8080
	ADDR=127.0.0.1:8080 LOG_LEVEL=debug go run ./cmd/pplexam serve

test:
	go test -race ./...

check: ## everything that must pass before a commit
	@test -z "$$(gofmt -l .)" || { echo "run 'make fmt'; unformatted files:"; gofmt -l .; exit 1; }
	go vet ./...
	go test -race ./...

fmt:
	gofmt -w .

build:
	CGO_ENABLED=0 go build -o bin/pplexam ./cmd/pplexam

up: ## build and start the app in Docker
	docker compose up -d --build --wait

down:
	docker compose down

logs:
	docker compose logs -f
