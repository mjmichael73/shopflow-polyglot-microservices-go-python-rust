FROM python:3.12-slim

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential \
    && rm -rf /var/lib/apt/lists/*

COPY user-service/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY proto/ /app/proto_src/
RUN mkdir -p /app/proto_gen && python -m grpc_tools.protoc \
    -I /app/proto_src \
    --python_out=/app/proto_gen \
    --grpc_python_out=/app/proto_gen \
    --pyi_out=/app/proto_gen \
    /app/proto_src/user.proto /app/proto_src/inventory.proto \
    && touch /app/proto_gen/__init__.py

COPY user-service/ .
RUN mkdir -p /app/app/proto && cp /app/proto_gen/*.py /app/app/proto/ 2>/dev/null; \
    touch /app/app/proto/__init__.py

EXPOSE 8001 50051

CMD ["python", "-m", "uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8001"]
