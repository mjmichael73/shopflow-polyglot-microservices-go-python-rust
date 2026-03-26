# ShopFlow - Polyglot Microservices Platform

A production-ready e-commerce microservices platform built with Python, Go, and Rust.

## Architecture

```
                    +------------------+
                    |   Envoy Gateway  |
                    |   (Port 8000)    |
                    +--------+---------+
                             |
              +--------------+--------------+
              |              |              |
     +--------v---+  +------v------+  +----v---------+
     |   User     |  |   Order     |  |  Inventory   |
     |  Service   |  |  Service    |  |  Service     |
     |  (Python)  |  |  (Go)       |  |  (Rust)      |
     |  :8001     |  |  :8002      |  |  :8003       |
     |  gRPC:50051|  |             |  |  gRPC:50052  |
     +------+-----+  +------+------+  +------+-------+
            |               |                |
     +------v-----+  +------v------+  +------v-------+
     | PostgreSQL  |  | PostgreSQL  |  | PostgreSQL   |
     |  (userdb)   |  |  (orderdb)  |  | (inventorydb)|
     +-------------+  +-------------+  +--------------+
```

## Services

| Service           | Language | REST Port | gRPC Port | Database     |
|-------------------|----------|-----------|-----------|--------------|
| User Service      | Python   | 8001      | 50051     | PostgreSQL   |
| Order Service     | Go       | 8002      | -         | PostgreSQL   |
| Inventory Service | Rust     | 8003      | 50052     | PostgreSQL   |

## Quick Start

```bash
# Clone and start
cp .env.example .env
make docker-up

# Run all unit tests
make test-all

# Run integration tests (requires services running)
make integration-test

# Stop everything
make docker-down
```

## Tech Stack

- **User Service**: Python 3.12, FastAPI, SQLAlchemy, gRPC
- **Order Service**: Go 1.23, Chi router, GORM, gRPC client
- **Inventory Service**: Rust 1.75, Actix-web, SQLx, Tonic gRPC
- **API Gateway**: Envoy (local), Istio (production)
- **Orchestration**: Docker Compose (local), Kubernetes (production)
- **Databases**: PostgreSQL 16
- **Communication**: REST (external) + gRPC (internal)

## Project Structure

```
shopflow/
  proto/                    # Shared protobuf definitions
  user-service/             # Python/FastAPI user management
  order-service/            # Go order processing
  inventory-service/        # Rust inventory management
  integration-tests/        # End-to-end test suite
  envoy/                    # Envoy proxy configuration
  k8s/                      # Kubernetes manifests
  docker-compose.yml        # Local development setup
  Makefile                  # Build and run commands
```

## License

MIT
