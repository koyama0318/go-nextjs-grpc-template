.PHONY: api web down lint proto clean setup

api:
	@docker compose up -d --build api
	@docker compose logs -f api

web:
	@docker compose up -d --build web
	@docker compose logs -f web

down:
	@docker compose down

lint:
	@make -C api lint
	@make -C web lint
	
proto:
	@echo "🔄 Generating protocol buffers..."
	buf generate --template proto/buf.gen.yaml proto
	@echo "✨ Protocol buffers generated"

clean:
	@echo "🛑 Stopping and removing docker containers, networks, and anonymous volumes..."
	@docker compose down -v --remove-orphans
	@echo "✨ Docker reset completed"
