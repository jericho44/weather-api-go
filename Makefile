.PHONY: run dev build docker-up docker-build docker-run test fmt

run:
	go run ./cmd/server

dev:
	AIR_WATCHER_DELAY=1000 air -c .air.toml || go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

fmt:
	gofmt -w .

docker-build:
	docker build -t weather-api:local .

docker-run:
	docker run --rm -p 8080:8080 weather-api:local
