# ShopFlow

A production-ready polyglot microservices e-commerce platform built with Python, Go, and Rust. Services communicate over gRPC internally and expose REST APIs externally through an Envoy API gateway (local) or Istio service mesh (production).

---

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Services](#services)
- [Inter-Service Communication](#inter-service-communication)
- [Infrastructure](#infrastructure)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Running Locally with Docker Compose](#running-locally-with-docker-compose)
- [Running Services Individually](#running-services-individually)
- [Environment Configuration](#environment-configuration)
- [Testing](#testing)
- [API Reference](#api-reference)
- [Protobuf Contracts](#protobuf-contracts)
- [Production Deployment (Kubernetes + Istio)](#production-deployment-kubernetes--istio)
- [Project Structure](#project-structure)
- [Makefile Reference](#makefile-reference)
- [Troubleshooting](#troubleshooting)
- [License](#license)

---

## Architecture Overview

```
                         Client (Browser / CLI / Mobile)
                                    |
                                    v
                    +-------------------------------+
                    |        Envoy Gateway          |
                    |     http://localhost:8000      |
                    |   /api/v1/users    -> :8001    |
                    |   /api/v1/orders   -> :8002    |
                    |   /api/v1/products -> :8003    |
                    +-------------------------------+
                                    |
                 +------------------+------------------+
                 |                  |                   |
                 v                  v                   v
       +-----------------+ +-----------------+ +-------------------+
       |  User Service   | |  Order Service  | | Inventory Service |
       |  Python/FastAPI | |  Go / net/http  | | Rust / Actix-web  |
       |  REST  :8001    | |  REST  :8002    | | REST  :8003       |
       |  gRPC  :50051   | |                 | | gRPC  :50052      |
       +---------+-------+ +--------+--------+ +---------+---------+
                 |          |  gRPC  |  gRPC  |           |
                 |          |<-------+------->|           |
                 |                  |                     |
        +--------v------+  +-------v-------+  +----------v--------+
        |  PostgreSQL   |  |  PostgreSQL   |  |    PostgreSQL     |
        |   userdb      |  |   orderdb     |  |   inventorydb     |
        |   :5433       |  |   :5434       |  |   :5435           |
        +---------------+  +---------------+  +-------------------+
```

The Order Service acts as the orchestrator. When a user places an order, it:

1. Validates the JWT by calling **User Service** over gRPC (`ValidateToken`)
2. Fetches product details from **Inventory Service** over gRPC (`GetProduct`)
3. Checks stock availability over gRPC (`CheckStock`)
4. Persists the order in its own database
5. Decrements stock over gRPC (`UpdateStock`)

External clients never call gRPC directly -- all public traffic enters through the REST gateway.

---

## Services

| Service            | Language       | Framework       | REST Port | gRPC Port | Database       | Responsibility                              |
|--------------------|----------------|-----------------|-----------|-----------|----------------|---------------------------------------------|
| **User Service**   | Python 3.12    | FastAPI          | 8001      | 50051     | PostgreSQL 16  | Registration, login, JWT auth, token validation |
| **Order Service**  | Go 1.23        | net/http (stdlib)| 8002      | --        | PostgreSQL 16  | Order placement, gRPC orchestration          |
| **Inventory Service** | Rust 1.88   | Actix-web + Tonic| 8003      | 50052     | PostgreSQL 16  | Product catalog, stock management            |

### User Service (Python)

- JWT-based authentication with bcrypt password hashing
- Async database access via SQLAlchemy 2.0 + asyncpg
- gRPC server (`ValidateToken`, `GetUser`) for internal service-to-service calls
- Both the REST API and gRPC server run in the same process (gRPC on a background thread)

### Order Service (Go)

- Standard library HTTP server with Go 1.22+ method-based routing
- gRPC client that connects to both User Service and Inventory Service
- Interface-based dependency injection (`ServiceClients` interface) for testability
- godotenv for `.env` file loading

### Inventory Service (Rust)

- Actix-web for the REST API, Tonic for the gRPC server
- SQLx for async, compile-time-verifiable PostgreSQL queries
- tonic-build generates protobuf code at compile time via `build.rs`
- Both REST and gRPC share the same database connection pool on separate Tokio tasks

---

## Inter-Service Communication

All inter-service calls use **gRPC** with Protocol Buffer contracts defined in the `proto/` directory.

**`proto/user.proto`** -- consumed by Order Service

| RPC             | Purpose                          |
|-----------------|----------------------------------|
| `ValidateToken` | Verify a JWT and return user info |
| `GetUser`       | Retrieve user details by ID       |

**`proto/inventory.proto`** -- consumed by Order Service

| RPC           | Purpose                                        |
|---------------|------------------------------------------------|
| `GetProduct`  | Fetch product details (name, price, stock)      |
| `CheckStock`  | Check if requested quantity is available         |
| `UpdateStock` | Increment or decrement stock (negative to decrement) |

Protobuf stubs are generated per-language:

- **Python**: `grpc_tools.protoc` (run manually or via `make proto-gen-python`)
- **Go**: `protoc-gen-go` + `protoc-gen-go-grpc` (run via `make proto-gen-go`)
- **Rust**: `tonic-build` in `build.rs` (runs automatically during `cargo build`)

---

## Infrastructure

### Local Development -- Docker Compose + Envoy

| Component          | Image / Build           | Ports         |
|--------------------|-------------------------|---------------|
| user-db            | postgres:16-alpine      | 5433:5432     |
| order-db           | postgres:16-alpine      | 5434:5432     |
| inventory-db       | postgres:16-alpine      | 5435:5432     |
| user-service       | Built from Dockerfile   | 8001, 50051   |
| inventory-service  | Built from Dockerfile   | 8003, 50052   |
| order-service      | Built from Dockerfile   | 8002          |
| envoy              | envoyproxy/envoy:v1.31  | 8000, 9901    |

Envoy routes by URL prefix:

- `/api/v1/users/*` to user-service:8001
- `/api/v1/orders/*` to order-service:8002
- `/api/v1/products/*` to inventory-service:8003
- `/health/{service}` to the respective service `/health` endpoint

Health checks ensure services start in the correct order: databases first, then application services, then the gateway.

### Production -- Kubernetes + Istio

- Kubernetes Deployments with 2 replicas per service
- StatefulSets with PersistentVolumeClaims for each PostgreSQL instance
- Istio sidecar injection for automatic mTLS between all pods
- Istio Gateway + VirtualService replaces Envoy with production-grade routing, retries, and timeouts
- DestinationRules with circuit breaking (3 consecutive 5xx errors ejects a pod for 30s)
- Strict mTLS via PeerAuthentication

---

## Prerequisites

### For Docker Compose (recommended)

- [Docker](https://docs.docker.com/get-docker/) 20.10+
- [Docker Compose](https://docs.docker.com/compose/install/) v2+

### For local development without Docker

- Python 3.11+ with pip
- Go 1.25+
- Rust 1.88+ with cargo
- `protoc` (Protocol Buffer compiler)
- PostgreSQL 16 (three instances or databases)

### For Kubernetes deployment

- `kubectl` configured for your cluster
- Istio installed (`istioctl install --set profile=demo`)

---

## Quick Start

The fastest way to get ShopFlow running:

```bash
git clone <repository-url> shopflow
cd shopflow

# Copy environment template
cp .env.example .env

# Build and start everything (databases, services, gateway)
make docker-up

# Verify all services are healthy
curl http://localhost:8000/health/user
curl http://localhost:8000/health/order
curl http://localhost:8000/health/inventory

# Run the full test suite
make integration-test

# When done, tear everything down
make docker-down
```

---

## Running Locally with Docker Compose

### Start the stack

```bash
make docker-up
```

This builds all three service images, starts three PostgreSQL databases, waits for health checks, and launches the Envoy gateway. After roughly 30 seconds, the following endpoints are available:

| Endpoint                    | URL                         |
|-----------------------------|-----------------------------|
| Gateway (single entry point)| http://localhost:8000       |
| User Service (direct)       | http://localhost:8001       |
| Order Service (direct)      | http://localhost:8002       |
| Inventory Service (direct)  | http://localhost:8003       |
| Envoy Admin Dashboard       | http://localhost:9901       |

### View logs

```bash
# All services
make docker-logs

# Single service
docker compose logs -f user-service
```

### Restart

```bash
make docker-restart
```

### Stop and clean up

```bash
make docker-down
```

This stops all containers and removes the database volumes.

---

## Running Services Individually

For development on a single service, you can run it outside Docker while the databases run in Docker.

### Start only the databases

```bash
docker compose up -d user-db order-db inventory-db
```

### User Service

```bash
cd user-service
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt

# Generate protobuf stubs
python -m grpc_tools.protoc -I ../proto \
  --python_out=app/proto --grpc_python_out=app/proto --pyi_out=app/proto \
  ../proto/user.proto ../proto/inventory.proto

cp .env.example .env
# Edit .env: set DATABASE_URL=postgresql+asyncpg://shopflow:shopflow_secret@localhost:5433/userdb

python -m uvicorn app.main:app --reload --port 8001
```

### Inventory Service

```bash
cd inventory-service
cp .env.example .env
# Edit .env: set DATABASE_URL=postgres://shopflow:shopflow_secret@localhost:5435/inventorydb

cargo run
```

### Order Service

```bash
cd order-service
cp .env.example .env
# Edit .env: adjust DATABASE_URL, USER_GRPC_ADDR, INVENTORY_GRPC_ADDR as needed

go run ./cmd/server
```

---

## Environment Configuration

Each service reads its configuration from environment variables, with fallback defaults suitable for Docker Compose. A `.env.example` file at the project root and within each service documents every available variable.

```bash
cp .env.example .env
```

### Root-level variables

| Variable               | Default                    | Description                    |
|------------------------|----------------------------|--------------------------------|
| `USER_DB_HOST`         | `localhost`                | User database host              |
| `USER_DB_PORT`         | `5433`                     | User database port              |
| `ORDER_DB_HOST`        | `localhost`                | Order database host             |
| `ORDER_DB_PORT`        | `5434`                     | Order database port             |
| `INVENTORY_DB_HOST`    | `localhost`                | Inventory database host         |
| `INVENTORY_DB_PORT`    | `5435`                     | Inventory database port         |
| `JWT_SECRET`           | (change in production)     | Shared JWT signing secret       |
| `JWT_ALGORITHM`        | `HS256`                    | JWT algorithm                   |
| `JWT_EXPIRATION_MINUTES`| `30`                      | Token expiry in minutes         |
| `GATEWAY_PORT`         | `8000`                     | Envoy gateway port              |
| `USER_GRPC_ADDR`       | `user-service:50051`       | User gRPC endpoint              |
| `INVENTORY_GRPC_ADDR`  | `inventory-service:50052`  | Inventory gRPC endpoint         |

---

## Testing

### Unit Tests

Each service has its own unit test suite that runs without any external dependencies.

```bash
# Run all unit tests across all services
make test-all

# Or run them individually:
make user-service-test       # 13 tests (Python / pytest)
make inventory-service-test  # 5 tests  (Rust / cargo test)
make order-service-test      # 9 tests  (Go / go test)
```

**User Service tests** (`user-service/tests/test_api.py`):
Uses an in-memory SQLite database and HTTPX async test client. Covers registration, duplicate detection, login, JWT validation, protected endpoints, password hashing, and token encoding/decoding.

**Inventory Service tests** (`inventory-service/src/main.rs` `#[cfg(test)]`):
Embedded Rust tests covering the health endpoint, request deserialization, product serialization, and configuration defaults.

**Order Service tests** (`order-service/internal/handlers/order_test.go`):
Uses `httptest` and a `MockGRPCClients` implementation to test all handler paths without network calls. Covers authentication, input validation, stock checks, and model serialization.

### Integration Tests

End-to-end tests that run against the full Docker Compose stack, exercising the real gRPC calls between services.

```bash
# Start the stack first
make docker-up

# Run integration tests
make integration-test
```

The integration test suite (`integration-tests/test_e2e.py`) runs 16 tests across four test classes:

| Test Class                  | Tests | What it verifies                                                    |
|-----------------------------|-------|---------------------------------------------------------------------|
| `TestHealthChecks`          | 3     | All services reachable through the gateway                          |
| `TestUserRegistrationAndAuth`| 6    | Register, duplicate rejection, login, wrong password, protected access |
| `TestInventoryManagement`   | 4     | Product CRUD, listing, 404 handling                                 |
| `TestOrderFlow`             | 5     | Order placement (triggers gRPC), stock decrement verification, auth  |

The test flow:
1. Register a user through the gateway
2. Login and obtain a JWT
3. Create a product in the inventory
4. Place an order (Order Service calls User + Inventory over gRPC)
5. Verify the order was persisted
6. Verify the stock was decremented

---

## API Reference

All endpoints are accessible through the Envoy gateway at `http://localhost:8000`.

### User Service -- `/api/v1/users`

| Method | Endpoint                   | Auth     | Description              | Request Body                                      |
|--------|----------------------------|----------|--------------------------|---------------------------------------------------|
| POST   | `/api/v1/users/register`   | None     | Register a new user       | `{"username": "...", "email": "...", "password": "..."}` |
| POST   | `/api/v1/users/login`      | None     | Login, receive JWT        | `{"email": "...", "password": "..."}`             |
| GET    | `/api/v1/users/me`         | Bearer   | Get current user profile  | --                                                |

### Inventory Service -- `/api/v1/products`

| Method | Endpoint                        | Auth     | Description                | Request Body                                                |
|--------|---------------------------------|----------|----------------------------|-------------------------------------------------------------|
| POST   | `/api/v1/products`              | None     | Create a product            | `{"name": "...", "description": "...", "price": 9.99, "stock": 100}` |
| GET    | `/api/v1/products`              | None     | List all products           | --                                                          |
| GET    | `/api/v1/products/{id}`         | None     | Get product by ID           | --                                                          |
| PUT    | `/api/v1/products/{id}/stock`   | None     | Update stock level          | `{"quantity_change": -5}`                                   |

### Order Service -- `/api/v1/orders`

| Method | Endpoint                   | Auth     | Description                       | Request Body                          |
|--------|----------------------------|----------|-----------------------------------|---------------------------------------|
| POST   | `/api/v1/orders`           | Bearer   | Place an order (triggers gRPC)    | `{"product_id": 1, "quantity": 3}`    |
| GET    | `/api/v1/orders`           | Bearer   | List orders for current user      | --                                    |
| GET    | `/api/v1/orders/{id}`      | Bearer   | Get a specific order              | --                                    |

### Health Checks (via gateway)

| Endpoint                | Target Service     |
|-------------------------|--------------------|
| `/health/user`          | User Service       |
| `/health/order`         | Order Service      |
| `/health/inventory`     | Inventory Service  |

### Example: Full workflow

```bash
# 1. Register
curl -s -X POST http://localhost:8000/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"username": "alice", "email": "alice@example.com", "password": "secret123"}'

# 2. Login
TOKEN=$(curl -s -X POST http://localhost:8000/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"email": "alice@example.com", "password": "secret123"}' | jq -r .access_token)

# 3. Create a product
curl -s -X POST http://localhost:8000/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"name": "Mechanical Keyboard", "description": "Cherry MX Brown", "price": 149.99, "stock": 50}'

# 4. Place an order
curl -s -X POST http://localhost:8000/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"product_id": 1, "quantity": 2}'

# 5. Check orders
curl -s http://localhost:8000/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" | jq

# 6. Verify stock decreased (50 -> 48)
curl -s http://localhost:8000/api/v1/products/1 | jq .stock
```

---

## Protobuf Contracts

Shared contract definitions live in `proto/` and are compiled to each language.

### Regenerate stubs

```bash
# All languages
make proto-gen

# Individual
make proto-gen-python   # user-service/app/proto/
make proto-gen-go       # order-service/proto/{userpb,inventorypb}/
make proto-gen-rust     # Automatic via cargo build (build.rs)
```

### Requirements for generation

- `protoc` (Protocol Buffer compiler)
- Python: `grpcio-tools` (included in user-service requirements.txt)
- Go: `protoc-gen-go` and `protoc-gen-go-grpc` (`go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest`)
- Rust: `tonic-build` (declared as a build dependency in Cargo.toml)

---

## Production Deployment (Kubernetes + Istio)

### Prerequisites

- A Kubernetes cluster (1.26+)
- Istio installed: `istioctl install --set profile=demo`
- Container images pushed to a registry (update image references in `k8s/base/*.yaml`)

### Deploy

```bash
make k8s-deploy
```

This applies manifests in order:

1. `k8s/base/namespace.yaml` -- creates the `shopflow` namespace with Istio injection enabled
2. `k8s/base/secrets.yaml` -- creates the shared secrets (replace values for production)
3. `k8s/base/{user,order,inventory}-db.yaml` -- PostgreSQL StatefulSets with PVCs
4. `k8s/base/{user,order,inventory}-service.yaml` -- application Deployments (2 replicas each)
5. `k8s/istio/` -- Gateway, VirtualService, DestinationRules, PeerAuthentication

### Verify

```bash
make k8s-status
# or
kubectl -n shopflow get pods,svc
```

### Istio features enabled

| Feature              | Configuration                       | Effect                                              |
|----------------------|-------------------------------------|-----------------------------------------------------|
| Mutual TLS           | `peer-authentication.yaml` (STRICT) | All pod-to-pod traffic encrypted and authenticated   |
| Routing              | `virtual-service.yaml`              | URL-prefix routing to services                       |
| Retries              | `virtual-service.yaml`              | 3 retries on 5xx/reset/connect-failure per route     |
| Circuit Breaking     | `destination-rules.yaml`            | Pod ejected after 3 consecutive 5xx errors for 30s   |
| Connection Pooling   | `destination-rules.yaml`            | Max 100 TCP connections, 100 HTTP/2 requests         |
| TLS Termination      | `gateway.yaml`                      | HTTPS on port 443 with configurable credential name  |

### Tear down

```bash
make k8s-delete
```

---

## Project Structure

```
shopflow/
|-- proto/                          # Shared protobuf definitions
|   |-- user.proto                  #   UserService (ValidateToken, GetUser)
|   |-- inventory.proto             #   InventoryService (GetProduct, CheckStock, UpdateStock)
|
|-- user-service/                   # Python / FastAPI
|   |-- app/
|   |   |-- main.py                #   FastAPI app, REST endpoints, lifespan
|   |   |-- auth.py                #   bcrypt hashing, JWT encode/decode
|   |   |-- config.py              #   pydantic-settings configuration
|   |   |-- database.py            #   SQLAlchemy async engine and session
|   |   |-- models.py              #   User ORM model
|   |   |-- schemas.py             #   Pydantic request/response schemas
|   |   |-- grpc_server.py         #   gRPC server startup
|   |   |-- grpc_servicer.py       #   ValidateToken / GetUser implementations
|   |   |-- proto/                 #   Generated protobuf stubs
|   |-- tests/
|   |   |-- conftest.py            #   SQLite test DB, async test client
|   |   |-- test_api.py            #   13 unit tests
|   |-- Dockerfile
|   |-- requirements.txt
|   |-- .env.example
|
|-- order-service/                  # Go
|   |-- cmd/server/main.go         #   Entry point
|   |-- internal/
|   |   |-- config/config.go       #   Environment-based configuration
|   |   |-- database/database.go   #   PostgreSQL connection and migrations
|   |   |-- handlers/order.go      #   HTTP handlers (create, list, get order)
|   |   |-- handlers/order_test.go #   9 unit tests with mock gRPC clients
|   |   |-- grpcclient/client.go   #   gRPC client, mock, ServiceClients interface
|   |   |-- models/order.go        #   Order struct and response serialization
|   |-- proto/
|   |   |-- userpb/                #   Generated user.proto Go stubs
|   |   |-- inventorypb/           #   Generated inventory.proto Go stubs
|   |-- Dockerfile
|   |-- go.mod / go.sum
|   |-- .env.example
|
|-- inventory-service/              # Rust
|   |-- src/
|   |   |-- main.rs                #   Entry point, REST routes, 5 embedded tests
|   |   |-- config.rs              #   Environment-based configuration
|   |   |-- db.rs                  #   PostgreSQL pool and migrations
|   |   |-- models.rs              #   Product struct, request DTOs
|   |   |-- handlers.rs            #   Actix-web REST handlers
|   |   |-- grpc_service.rs        #   Tonic InventoryService implementation
|   |   |-- proto/                 #   Generated protobuf (via build.rs)
|   |-- build.rs                   #   tonic-build protobuf compilation
|   |-- Cargo.toml
|   |-- Dockerfile
|   |-- .env.example
|
|-- integration-tests/              # End-to-end tests
|   |-- test_e2e.py                #   16 integration tests (pytest + requests)
|   |-- conftest.py                #   Gateway URL configuration
|   |-- requirements.txt
|
|-- envoy/
|   |-- envoy.yaml                 #   Envoy proxy config (prefix-based routing)
|
|-- k8s/
|   |-- base/                      #   Core Kubernetes manifests
|   |   |-- namespace.yaml         #     Namespace with Istio injection
|   |   |-- secrets.yaml           #     Shared secrets template
|   |   |-- user-db.yaml           #     PostgreSQL StatefulSet
|   |   |-- order-db.yaml          #     PostgreSQL StatefulSet
|   |   |-- inventory-db.yaml      #     PostgreSQL StatefulSet
|   |   |-- user-service.yaml      #     Deployment + Service (2 replicas)
|   |   |-- order-service.yaml     #     Deployment + Service (2 replicas)
|   |   |-- inventory-service.yaml #     Deployment + Service (2 replicas)
|   |-- istio/                     #   Istio service mesh configuration
|       |-- gateway.yaml           #     Ingress gateway (HTTP + HTTPS)
|       |-- virtual-service.yaml   #     URL routing with retries
|       |-- destination-rules.yaml #     Circuit breaking, connection pooling
|       |-- peer-authentication.yaml#    Strict mTLS
|
|-- docker-compose.yml              # Local development stack (7 services)
|-- Makefile                        # Build, test, deploy commands
|-- .env.example                    # Environment variable template
|-- .gitignore
|-- tutorial-article.txt            # Step-by-step tutorial
|-- README.md                       # This file
```

---

## Makefile Reference

Run `make help` to see all available targets.

### Protobuf

| Target             | Description                              |
|--------------------|------------------------------------------|
| `make proto-gen`   | Generate protobuf stubs for all languages |
| `make proto-clean` | Remove all generated stubs                |

### Per-Service Development

| Target                        | Description                          |
|-------------------------------|--------------------------------------|
| `make user-service-setup`     | Create virtualenv and install deps   |
| `make user-service-run`       | Run with auto-reload on :8001        |
| `make user-service-test`      | Run 13 pytest unit tests             |
| `make inventory-service-build`| Compile the Rust binary              |
| `make inventory-service-run`  | Run locally on :8003                 |
| `make inventory-service-test` | Run 5 cargo tests                    |
| `make order-service-build`    | Compile the Go binary                |
| `make order-service-run`      | Run locally on :8002                 |
| `make order-service-test`     | Run 9 Go tests                       |

### Docker

| Target               | Description                          |
|----------------------|--------------------------------------|
| `make docker-up`     | Build images and start all services   |
| `make docker-down`   | Stop all services, remove volumes     |
| `make docker-logs`   | Tail logs for all services            |
| `make docker-restart`| Full stop and rebuild                 |
| `make docker-ps`     | Show running container status         |
| `make docker-build`  | Build images without starting         |

### Testing

| Target                  | Description                                    |
|-------------------------|------------------------------------------------|
| `make test-all`         | Run all unit tests (Python + Rust + Go)        |
| `make integration-test` | Run 16 end-to-end tests (requires `docker-up`) |

### Kubernetes

| Target            | Description                          |
|-------------------|--------------------------------------|
| `make k8s-deploy` | Apply all manifests in order          |
| `make k8s-delete` | Delete the shopflow namespace         |
| `make k8s-status` | Show pods, services, and Istio resources |

### Housekeeping

| Target        | Description                          |
|---------------|--------------------------------------|
| `make clean`  | Remove build artifacts and caches    |
| `make help`   | Print all available targets          |

---

## Troubleshooting

### Services fail to start in Docker Compose

Check that ports 5433-5435, 8000-8003, 9901, 50051, and 50052 are not already in use:

```bash
lsof -i :8000
```

### Database connection errors

Ensure the database containers are healthy before the application starts:

```bash
docker compose ps
```

If a database shows as unhealthy, check its logs:

```bash
docker compose logs user-db
```

### Protobuf generation fails

Ensure `protoc` is installed and the language-specific plugins are on your PATH:

```bash
protoc --version
which protoc-gen-go
which protoc-gen-go-grpc
```

### gRPC connection refused in Order Service

When running services individually outside Docker, update `USER_GRPC_ADDR` and `INVENTORY_GRPC_ADDR` in the order-service `.env` to point to `localhost:50051` and `localhost:50052` instead of the Docker service names.

### Integration tests fail with connection errors

Ensure the Docker Compose stack is fully healthy (all health checks passing). Wait at least 30 seconds after `make docker-up` before running `make integration-test`.

### Rust build is slow

The first `cargo build` downloads and compiles all dependencies. Subsequent builds use the cache and are significantly faster. In Docker, the Dockerfile uses a layer caching strategy to speed up rebuilds.

---

## License

MIT
