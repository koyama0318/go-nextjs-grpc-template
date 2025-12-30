.PHONY: build clean

build: clean
	go build -o ./bin/api ./cmd/server/main.go

clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf ./bin
	@echo "✨ Clean completed"

protogen:
	@echo "🔄 Generating protocol buffers..."
	cd .. && buf generate --template proto/buf.gen.yaml proto
	@echo "✨ Protocol buffers generated"
