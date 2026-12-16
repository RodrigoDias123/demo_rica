from fastapi.testclient import TestClient

from tests.fakes import FakeQueue
from vote.config import Settings
from vote.main import create_app


def test_liveness_does_not_need_redis(client: TestClient, queue: FakeQueue) -> None:
    queue.available = False

    response = client.get("/healthz")

    assert response.status_code == 200
    assert response.json() == {"status": "ok"}


def test_readiness_when_redis_answers(client: TestClient) -> None:
    response = client.get("/readyz")

    assert response.status_code == 200


def test_readiness_when_redis_is_down(client: TestClient, queue: FakeQueue) -> None:
    queue.available = False

    response = client.get("/readyz")

    assert response.status_code == 503
    assert response.json() == {"status": "unavailable", "reason": "redis"}


def test_queue_is_closed_on_shutdown(settings: Settings) -> None:
    queue = FakeQueue()
    with TestClient(create_app(settings, queue)):
        assert not queue.closed

    assert queue.closed
