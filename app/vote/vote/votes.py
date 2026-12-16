"""Votes and the Redis queue they go to.

Each vote is pushed to the Redis list ``votes`` as JSON,
``{"voter_id": "...", "vote": "a"}``. The worker pops it from there and
stores it in PostgreSQL.
"""

import json
import secrets
from typing import Literal, Protocol

from pydantic import BaseModel
from redis.asyncio import Redis
from redis.exceptions import RedisError

from vote.config import Settings

VOTES_KEY = "votes"
VOTER_COOKIE = "voter_id"
MAX_VOTER_ID_LENGTH = 64

Choice = Literal["a", "b"]


class VoteIn(BaseModel):
    vote: Choice


class VoteOut(BaseModel):
    voter_id: str
    vote: Choice


class QueueUnavailableError(Exception):
    """The vote could not be queued because Redis did not answer."""


class VoteQueue(Protocol):
    async def push(self, voter_id: str, vote: Choice) -> None: ...

    async def ping(self) -> bool: ...

    async def close(self) -> None: ...


class RedisVoteQueue:
    def __init__(self, client: Redis) -> None:
        self._client = client

    @classmethod
    def from_settings(cls, settings: Settings) -> "RedisVoteQueue":
        password = settings.redis_password.get_secret_value() if settings.redis_password else None
        client = Redis(
            host=settings.redis_host,
            port=settings.redis_port,
            password=password,
            db=0,
            socket_timeout=settings.redis_timeout,
            socket_connect_timeout=settings.redis_timeout,
        )
        return cls(client)

    async def push(self, voter_id: str, vote: Choice) -> None:
        data = json.dumps({"voter_id": voter_id, "vote": vote})
        try:
            await self._client.rpush(VOTES_KEY, data)
        except RedisError as exc:
            raise QueueUnavailableError(str(exc)) from exc

    async def ping(self) -> bool:
        try:
            return bool(await self._client.ping())
        except RedisError:
            return False

    async def close(self) -> None:
        await self._client.aclose()


def voter_id_or_new(cookie: str | None) -> str:
    """Return the voter ID from the cookie, or a new random one when the
    cookie is missing or not a short hex string."""
    if cookie and len(cookie) <= MAX_VOTER_ID_LENGTH and all(c in "0123456789abcdef" for c in cookie):
        return cookie
    return secrets.token_hex(8)
