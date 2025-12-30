.PHONY: build dev lint clean

build: clean
	go build -o ./bin/api ./cmd/server/main.go

dev:
	go run ./cmd/server/main.go

lint:
	go vet ./...
	go fmt ./...

clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf ./bin
	@echo "✨ Clean completed"
