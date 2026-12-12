"""Health endpoints for the AI service."""

from __future__ import annotations

from datetime import datetime, timezone

from fastapi import APIRouter

from app import __version__
from app.core.config import load_settings
from app.schemas.health import APIHealthResponse, HealthResponse

router = APIRouter(tags=["health"])


def _payload() -> dict:
    settings = load_settings()
    return {
        "status": "ok",
        "service": settings.service_name,
        "version": __version__,
        "environment": settings.environment,
        "time": datetime.now(timezone.utc).isoformat(timespec="seconds"),
    }


@router.get("/health", response_model=HealthResponse, summary="Service health")
def health() -> HealthResponse:
    """Liveness probe used by Docker and local scripts."""
    return HealthResponse(**_payload())


@router.get(
    "/api/v1/health",
    response_model=APIHealthResponse,
    summary="Versioned service health",
)
def api_health() -> APIHealthResponse:
    """Versioned health check kept in sync with the Go API."""
    return APIHealthResponse(api_version="v1", **_payload())
