.PHONY: all build run test vet fmt check

all: check build

build:
	go build -o bin/recept.c7.se .

run:
	go run .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

check: vet test
	test -z "$$(gofmt -l *.go)"
