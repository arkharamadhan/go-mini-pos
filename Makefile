.PHONY: docker-up docker-down run build tidy

BINARY_NAME=go-mini-pos

docker-up:
	docker compose up -d

docker-down:
	docker compose down

run:
	go run . server

build:
	go build -o bin/$(BINARY_NAME) .

tidy:
	go mod tidy