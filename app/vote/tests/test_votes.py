import json

import fakeredis
import pytest
from redis.exceptions import ConnectionError as RedisConnectionError

from vote.config import Settings
from vote.votes import VOTES_KEY, QueueUnavailableError, RedisVoteQueue, voter_id_or_new


@pytest.mark.anyio
async def test_push_appends_json_to_the_votes_list() -> None:
    redis = fakeredis.FakeAsyncRedis()
    queue = RedisVoteQueue(redis)

    await queue.push("v1", "a")
    await queue.push("v2", "b")

    stored = [json.loads(item) for item in await redis.lrange(VOTES_KEY, 0, -1)]
    assert stored == [{"voter_id": "v1", "vote": "a"}, {"voter_id": "v2", "vote": "b"}]


@pytest.mark.anyio
async def test_ping_reports_redis_state() -> None:
    server = fakeredis.FakeServer()
    queue = RedisVoteQueue(fakeredis.FakeAsyncRedis(server=server))
    assert await queue.ping() is True

    server.connected = False
    assert await queue.ping() is False


class BrokenRedis:
    async def rpush(self, *args: object) -> int:
        raise RedisConnectionError("connection refused")


@pytest.mark.anyio
async def test_push_raises_queue_unavailable_on_redis_errors() -> None:
    queue = RedisVoteQueue(BrokenRedis())  # type: ignore[arg-type]

    with pytest.raises(QueueUnavailableError):
        await queue.push("v1", "a")


def test_from_settings_passes_connection_settings() -> None:
    settings = Settings(redis_host="cache", redis_port=6380, redis_password="s3cret")

    queue = RedisVoteQueue.from_settings(settings)

    kwargs = queue._client.connection_pool.connection_kwargs
    assert (kwargs["host"], kwargs["port"], kwargs["password"]) == ("cache", 6380, "s3cret")


@pytest.mark.parametrize(
    ("cookie", "kept"),
    [
        ("0a1b2c3d4e5f6a7b", True),
        ("abc", True),
        (None, False),
        ("", False),
        ("not-hex!", False),
        ("a" * 65, False),
    ],
)
def test_voter_id_or_new(cookie: str | None, kept: bool) -> None:
    voter_id = voter_id_or_new(cookie)

    assert (voter_id == cookie) is kept
    assert 0 < len(voter_id) <= 64
