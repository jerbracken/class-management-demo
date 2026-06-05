FROM python:3.12-slim

WORKDIR /app

# Install grpcio-tools for proto code generation
RUN pip install --no-cache-dir grpcio-tools==1.64.0

# Generate Python proto stubs
COPY proto/scheduling.proto /proto/scheduling.proto
RUN mkdir -p /app/proto && \
    python -m grpc_tools.protoc \
      --proto_path=/proto \
      --python_out=/app/proto \
      --grpc_python_out=/app/proto \
      /proto/scheduling.proto

# Install application dependencies
COPY customer-portal/requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt

# Copy application source
COPY customer-portal/main.py ./

EXPOSE 8000
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
