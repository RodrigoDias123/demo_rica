"""Test doubles shared by the tests."""

from vote.votes import Choice, QueueUnavailableError


class FakeQueue:
    """In-memory stand-in for RedisVoteQueue. Set ``available = False`` to
    behave as if Redis were down."""

    def __init__(self) -> None:
        self.votes: list[tuple[str, Choice]] = []
        self.available = True
        self.closed = False

    async def push(self, voter_id: str, vote: Choice) -> None:
        if not self.available:
            raise QueueUnavailableError("connection refused")
        self.votes.append((voter_id, vote))

    async def ping(self) -> bool:
        return self.available

    async def close(self) -> None:
        self.closed = True
