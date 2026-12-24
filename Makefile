.DEFAULT_GOAL := build
.PHONY: fmt vet build run clean

fmt:
		go fmt ./...

vet:fmt
		go vet ./...

build:vet
		go build -o bin/pesa_ledger ./cmd/api

run:build
		./bin/pesa_ledger

clean:
		rm -rf bin/
		go clean