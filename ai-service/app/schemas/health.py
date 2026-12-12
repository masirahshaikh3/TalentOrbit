"""Pydantic response models."""

from __future__ import annotations

from pydantic import BaseModel, Field


class HealthResponse(BaseModel):
    """Payload returned by the health endpoints."""

    status: str = Field(description="Always 'ok' when the service is healthy.")
    service: str
    version: str
    environment: str
    time: str = Field(description="Current UTC time in RFC 3339 format.")


class APIHealthResponse(HealthResponse):
    """Versioned health payload."""

    api_version: str = "v1"
