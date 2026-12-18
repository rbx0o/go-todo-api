include .env
export

migrations-up-all:
	goose up

migrations-up-one:
	goose up-by-one

migrations-down-all:
	goose down

app-build:
	go build \ 
		-o ./bin/exe \
		./cmd/api/main.go

app-run:
	./bin/exe

docker-build:
	docker build -t go-todo-api:latest .

docker-compose-build:
	docker compose build

docker-compose-up:
	docker compose up -d

docker-compose-up-build:
	docker compose up -d