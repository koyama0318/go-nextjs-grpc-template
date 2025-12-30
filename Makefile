.PHONY: build build-api build-web dev dev-api dev-web lint proto clean setup

build:
	@make -C api build
	@make -C web build

build-api:
	@make -C api build

build-web:
	@make -C web build

dev:
	@make -C api dev
	@make -C web dev

dev-api:
	@make -C api dev

dev-web:
	@make -C web dev

lint:
	@make -C api lint
	@make -C web lint

proto:
	@echo "🔄 Generating protocol buffers..."
	buf generate --template proto/buf.gen.yaml proto
	@echo "✨ Protocol buffers generated"

clean:
	@make -C api clean
	@make -C web clean

setup: clean
	@brew install buf
	@cd web && bun install
	@make proto
	@make -C api build
	@make -C web build
