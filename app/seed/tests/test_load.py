import httpx2
import pytest

from seed.load import Mode, Report, build_plan, new_client, send_votes
from tests.fakes import FakeVote

URL = "http://vote:8080/"


def test_build_plan_alternates_and_keeps_totals() -> None:
    assert build_plan(3, 1) == ["a", "b", "a", "a"]
    assert build_plan(0, 2) == ["b", "b"]
    assert build_plan(0, 0) == []


def test_build_plan_rejects_negative_counts() -> None:
    with pytest.raises(ValueError, match="negative"):
        build_plan(-1, 1)


def test_rate_is_zero_before_any_time_passed() -> None:
    assert Report().rate == 0.0


@pytest.mark.anyio
async def test_form_mode_posts_the_form_to_the_url() -> None:
    fake = FakeVote()
    async with new_client(5, httpx2.MockTransport(fake)) as client:
        report = await send_votes(client, URL, build_plan(3, 2), concurrency=2)

    assert sorted(fake.votes()) == ["a", "a", "a", "b", "b"]
    assert {str(r.url) for r in fake.requests} == {URL}
    assert fake.requests[0].headers["content-type"] == "application/x-www-form-urlencoded"
    assert report.accepted == {"a": 3, "b": 2}
    assert not report.failed
    assert report.total == 5


@pytest.mark.anyio
async def test_api_mode_posts_json_to_api_votes() -> None:
    fake = FakeVote(status=202)
    async with new_client(5, httpx2.MockTransport(fake)) as client:
        await send_votes(client, URL, ["a", "b"], mode=Mode.API)

    assert {str(r.url) for r in fake.requests} == {"http://vote:8080/api/votes"}
    assert sorted(fake.votes()) == ["a", "b"]


@pytest.mark.anyio
async def test_cookies_are_never_sent_back() -> None:
    fake = FakeVote()
    async with new_client(5, httpx2.MockTransport(fake)) as client:
        await send_votes(client, URL, ["a"] * 5, concurrency=1)

    assert all("cookie" not in r.headers for r in fake.requests)


@pytest.mark.anyio
async def test_failures_are_counted_by_reason() -> None:
    fake = FakeVote(fail_every=2)
    async with new_client(5, httpx2.MockTransport(fake)) as client:
        report = await send_votes(client, URL, ["a"] * 4, concurrency=1)

    assert report.accepted == {"a": 2}
    assert report.failed == {"HTTP 503": 2}


@pytest.mark.anyio
async def test_connection_errors_are_counted() -> None:
    def refuse(request: httpx2.Request) -> httpx2.Response:
        raise httpx2.ConnectError("connection refused", request=request)

    async with new_client(5, httpx2.MockTransport(refuse)) as client:
        report = await send_votes(client, URL, ["a", "b"])

    assert report.failed == {"ConnectError": 2}
    assert report.accepted.total() == 0


@pytest.mark.anyio
async def test_on_sent_is_called_once_per_vote() -> None:
    calls = []
    async with new_client(5, httpx2.MockTransport(FakeVote())) as client:
        await send_votes(client, URL, ["a"] * 7, concurrency=3, on_sent=lambda: calls.append(1))

    assert len(calls) == 7


@pytest.mark.anyio
async def test_concurrency_must_be_positive() -> None:
    async with new_client(5, httpx2.MockTransport(FakeVote())) as client:
        with pytest.raises(ValueError, match="concurrency"):
            await send_votes(client, URL, ["a"], concurrency=0)
