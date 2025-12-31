.PHONY: build dev lint clean migrate-up migrate-down migrate-create

build:
	go build -o ./bin/api ./cmd/server

dev:
	go run ./cmd/server

lint:
	go vet ./...
	go fmt ./...

clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf ./bin
	@echo "✨ Clean completed"

migrate-up:
	@echo "🔄 Applying migrations (up)..."
	@command -v migrate >/dev/null 2>&1 || { echo "❌ Error: 'migrate' is not installed. Install it with: brew install golang-migrate"; exit 1; }
	@echo "   This will update the database to the latest schema"
	@migrate -path=./migrations -database "postgresql://postgres:postgres@localhost:5432/sorosoro?sslmode=disable" up
	@echo "✨ Migrations completed"

migrate-down:
	@echo "⏪ Rolling back last migration (down)..."
	@command -v migrate >/dev/null 2>&1 || { echo "❌ Error: 'migrate' is not installed. Install it with: brew install golang-migrate"; exit 1; }
	@echo "   This will undo the most recent migration"
	@migrate -path=./migrations -database "postgresql://postgres:postgres@localhost:5432/sorosoro?sslmode=disable" down 1
	@echo "✨ Rollback completed"

migrate-create:
	@echo "📝 Creating new migration files..."
	@command -v migrate >/dev/null 2>&1 || { echo "❌ Error: 'migrate' is not installed. Install it with: brew install golang-migrate"; exit 1; }
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir ./migrations -seq $$name
	@echo "✨ Migration files created in ./migrations/"
