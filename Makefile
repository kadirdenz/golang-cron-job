MIGRATIONS_DIR=./infrastructure/datasource/migrations
DATABASE_URL=postgres://postgres:postgres@localhost:5432/cronjob_db?sslmode=disable

compose-up:
	docker compose up -d

compose-down:
	docker compose down

compose-logs:
	docker logs golang-cron-app

wire:
	wire ./...

migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database $(DATABASE_URL) up

migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database $(DATABASE_URL) down 1

swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.8.1 init \
	-g docs/meta.go \
	-o docs
