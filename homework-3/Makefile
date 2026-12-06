.PHONY: run up down build logs vet fmt api-test

run: up

up:
	docker compose up --build

down:
	docker compose down

build:
	docker compose build

logs:
	docker compose logs -f

vet:
	go vet ./...

fmt:
	gofmt -w .

api-test:
	postman collection run postman/VyshBuild.postman_collection.json