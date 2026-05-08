run:
	go run ./cmd/app

docker-up:
	docker compose up --build

docker-down:
	docker compose down

docker-down-v:
	docker compose down -v

tidy:
	go mod tidy

fmt:
	go fmt ./...

migrate-up:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" up

migrate-down:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" down 1

swagger:
	swag init -g ./cmd/app/main.go -o ./docs
