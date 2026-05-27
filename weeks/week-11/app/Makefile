APP_NAME=shipments-service
CMD_PATH=./cmd/shipments-service

build:
	go build -o bin/$(APP_NAME) $(CMD_PATH)

run:
	go run $(CMD_PATH)

docker-build:
	docker build -t $(APP_NAME) .

docker-up:
	docker compose -f ../docker-compose.yml up --build

docker-down:
	docker compose -f ../docker-compose.yml down -v
