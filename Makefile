.PHONY: build web web-dev test

web:
	yarn --cwd web install --frozen-lockfile
	yarn --cwd web build

build: web
	go build -o build/gwiki ./cmd/gwiki

test:
	go test ./...
