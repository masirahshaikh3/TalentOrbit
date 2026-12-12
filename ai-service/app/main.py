"""FastAPI application factory for the TalentOrbit AI service.

Run locally with:

    uvicorn app.main:app --host 0.0.0.0 --port 8000 --reload

Future phases attach CV parsing, skill extraction and job matching routers
through `app.api.router.api_router`.
"""

from __future__ import annotations

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse

from app import __version__
from app.api.router import api_router
from app.core.config import load_settings


def create_app() -> FastAPI:
    """Build the ASGI application."""
    settings = load_settings()

    app = FastAPI(
        title="TalentOrbit AI service",
        description=(
            "Machine-learning side of TalentOrbit. Phase 1 only exposes health "
            "checks; CV parsing, skill extraction and job matching arrive in "
            "later phases."
        ),
        version=__version__,
        docs_url="/docs",
        redoc_url="/redoc",
    )

    app.include_router(api_router)

    @app.exception_handler(Exception)
    async def unhandled_exception_handler(request: Request, exc: Exception) -> JSONResponse:
        """Keep error responses structured even for unexpected failures."""
        return JSONResponse(
            status_code=500,
            content={
                "error": {
                    "code": "internal_error",
                    "message": "an unexpected error occurred",
                }
            },
        )

    @app.get("/", include_in_schema=False)
    def root() -> dict:
        return {
            "service": settings.service_name,
            "version": __version__,
            "docs": "/docs",
            "health": "/health",
        }

    return app


app = create_app()
