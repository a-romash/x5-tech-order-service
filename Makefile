.PHONY: run build test integration race cover fmt vet lint check local dev down migrate rollback generate swagger proto sql mocks

LOCAL = docker compose -f docker-compose.local.yaml
DEV = docker compose -f docker-compose.dev.yaml
export PATH := $(PATH):$(HOME)/go/bin

run:
	go run ./cmd/main

build:
	go build ./...

test:
	go test ./...

integration:
	go test -tags=integration -count=1 -v ./internal/repo/postgres

race:
	go test -race ./...

cover:
	go test ./internal/service ./internal/worker -coverprofile=coverage.out
	go tool cover -func=coverage.out

fmt:
	gofmt -w cmd internal

vet:
	go vet ./...

lint:
	golangci-lint run --fix=false ./...

check: vet test build

local:
	$(LOCAL) up -d --wait postgres
	$(LOCAL) run --rm --build migrate up

dev:
	$(DEV) up --build -d

down:
	$(DEV) down

migrate:
	$(LOCAL) run --rm --build migrate up

rollback:
	$(LOCAL) run --rm --build migrate down

generate: sql proto mocks swagger

sql:
	sqlc generate

proto:
	protoc -I api/proto --go_out=. --go_opt=module=example.com/order-service \
		--go-grpc_out=. --go-grpc_opt=module=example.com/order-service api/proto/order/v1/order.proto

mocks:
	mockery

swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.16.4 init -d cmd/main,internal/transport/rest -g main.go -o api/swagger
