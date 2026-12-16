from collections.abc import Callable, Iterator

import httpx2
import pytest

from seed import cli
from tests.fakes import FakeVote


@pytest.fixture
def anyio_backend() -> str:
    return "asyncio"


@pytest.fixture
def serve() -> Iterator[Callable[[FakeVote], FakeVote]]:
    """Point the CLI at a fake vote service: ``fake = serve(FakeVote())``."""

    def install(fake: FakeVote) -> FakeVote:
        cli.transport = httpx2.MockTransport(fake)
        return fake

    yield install
    cli.transport = None
