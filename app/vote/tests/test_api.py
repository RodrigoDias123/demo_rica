from fastapi.testclient import TestClient

from tests.fakes import FakeQueue


def test_options(client: TestClient) -> None:
    response = client.get("/api/options")

    assert response.status_code == 200
    assert response.json() == {"a": "Tea", "b": "Coffee"}


def test_cast_vote_returns_202_and_the_voter_id(client: TestClient, queue: FakeQueue) -> None:
    response = client.post("/api/votes", json={"vote": "a"})

    assert response.status_code == 202
    body = response.json()
    assert body["vote"] == "a"
    assert body["voter_id"] == response.cookies.get("voter_id")
    assert queue.votes == [(body["voter_id"], "a")]


def test_cast_vote_keeps_the_voter_id_of_the_cookie(client: TestClient, queue: FakeQueue) -> None:
    client.cookies.set("voter_id", "beef")

    client.post("/api/votes", json={"vote": "a"})
    client.post("/api/votes", json={"vote": "b"})

    assert queue.votes == [("beef", "a"), ("beef", "b")]


def test_cast_vote_rejects_an_unknown_option(client: TestClient, queue: FakeQueue) -> None:
    response = client.post("/api/votes", json={"vote": "z"})

    assert response.status_code == 422
    assert queue.votes == []


def test_cast_vote_returns_503_when_redis_is_down(client: TestClient, queue: FakeQueue) -> None:
    queue.available = False

    response = client.post("/api/votes", json={"vote": "a"})

    assert response.status_code == 503
    assert response.json() == {"detail": "Vote queue unavailable"}


def test_openapi_lists_the_routes(client: TestClient) -> None:
    paths = client.get("/openapi.json").json()["paths"]

    assert {"/", "/api/options", "/api/votes", "/healthz", "/readyz"} <= set(paths)
