import os
import sys
import time
import logging
from typing import Optional

import grpc
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

# Add generated proto stubs to path
sys.path.insert(0, "/app/proto")

import scheduling_pb2
import scheduling_pb2_grpc

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

app = FastAPI(title="Class Management Customer Portal", version="1.0.0")

SCHEDULING_HOST = os.environ.get("SCHEDULING_SERVICE_HOST", "scheduling-service")
SCHEDULING_ADDR = f"{SCHEDULING_HOST}:50051"


def get_grpc_channel():
    """Return a gRPC channel, retrying until the service is available."""
    max_retries = 10
    delay = 2
    for attempt in range(1, max_retries + 1):
        try:
            channel = grpc.insecure_channel(SCHEDULING_ADDR)
            stub = scheduling_pb2_grpc.SchedulingServiceStub(channel)
            # Probe with a lightweight call
            stub.ListClasses(
                scheduling_pb2.ListClassesRequest(),
                timeout=3,
            )
            logger.info("Connected to scheduling-service at %s", SCHEDULING_ADDR)
            return channel
        except grpc.RpcError as e:
            logger.warning(
                "Attempt %d/%d: scheduling-service not ready (%s). Retrying in %ds...",
                attempt,
                max_retries,
                e.details() if hasattr(e, "details") else str(e),
                delay,
            )
            time.sleep(delay)
    # Return channel anyway — individual requests will surface the error naturally
    logger.error("Could not connect to scheduling-service after %d attempts", max_retries)
    return grpc.insecure_channel(SCHEDULING_ADDR)


_channel: Optional[grpc.Channel] = None


def get_stub() -> scheduling_pb2_grpc.SchedulingServiceStub:
    global _channel
    if _channel is None:
        _channel = get_grpc_channel()
    return scheduling_pb2_grpc.SchedulingServiceStub(_channel)


def grpc_error_to_http(e: grpc.RpcError) -> HTTPException:
    """Map gRPC status codes to HTTP status codes."""
    code = e.code()
    detail = e.details()
    mapping = {
        grpc.StatusCode.NOT_FOUND: 404,
        grpc.StatusCode.ALREADY_EXISTS: 409,
        grpc.StatusCode.RESOURCE_EXHAUSTED: 409,
        grpc.StatusCode.INVALID_ARGUMENT: 400,
        grpc.StatusCode.UNAUTHENTICATED: 401,
        grpc.StatusCode.PERMISSION_DENIED: 403,
    }
    http_code = mapping.get(code, 500)
    return HTTPException(status_code=http_code, detail=detail)


# ---------------------------------------------------------------------------
# Pydantic models
# ---------------------------------------------------------------------------

class ClassOut(BaseModel):
    id: str
    name: str
    description: str
    instructor: str
    start_time: str
    end_time: str
    capacity: int
    enrolled_count: int


class CreateClassBody(BaseModel):
    name: str
    description: str
    instructor: str
    start_time: str
    end_time: str
    capacity: int


class EnrollBody(BaseModel):
    customer_id: str
    customer_name: str


class UnenrollBody(BaseModel):
    customer_id: str


def proto_class_to_dict(c) -> ClassOut:
    return ClassOut(
        id=c.id,
        name=c.name,
        description=c.description,
        instructor=c.instructor,
        start_time=c.start_time,
        end_time=c.end_time,
        capacity=c.capacity,
        enrolled_count=c.enrolled_count,
    )


# ---------------------------------------------------------------------------
# Endpoints
# ---------------------------------------------------------------------------

@app.get("/health")
def health():
    return {"status": "ok"}


@app.get("/classes", response_model=list[ClassOut])
def list_classes():
    stub = get_stub()
    try:
        resp = stub.ListClasses(scheduling_pb2.ListClassesRequest())
        return [proto_class_to_dict(c) for c in resp.classes]
    except grpc.RpcError as e:
        raise grpc_error_to_http(e)


@app.get("/classes/{class_id}", response_model=ClassOut)
def get_class(class_id: str):
    stub = get_stub()
    try:
        c = stub.GetClass(scheduling_pb2.GetClassRequest(class_id=class_id))
        return proto_class_to_dict(c)
    except grpc.RpcError as e:
        raise grpc_error_to_http(e)


@app.post("/classes", response_model=ClassOut, status_code=201)
def create_class(body: CreateClassBody):
    stub = get_stub()
    try:
        c = stub.CreateClass(
            scheduling_pb2.CreateClassRequest(
                name=body.name,
                description=body.description,
                instructor=body.instructor,
                start_time=body.start_time,
                end_time=body.end_time,
                capacity=body.capacity,
            )
        )
        return proto_class_to_dict(c)
    except grpc.RpcError as e:
        raise grpc_error_to_http(e)


@app.post("/classes/{class_id}/enroll")
def enroll_customer(class_id: str, body: EnrollBody):
    stub = get_stub()
    try:
        resp = stub.EnrollCustomer(
            scheduling_pb2.EnrollRequest(
                class_id=class_id,
                customer_id=body.customer_id,
                customer_name=body.customer_name,
            )
        )
        return {"success": resp.success, "message": resp.message}
    except grpc.RpcError as e:
        raise grpc_error_to_http(e)


@app.delete("/classes/{class_id}/enroll")
def unenroll_customer(class_id: str, body: UnenrollBody):
    stub = get_stub()
    try:
        resp = stub.UnenrollCustomer(
            scheduling_pb2.UnenrollRequest(
                class_id=class_id,
                customer_id=body.customer_id,
            )
        )
        return {"success": resp.success, "message": resp.message}
    except grpc.RpcError as e:
        raise grpc_error_to_http(e)


@app.get("/customers/{customer_id}/schedule", response_model=list[ClassOut])
def get_customer_schedule(customer_id: str):
    stub = get_stub()
    try:
        resp = stub.GetCustomerSchedule(
            scheduling_pb2.GetCustomerScheduleRequest(customer_id=customer_id)
        )
        return [proto_class_to_dict(c) for c in resp.classes]
    except grpc.RpcError as e:
        raise grpc_error_to_http(e)


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
