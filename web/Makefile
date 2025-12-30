.PHONY: build dev lint clean

build:
	bun run build

dev:
	bun run dev

lint:
	bun run format

clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf .next
	rm -rf node_modules
	rm -rf bun.lock
	@echo "✨ Clean completed"
