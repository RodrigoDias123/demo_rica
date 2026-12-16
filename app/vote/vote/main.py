"""Application factory and the ASGI app that uvicorn serves:

uvicorn vote.main:app --host 0.0.0.0 --port 8080
"""

import logging
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from pathlib import Path

from fastapi import FastAPI
from fastapi.staticfiles import StaticFiles

from vote.config import Settings, load_settings
from vote.routes import api, health, pages
from vote.votes import RedisVoteQueue, VoteQueue


def configure_logging(level: int) -> None:
    logging.basicConfig(level=level, format="%(levelname)s:     %(name)s %(message)s")
    logging.getLogger("vote").setLevel(level)


def create_app(settings: Settings | None = None, queue: VoteQueue | None = None) -> FastAPI:
    """Build the app. Tests pass their own settings and a fake queue; without
    a queue, the app connects to Redis with the settings."""
    settings = settings or load_settings()
    configure_logging(settings.logging_level)

    @asynccontextmanager
    async def lifespan(app: FastAPI) -> AsyncIterator[None]:
        app.state.queue = queue or RedisVoteQueue.from_settings(settings)
        yield
        await app.state.queue.close()

    app = FastAPI(
        title="vote",
        summary="Takes votes and queues them in Redis for the worker.",
        version=settings.app_version,
        lifespan=lifespan,
    )
    app.state.settings = settings
    app.mount("/static", StaticFiles(directory=Path(__file__).parent / "static"), name="static")
    app.include_router(pages.router)
    app.include_router(api.router)
    app.include_router(health.router)
    return app


app = create_app()
