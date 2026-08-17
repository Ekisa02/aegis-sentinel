.PHONY: run test lint build docker
run:
	go run ./cmd/server

test:
	go test ./...

build:
	go build -o bin/aegis ./cmd/server

docker:
	docker build -t aegis-sentinel:latest .
