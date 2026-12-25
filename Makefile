BINARY=bin/veltris-service

.PHONY: dev start build migrate

dev:
	APP_ENV=development go run .

build:
	go build -o $(BINARY) .

start: build
	APP_ENV=production ./$(BINARY)

migrate:
	go run . migrate
