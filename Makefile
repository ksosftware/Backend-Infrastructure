.PHONY: run build test docker-up docker-down migrate

run:
	go run ./cmd/api

build:
	CGO_ENABLED=0 go build -ldflags="-w -s" -o ./bin/server ./cmd/api

test:
	go test ./... -v -cover

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f api

tidy:
	go mod tidy

lint:
	golangci-lint run ./...
