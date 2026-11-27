.PHONY: test vet build run

test:
	go test -race ./...

vet:
	go vet ./...

build:
	go build ./cmd/api

run:
	go run ./cmd/api
