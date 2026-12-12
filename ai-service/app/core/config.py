"""Environment-based configuration for the AI service.

No secrets are hard-coded: every value comes from the process environment,
which is typically populated from the repository root `.env` file.
"""

from __future__ import annotations

import os
from dataclasses import dataclass, field


def _int_env(name: str, default: int) -> int:
    raw = os.getenv(name, "").strip()
    if not raw:
        return default
    try:
        value = int(raw)
    except ValueError as exc:  # pragma: no cover - exercised via env misuse
        raise ValueError(f"{name} must be an integer, got {raw!r}") from exc
    if not 1 <= value <= 65535:
        raise ValueError(f"{name} must be between 1 and 65535, got {value}")
    return value


@dataclass(frozen=True)
class Settings:
    """Immutable runtime settings loaded from the environment."""

    service_name: str = "talentorbit-ai"
    environment: str = field(
        default_factory=lambda: os.getenv("APP_ENV", "development").strip() or "development"
    )
    port: int = field(default_factory=lambda: _int_env("AI_SERVICE_PORT", 8000))

    @property
    def host(self) -> str:
        """Bind address: all interfaces, matching the Go API behaviour."""
        return "0.0.0.0"


def load_settings() -> Settings:
    """Build settings from the current environment, validating as it goes."""
    environment = os.getenv("APP_ENV", "development").strip() or "development"
    if environment not in {"development", "production"}:
        raise ValueError(
            f'APP_ENV must be "development" or "production", got {environment!r}'
        )
    return Settings(environment=environment, port=_int_env("AI_SERVICE_PORT", 8000))
