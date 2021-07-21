.PHONY: up down logs test fmt

up:
	docker compose up -d --build --wait

down:
	docker compose down

logs:
	docker compose logs -f --tail=100

test:
	docker compose --profile test run --rm --build test

fmt:
	gofmt -w .
