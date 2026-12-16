from fastapi.testclient import TestClient

from tests.fakes import FakeQueue
from vote.routes.pages import HOSTNAME


def test_page_shows_options_version_and_hostname(client: TestClient) -> None:
    response = client.get("/")

    assert response.status_code == 200
    assert "Tea vs Coffee!" in response.text
    assert f"Version 1.2.3, processed by container ID {HOSTNAME}" in response.text
    assert "aria-pressed" not in response.text


def test_page_sets_a_voter_cookie(client: TestClient) -> None:
    response = client.get("/")

    voter_id = response.cookies.get("voter_id")
    assert voter_id is not None
    assert len(voter_id) == 16


def test_form_vote_is_queued_with_the_cookie_voter_id(client: TestClient, queue: FakeQueue) -> None:
    client.cookies.set("voter_id", "abc123")

    response = client.post("/", data={"vote": "b"})

    assert response.status_code == 200
    assert queue.votes == [("abc123", "b")]
    assert 'aria-pressed="true"' in response.text


def test_form_vote_without_cookie_gets_a_new_voter_id(client: TestClient, queue: FakeQueue) -> None:
    response = client.post("/", data={"vote": "a"})

    voter_id = response.cookies.get("voter_id")
    assert queue.votes == [(voter_id, "a")]


def test_form_rejects_an_unknown_option(client: TestClient, queue: FakeQueue) -> None:
    response = client.post("/", data={"vote": "c"})

    assert response.status_code == 422
    assert queue.votes == []


def test_form_shows_an_error_when_redis_is_down(client: TestClient, queue: FakeQueue) -> None:
    queue.available = False

    response = client.post("/", data={"vote": "a"})

    assert response.status_code == 503
    assert "could not be recorded" in response.text


def test_stylesheet_is_served(client: TestClient) -> None:
    response = client.get("/static/stylesheets/style.css")

    assert response.status_code == 200
    assert "text/css" in response.headers["content-type"]
