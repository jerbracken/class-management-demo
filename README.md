# Class Management Demo

A microservices demo for a generic class management platform. A Go gRPC backend handles all scheduling logic; a Python/FastAPI frontend exposes a REST API that calls the backend over gRPC.

## Architecture

```
                        ┌─────────────────────────────────┐
                        │        docker-compose           │
                        │                                 │
  HTTP :8000            │  ┌─────────────────────────┐   │
 ──────────────────────►│  │   customer-portal       │   │
                        │  │   (Python / FastAPI)    │   │
                        │  │   port 8000             │   │
                        │  └──────────┬──────────────┘   │
                        │             │  gRPC :50051      │
                        │  ┌──────────▼──────────────┐   │
                        │  │   scheduling-service    │   │
                        │  │   (Go / gRPC)           │   │
                        │  │   port 50051            │   │
                        │  └─────────────────────────┘   │
                        └─────────────────────────────────┘
```

Proto stubs are generated **at image build time** — no pre-generation step needed.

---

## Quick Start

```bash
git clone <repo>
cd class-management-demo
docker compose up --build
```

The REST API is available at **http://localhost:8000**.  
Interactive docs (Swagger UI): **http://localhost:8000/docs**

---

## REST API Reference

### Health

```bash
curl http://localhost:8000/health
# {"status":"ok"}
```

### List all classes

```bash
curl http://localhost:8000/classes
```

### Get a single class

```bash
curl http://localhost:8000/classes/<class_id>
```

### Create a class

```bash
curl -X POST http://localhost:8000/classes \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Morning HIIT",
    "description": "High-intensity interval training to start your day.",
    "instructor": "Alex Torres",
    "start_time": "2026-06-15T07:00:00Z",
    "end_time": "2026-06-15T08:00:00Z",
    "capacity": 20
  }'
```

### Enroll a customer in a class

```bash
curl -X POST http://localhost:8000/classes/<class_id>/enroll \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "cust-001",
    "customer_name": "Jordan Lee"
  }'
```

### Unenroll a customer from a class

```bash
curl -X DELETE http://localhost:8000/classes/<class_id>/enroll \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "cust-001"
  }'
```

### Get a customer's schedule

```bash
curl http://localhost:8000/customers/cust-001/schedule
```

---

## Running Locally (without Docker)

### scheduling-service (Go)

Prerequisites: Go 1.22+, `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`

```bash
# Install protoc plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.4.0

# Generate stubs
cd class-management-demo
mkdir -p scheduling-service/pb
protoc \
  --proto_path=proto \
  --go_out=scheduling-service/pb \
  --go_opt=paths=source_relative \
  --go-grpc_out=scheduling-service/pb \
  --go-grpc_opt=paths=source_relative \
  proto/scheduling.proto

# Build and run
cd scheduling-service
go mod tidy
go run .
```

### customer-portal (Python)

Prerequisites: Python 3.12+

```bash
cd class-management-demo

# Generate proto stubs
pip install grpcio-tools==1.64.0
mkdir -p customer-portal/proto_gen
python -m grpc_tools.protoc \
  --proto_path=proto \
  --python_out=customer-portal/proto_gen \
  --grpc_python_out=customer-portal/proto_gen \
  proto/scheduling.proto

# Install deps and run
cd customer-portal
pip install -r requirements.txt
SCHEDULING_SERVICE_HOST=localhost PYTHONPATH=proto_gen uvicorn main:app --reload
```

---

## Project Structure

```
class-management-demo/
├── proto/
│   └── scheduling.proto          # Shared proto definition
├── scheduling-service/
│   ├── main.go                   # gRPC server (Go)
│   ├── go.mod
│   └── Dockerfile
├── customer-portal/
│   ├── main.py                   # FastAPI REST API (Python)
│   ├── requirements.txt
│   └── Dockerfile
├── docker-compose.yml
└── README.md
```

---

## Seeded Demo Data

On startup the scheduling-service seeds four classes:

| Class | Instructor | Start |
|---|---|---|
| Introduction to Yoga | Sarah Mitchell | 2026-06-10 09:00 UTC |
| Advanced Pilates | James Rivera | 2026-06-10 11:00 UTC |
| Spin Cycling | Emily Chen | 2026-06-11 07:00 UTC |
| Mindful Meditation | David Park | 2026-06-11 18:00 UTC |
