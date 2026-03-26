FROM rust:1.88-slim AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    pkg-config libssl-dev protobuf-compiler \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY inventory-service/Cargo.toml inventory-service/Cargo.lock* ./
COPY inventory-service/build.rs ./
COPY proto/ /app/proto/

RUN mkdir -p src/proto && echo 'fn main() {}' > src/main.rs \
    && cargo build --release 2>/dev/null || true

COPY inventory-service/src/ ./src/

RUN touch src/main.rs src/*.rs && cargo build --release

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates libssl3 wget \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /app/target/release/inventory-service /app/inventory-service

EXPOSE 8003 50052

CMD ["/app/inventory-service"]
