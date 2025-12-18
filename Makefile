.PHONY: help build run test clean download-db update-db proto docker-build docker-up docker-down install-deps

# Переменные
MAXMIND_LICENSE_KEY ?= ""
DB_DIR = ./data
CITY_DB = $(DB_DIR)/GeoLite2-City.mmdb
ASN_DB = $(DB_DIR)/GeoLite2-ASN.mmdb

help:
	@echo "Available commands:"
	@echo "  make install-deps  - Install Go dependencies"
	@echo "  make proto         - Generate gRPC code from proto"
	@echo "  make build         - Build the application"
	@echo "  make run           - Run the application"
	@echo "  make test          - Run tests"
	@echo "  make download-db   - Download MaxMind databases"
	@echo "  make update-db     - Update MaxMind databases"
	@echo "  make docker-build  - Build Docker image"
	@echo "  make docker-up     - Start Docker containers"
	@echo "  make docker-down   - Stop Docker containers"
	@echo "  make clean         - Clean build artifacts"

install-deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

proto:
	@echo "Generating gRPC code..."
	@echo "Note: Make sure you have googleapis cloned or use buf"
	@mkdir -p api/proto/geoip/v1
	@if command -v buf > /dev/null; then \
		echo "Using buf..."; \
		cd api/proto && buf generate; \
	else \
		echo "Using protoc directly..."; \
		echo "Installing googleapis dependency..."; \
		if [ ! -d "third_party/googleapis" ]; then \
			git clone --depth=1 https://github.com/googleapis/googleapis.git third_party/googleapis || true; \
		fi; \
		protoc --go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative \
			--grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
			--grpc-gateway_opt=generate_unbound_methods=true \
			-I=api/proto \
			-I=third_party/googleapis \
			api/proto/geoip.proto || echo "Proto generation failed. Install protoc and plugins."; \
	fi

build: proto
	@echo "Building..."
	@mkdir -p bin
	go build -o bin/server ./cmd/server

run: build
	@echo "Running server..."
	./bin/server

test:
	@echo "Running tests..."
	go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html 2>/dev/null || true

download-db:
	@if [ -z "$(MAXMIND_LICENSE_KEY)" ]; then \
		echo "Error: MAXMIND_LICENSE_KEY is not set"; \
		echo "Get your license key from: https://www.maxmind.com/en/accounts/current/license-key"; \
		echo "Usage: make download-db MAXMIND_LICENSE_KEY=your_key_here"; \
		exit 1; \
	fi
	@echo "Downloading MaxMind databases..."
	@mkdir -p $(DB_DIR)
	@echo "Downloading GeoLite2-City..."
	@curl -L -o /tmp/GeoLite2-City.tar.gz "https://download.maxmind.com/app/geoip_download?edition_id=GeoLite2-City&license_key=$(MAXMIND_LICENSE_KEY)&suffix=tar.gz" && \
		tar -xz -f /tmp/GeoLite2-City.tar.gz -C $(DB_DIR) --strip-components=1 --wildcards "*.mmdb" && \
		mv $(DB_DIR)/GeoLite2-City.mmdb $(CITY_DB) 2>/dev/null || true
	@echo "Downloading GeoLite2-ASN..."
	@curl -L -o /tmp/GeoLite2-ASN.tar.gz "https://download.maxmind.com/app/geoip_download?edition_id=GeoLite2-ASN&license_key=$(MAXMIND_LICENSE_KEY)&suffix=tar.gz" && \
		tar -xz -f /tmp/GeoLite2-ASN.tar.gz -C $(DB_DIR) --strip-components=1 --wildcards "*.mmdb" && \
		mv $(DB_DIR)/GeoLite2-ASN.mmdb $(ASN_DB) 2>/dev/null || true
	@rm -f /tmp/GeoLite2-*.tar.gz
	@echo "Databases downloaded successfully!"

update-db: download-db
	@echo "Databases updated. Restart service to apply changes."

docker-build:
	@echo "Building Docker image..."
	docker-compose build

docker-up:
	@echo "Starting Docker containers..."
	docker-compose up -d

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down

clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

