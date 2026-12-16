"""Sends votes to the vote service concurrently and counts the answers."""

import asyncio
import time
from collections import Counter
from collections.abc import Callable
from dataclasses import dataclass, field
from enum import StrEnum
from http.cookiejar import CookieJar, DefaultCookiePolicy
from typing import Literal
from urllib.parse import urljoin

import httpx2

Choice = Literal["a", "b"]


class Mode(StrEnum):
    """How each vote is sent."""

    FORM = "form"  # POST / with vote=a, like the voting page
    API = "api"  # POST /api/votes with {"vote": "a"}


@dataclass
class Report:
    accepted: Counter[Choice] = field(default_factory=Counter)
    failed: Counter[str] = field(default_factory=Counter)
    elapsed: float = 0.0

    @property
    def total(self) -> int:
        return self.accepted.total() + self.failed.total()

    @property
    def rate(self) -> float:
        return self.total / self.elapsed if self.elapsed > 0 else 0.0


def build_plan(votes_a: int, votes_b: int) -> list[Choice]:
    """The votes to send, alternating while both options have votes left so
    the totals grow at the same pace."""
    if votes_a < 0 or votes_b < 0:
        raise ValueError("vote counts must not be negative")
    plan: list[Choice] = []
    for i in range(max(votes_a, votes_b)):
        if i < votes_a:
            plan.append("a")
        if i < votes_b:
            plan.append("b")
    return plan


def new_client(timeout: float, transport: httpx2.AsyncBaseTransport | None = None) -> httpx2.AsyncClient:
    """An HTTP client that never stores cookies, so the vote service gives
    every request a new voter ID and every vote counts."""
    no_cookies = CookieJar(policy=DefaultCookiePolicy(allowed_domains=[]))
    return httpx2.AsyncClient(timeout=timeout, cookies=no_cookies, transport=transport)


async def send_vote(client: httpx2.AsyncClient, url: str, vote: Choice, mode: Mode) -> None:
    if mode is Mode.API:
        response = await client.post(urljoin(url, "/api/votes"), json={"vote": vote})
    else:
        response = await client.post(url, data={"vote": vote})
    response.raise_for_status()


def failure_reason(exc: Exception) -> str:
    if isinstance(exc, httpx2.HTTPStatusError):
        return f"HTTP {exc.response.status_code}"
    return type(exc).__name__


async def send_votes(
    client: httpx2.AsyncClient,
    url: str,
    plan: list[Choice],
    *,
    concurrency: int = 50,
    mode: Mode = Mode.FORM,
    on_sent: Callable[[], None] | None = None,
) -> Report:
    """Send every vote in the plan with at most ``concurrency`` requests in
    flight. Failures are counted, not raised."""
    if concurrency < 1:
        raise ValueError("concurrency must be at least 1")

    report = Report()
    pending: asyncio.Queue[Choice] = asyncio.Queue()
    for vote in plan:
        pending.put_nowait(vote)

    async def worker() -> None:
        while not pending.empty():
            vote = pending.get_nowait()
            try:
                await send_vote(client, url, vote, mode)
            except httpx2.HTTPError as exc:
                report.failed[failure_reason(exc)] += 1
            else:
                report.accepted[vote] += 1
            if on_sent:
                on_sent()

    start = time.perf_counter()
    async with asyncio.TaskGroup() as group:
        for _ in range(min(concurrency, len(plan))):
            group.create_task(worker())
    report.elapsed = time.perf_counter() - start
    return report
