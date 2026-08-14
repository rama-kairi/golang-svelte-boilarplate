BINARY_NAME := go-svelte-embedded
FRONTEND_DIR := frontend

.PHONY: frontend-install frontend-check frontend-build build run test vet format format-check verify clean

frontend-install:
	bun install --cwd $(FRONTEND_DIR) --frozen-lockfile

frontend-check:
	bun run --cwd $(FRONTEND_DIR) check

frontend-build:
	bun run --cwd $(FRONTEND_DIR) build

build: frontend-build
	go build -o $(BINARY_NAME) ./cmd/server

run: frontend-build
	go run ./cmd/server

test: frontend-build
	go test ./...

vet: frontend-build
	go vet ./...

format:
	gofmt -w .

format-check:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

verify: frontend-check frontend-build format-check vet test
	go build ./cmd/server

clean:
	rm -rf $(FRONTEND_DIR)/build $(FRONTEND_DIR)/.svelte-kit $(BINARY_NAME)
