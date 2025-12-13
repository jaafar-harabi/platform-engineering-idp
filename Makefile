SHELL := /bin/bash

.PHONY: help preflight fmt lint test build docker-build

help:
	@echo "Targets:"
	@echo "  preflight    - fmt + lint + test"
	@echo "  fmt          - format code"
	@echo "  lint         - run linters"
	@echo "  test         - run unit tests"
	@echo "  build        - build binary"
	@echo "  docker-build - build docker image"

preflight: fmt lint test

fmt:
	@cd services/api && gofmt -w .

lint:
	@cd services/api && go vet ./...

test:
	@cd services/api && go test ./...

build:
	@cd services/api && CGO_ENABLED=0 go build -o ../../bin/api ./cmd/api

docker-build:
	@docker build -t platform-idp-api:local -f services/api/Dockerfile services/api
