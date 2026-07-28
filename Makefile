.PHONY: dev-api dev-web test test-e2e build-web build-go build verify clean

dev-api:
	go run ./cmd/server

dev-web:
	cd web && npm run dev

test:
	go test ./...

test-e2e: build-web
	cd web && npm run test:e2e

build-web:
	cd web && npm run build

build-go:
	go build -o bin/waferline ./cmd/server

build: build-web build-go

verify: test test-e2e build-go

clean:
	go clean
