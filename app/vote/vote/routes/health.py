"""Health endpoints for Compose healthchecks and Kubernetes probes."""

from fastapi import APIRouter
from fastapi.responses import JSONResponse

from vote.dependencies import QueueDep

router = APIRouter(tags=["health"])


@router.get("/healthz")
async def liveness() -> dict[str, str]:
    """The process answers. Does not check Redis."""
    return {"status": "ok"}


@router.get("/readyz", responses={503: {"description": "Redis does not answer"}})
async def readiness(queue: QueueDep) -> JSONResponse:
    """The service can take votes: Redis answers a PING."""
    if await queue.ping():
        return JSONResponse({"status": "ok"})
    return JSONResponse({"status": "unavailable", "reason": "redis"}, status_code=503)
