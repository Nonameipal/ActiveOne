KID ?= 2026-12-key1

run:
	go run ./cmd/main.go

test:
	go test -v -count=1 ./...

build:
	go build -o app.exe ./cmd/main.go

keys:
	mkdir -p secrets/jwt
	openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out secrets/jwt/$(KID).pem

docker-build:
	docker compose up -d --build

docker-dev:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build

swagger:
	swag init -g internal/app/app.go -o docs --parseInternal