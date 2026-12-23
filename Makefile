.PHONY: run test vet fmt

run:
	go run ./cmd/api

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...
