from collections.abc import Iterator

import pytest
from fastapi.testclient import TestClient

from tests.fakes import FakeQueue
from vote.config import Settings
from vote.main import create_app


@pytest.fixture
def anyio_backend() -> str:
    return "asyncio"


@pytest.fixture
def settings() -> Settings:
    return Settings(option_a="Tea", option_b="Coffee", app_version="1.2.3")


@pytest.fixture
def queue() -> FakeQueue:
    return FakeQueue()


@pytest.fixture
def client(settings: Settings, queue: FakeQueue) -> Iterator[TestClient]:
    with TestClient(create_app(settings, queue)) as client:
        yield client
