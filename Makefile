KID ?= 2026-12-key1
COMPOSE_DEV = docker compose -f docker-compose.yml -f docker-compose.dev.yml

.PHONY: run build test vet tidy keys up up-dev down logs

run:
	go run ./cmd

build:
	go build -o bin/auth-service ./cmd

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy


keys:
	mkdir -p secrets/jwt
	openssl genpkey -algorithm ED25519 -out secrets/jwt/$(KID).pem
	@echo "created secrets/jwt/$(KID).pem"

up:
	docker compose up -d --build

# БД и сервис открыты на 127.0.0.1 для локальной отладки
up-dev:
	$(COMPOSE_DEV) up -d --build

down:
	docker compose down

logs:
	docker compose logs -f auth-service
