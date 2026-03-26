.PHONY: help proto-gen proto-clean \
       user-service-run user-service-test user-service-lint \
       inventory-service-build inventory-service-run inventory-service-test \
       order-service-build order-service-run order-service-test \
       docker-up docker-down docker-build docker-logs docker-restart \
       integration-test test-all clean \
       k8s-deploy k8s-delete k8s-status

SHELL := /bin/bash
DOCKER_COMPOSE := docker compose

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

# ---------------------------------------------------------------------------
# Protobuf Generation
# ---------------------------------------------------------------------------

proto-gen: proto-gen-python proto-gen-go proto-gen-rust ## Generate all protobuf files

proto-gen-python: ## Generate Python protobuf stubs
	@mkdir -p user-service/app/proto
	cd user-service && .venv/bin/python -m grpc_tools.protoc \
		-I ../proto \
		--python_out=app/proto \
		--grpc_python_out=app/proto \
		--pyi_out=app/proto \
		../proto/user.proto ../proto/inventory.proto
	@touch user-service/app/proto/__init__.py

proto-gen-go: ## Generate Go protobuf stubs
	@mkdir -p order-service/proto/userpb order-service/proto/inventorypb
	protoc -I proto \
		--go_out=order-service/proto --go_opt=paths=source_relative \
		--go-grpc_out=order-service/proto --go-grpc_opt=paths=source_relative \
		proto/user.proto proto/inventory.proto
	@mv -f order-service/proto/user.pb.go order-service/proto/userpb/ 2>/dev/null || true
	@mv -f order-service/proto/user_grpc.pb.go order-service/proto/userpb/ 2>/dev/null || true
	@mv -f order-service/proto/inventory.pb.go order-service/proto/inventorypb/ 2>/dev/null || true
	@mv -f order-service/proto/inventory_grpc.pb.go order-service/proto/inventorypb/ 2>/dev/null || true

proto-gen-rust: ## Generate Rust protobuf stubs (handled by build.rs)
	@echo "Rust protobuf generation is handled by build.rs during cargo build"

proto-clean: ## Remove generated protobuf files
	rm -f user-service/app/proto/*_pb2*.py user-service/app/proto/*_pb2*.pyi
	rm -f order-service/proto/userpb/*.go order-service/proto/inventorypb/*.go

# ---------------------------------------------------------------------------
# User Service (Python / FastAPI)
# ---------------------------------------------------------------------------

user-service-setup: ## Set up user service virtual environment
	cd user-service && python3 -m venv .venv && \
		.venv/bin/pip install -r requirements.txt -q

user-service-run: ## Run user service locally
	cd user-service && .venv/bin/python -m uvicorn app.main:app --reload --port 8001

user-service-test: ## Run user service unit tests
	cd user-service && .venv/bin/python -m pytest tests/ -v --tb=short

user-service-lint: ## Lint user service
	cd user-service && .venv/bin/python -m flake8 app/ tests/ --max-line-length=120 || true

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
	$(DOCKER_COMPOSE) build

docker-up: ## Start all services with Docker Compose
	$(DOCKER_COMPOSE) up -d --build
	@echo ""
	@echo "Waiting for services to become healthy..."
	@sleep 15
	@echo "ShopFlow is running at http://localhost:8000"
	@echo ""
	@echo "  Gateway:    http://localhost:8000"
	@echo "  User API:   http://localhost:8001"
	@echo "  Order API:  http://localhost:8002"
	@echo "  Inventory:  http://localhost:8003"
	@echo "  Envoy Admin: http://localhost:9901"

docker-down: ## Stop all services and remove volumes
	$(DOCKER_COMPOSE) down -v

docker-logs: ## Tail logs for all services
	$(DOCKER_COMPOSE) logs -f

docker-restart: ## Restart all services
	$(DOCKER_COMPOSE) down -v && $(DOCKER_COMPOSE) up -d --build

docker-ps: ## Show running containers
	$(DOCKER_COMPOSE) ps

# ---------------------------------------------------------------------------
# Integration Tests
# ---------------------------------------------------------------------------

integration-test: ## Run integration tests (requires docker-up)
	cd integration-tests && pip install -r requirements.txt -q && \
		python -m pytest test_e2e.py -v --tb=long

# ---------------------------------------------------------------------------
# Kubernetes
# ---------------------------------------------------------------------------

k8s-deploy: ## Deploy to Kubernetes
	kubectl apply -f k8s/base/namespace.yaml
	kubectl apply -f k8s/base/secrets.yaml
	kubectl apply -f k8s/base/user-db.yaml
	kubectl apply -f k8s/base/order-db.yaml
	kubectl apply -f k8s/base/inventory-db.yaml
	@echo "Waiting for databases..."
	kubectl -n shopflow wait --for=condition=ready pod -l app=user-db --timeout=120s
	kubectl -n shopflow wait --for=condition=ready pod -l app=order-db --timeout=120s
	kubectl -n shopflow wait --for=condition=ready pod -l app=inventory-db --timeout=120s
	kubectl apply -f k8s/base/user-service.yaml
	kubectl apply -f k8s/base/inventory-service.yaml
	kubectl apply -f k8s/base/order-service.yaml
	kubectl apply -f k8s/istio/
	@echo "Deployment complete. Run 'make k8s-status' to check."

k8s-delete: ## Remove all Kubernetes resources
	kubectl delete namespace shopflow --ignore-not-found

k8s-status: ## Show Kubernetes pod status
	kubectl -n shopflow get pods,svc,gateway,virtualservice

# ---------------------------------------------------------------------------
# Combined Targets
# ---------------------------------------------------------------------------

test-all: user-service-test inventory-service-test order-service-test ## Run all unit tests

clean: proto-clean ## Clean all build artifacts
	rm -rf user-service/__pycache__ user-service/.pytest_cache user-service/test.db
	rm -rf order-service/bin
	cd inventory-service && cargo clean 2>/dev/null || true
