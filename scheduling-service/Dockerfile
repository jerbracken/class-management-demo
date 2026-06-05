### Stage 1: Build
FROM golang:1.22-alpine AS builder

# Install protoc and protobuf dev tools
RUN apk add --no-cache protobuf-dev

# Install protoc Go plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.4.0

ENV PATH="$PATH:/root/go/bin"

WORKDIR /app

# Copy go.mod for layer caching
COPY scheduling-service/go.mod ./
RUN go mod download

# Generate proto stubs from the shared proto directory
COPY proto/scheduling.proto /proto/scheduling.proto
RUN mkdir -p ./pb && \
    protoc \
      --proto_path=/proto \
      --go_out=./pb \
      --go_opt=paths=source_relative \
      --go-grpc_out=./pb \
      --go-grpc_opt=paths=source_relative \
      /proto/scheduling.proto

# Copy application source and build
COPY scheduling-service/ .
RUN go mod tidy && go build -o scheduling-service .

### Stage 2: Runtime
FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/scheduling-service .
EXPOSE 50051
CMD ["./scheduling-service"]
