.PHONY: run down logs fmt api-test

run:
	docker compose up --build -d --wait

down:
	docker compose down

logs:
	docker compose logs -f gateway orders payments

fmt:
	go fmt ./...

vet:
	go vet ./...

api-test:
	postman collection run postman/VyshMarket.postman_collection.json --delay-request 1000