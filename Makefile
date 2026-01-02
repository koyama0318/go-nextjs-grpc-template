.PHONY: build build-api build-web rebuild api web down clean clean-all lint proto migrate

build:
	@echo "🚀 Building Docker images..."
	@docker compose build
	@echo "✨ Build completed"

build-api:
	@docker compose build api
	@echo "✨ API service build completed"

build-web:
	@docker compose build web
	@echo "✨ Web service build completed"

rebuild: clean-all build

api:
	@echo "🚚 Starting API service..."
	@docker compose up -d api
	@echo "🚚 API service started at http://localhost:50051"
	@echo ""
	@echo "💡 Tip: If you haven't run migrations yet, stop services and run: make migrate"
	@echo ""
	@docker compose logs -f api

web:
	@echo "🌐 Starting Web service..."
	@docker compose up -d web
	@docker compose logs -f web
	@echo "🌐 Web service started at http://localhost:3000"

down:
	@echo "🛑 Stopping docker containers..."
	@docker compose down

clean:
	@echo "🧹 Cleaning docker containers, networks, and volumes..."
	@docker compose down -v --remove-orphans
	@echo "✨ Cleanup done"

clean-all:
	@echo "🔥 Removing all docker resources (containers, networks, volumes, images)..."
	@docker compose down -v --rmi all --remove-orphans
	@echo "✨ Complete cleanup done"

lint:
	@make -C api lint
	@make -C web lint
	
proto:
	@echo "🔄 Generating protocol buffers..."
	cd proto && buf generate
	@echo "✨ Protocol buffers generated"

migrate:
	@echo "🔄 Running migrations..."
	@command -v migrate >/dev/null 2>&1 || { echo "❌ Error: 'migrate' is not installed. Install it with: brew install golang-migrate"; exit 1; }
	@echo "📦 Starting PostgreSQL..."
	@docker compose up -d db
	@echo "⏳ Waiting for PostgreSQL to be ready..."
	@sleep 3
	@docker compose exec -T db psql -U postgres -d sorosoro -c '\q' 2>/dev/null || { echo "❌ Database connection failed"; exit 1; }
	@echo "🔄 Applying migrations..."
	@migrate -path=./api/migrations -database "postgresql://postgres:postgres@localhost:5432/sorosoro?sslmode=disable" up
	@echo "✨ Migrations completed"
	@echo "🛑 Stopping PostgreSQL container (volume preserved)..."
	@docker compose stop db
	@echo "💾 Database volume is ready. You can now start services with: make api"
