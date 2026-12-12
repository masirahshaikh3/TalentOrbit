"""Health endpoint tests for the AI service."""

from __future__ import annotations

from fastapi.testclient import TestClient

from app.main import app

client = TestClient(app)


def test_health_returns_ok() -> None:
    response = client.get("/health")

    assert response.status_code == 200
    assert response.headers["content-type"].startswith("application/json")

    body = response.json()
    assert body["status"] == "ok"
    assert body["service"] == "talentorbit-ai"
    assert "version" in body
    assert "time" in body


def test_versioned_health_returns_api_version() -> None:
    response = client.get("/api/v1/health")

    assert response.status_code == 200
    body = response.json()
    assert body["status"] == "ok"
    assert body["api_version"] == "v1"


def test_root_exposes_service_metadata() -> None:
    response = client.get("/")

    assert response.status_code == 200
    body = response.json()
    assert body["health"] == "/health"
    assert body["docs"] == "/docs"


def test_unknown_path_returns_404() -> None:
    response = client.get("/definitely-not-a-route")

    assert response.status_code == 404


def test_settings_reject_invalid_port(monkeypatch) -> None:
    from app.core.config import load_settings

    monkeypatch.setenv("AI_SERVICE_PORT", "not-a-number")
    try:
        load_settings()
    except ValueError as exc:
        assert "AI_SERVICE_PORT" in str(exc)
    else:  # pragma: no cover - guard for regressions
        raise AssertionError("expected ValueError for an invalid port")
