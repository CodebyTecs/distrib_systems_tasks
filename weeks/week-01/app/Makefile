APP_NAME=products-service
CMD_PATH=./cmd/products-service

build:
	go build -o bin/$(APP_NAME) $(CMD_PATH)

run:
	go run $(CMD_PATH)

test:
	make test WEEK=01

lint:
	golangci-lint run ./...