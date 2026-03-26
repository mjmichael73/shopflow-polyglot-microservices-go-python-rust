.PHONY: help proto-gen proto-clean \
       user-service-run user-service-test \
       inventory-service-run inventory-service-test \
       order-service-run order-service-test \
       docker-up docker-down docker-build docker-logs \
       integration-test test-all clean

SHELL := /bin/bash

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

# ---------------------------------------------------------------------------
# Protobuf Generation
# ---------------------------------------------------------------------------

proto-gen: proto-gen-python proto-gen-go proto-gen-rust ## Generate all protobuf files

proto-gen-python: ## Generate Python protobuf stubs
	python3 -m grpc_tools.protoc \
		-I proto \
		--python_out=user-service/app/proto \
		--grpc_python_out=user-service/app/proto \
		--pyi_out=user-service/app/proto \
		proto/user.proto proto/inventory.proto
	@touch user-service/app/proto/__init__.py

proto-gen-go: ## Generate Go protobuf stubs
	protoc -I proto \
		--go_out=order-service/proto --go_opt=paths=source_relative \
		--go-grpc_out=order-service/proto --go-grpc_opt=paths=source_relative \
		proto/user.proto proto/inventory.proto

proto-gen-rust: ## Generate Rust protobuf stubs (handled by tonic-build)
	@echo "Rust protobuf generation is handled by build.rs in inventory-service"

proto-clean: ## Remove generated protobuf files
	rm -f user-service/app/proto/*_pb2*.py user-service/app/proto/*_pb2*.pyi
	rm -f order-service/proto/userpb/*.go order-service/proto/inventorypb/*.go

# ---------------------------------------------------------------------------
# User Service (Python / FastAPI)
# ---------------------------------------------------------------------------

user-service-run: ## Run user service locally
	cd user-service && python3 -m uvicorn app.main:app --reload --port 8001

user-service-test: ## Run user service unit tests
	cd user-service && python3 -m pytest tests/ -v --tb=short

user-service-lint: ## Lint user service
	cd user-service && python3 -m flake8 app/ tests/ --max-line-length=120

# ---------------------------------------------------------------------------
# Inventory Service (Rust)
# ---------------------------------------------------------------------------

inventory-service-build: ## Build inventory service
	cd inventory-service && cargo build

inventory-service-run: ## Run inventory service locally
	cd inventory-service && cargo run

inventory-service-test: ## Run inventory service unit tests
	cd inventory-service && cargo test -- --nocapture

# ---------------------------------------------------------------------------
# Order Service (Go)
# ---------------------------------------------------------------------------

order-service-build: ## Build order service
	cd order-service && go build -o bin/server ./cmd/server

order-service-run: ## Run order service locally
	cd order-service && go run ./cmd/server

order-service-test: ## Run order service unit tests
	cd order-service && go test ./... -v -count=1

# ---------------------------------------------------------------------------
# Docker Compose
# ---------------------------------------------------------------------------

docker-build: ## Build all Docker images
	docker compose build

docker-up: ## Start all services with Docker Compose
	docker compose up -d --build
	@echo "Waiting for services to be healthy..."
	@sleep 10
	@echo "ShopFlow is running at http://localhost:8000"

docker-down: ## Stop all services
	docker compose down -v

docker-logs: ## Tail logs for all services
	docker compose logs -f

docker-restart: ## Restart all services
	docker compose down -v && docker compose up -d --build

# ---------------------------------------------------------------------------
# Integration Tests
# ---------------------------------------------------------------------------

integration-test: ## Run integration tests (requires docker-up)
	cd integration-tests && python3 -m pytest test_e2e.py -v --tb=long

# ---------------------------------------------------------------------------
# Combined Targets
# ---------------------------------------------------------------------------

test-all: user-service-test inventory-service-test order-service-test ## Run all unit tests

clean: proto-clean ## Clean all build artifacts
	rm -rf user-service/__pycache__ user-service/.pytest_cache
	rm -rf order-service/bin
	cd inventory-service && cargo clean 2>/dev/null || true
