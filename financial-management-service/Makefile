.PHONY: run dev build lint fmt tidy

run:
	go run ./cmd/api

dev:
	air

build:
	go build -o bin/api ./cmd/api

lint:
	gofmt -l .
	go vet ./...

fmt:
	gofmt -w .

tidy:
	go mod tidy
