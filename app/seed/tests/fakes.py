"""Test doubles shared by the tests."""

import json
from urllib.parse import parse_qs

import httpx2


class FakeVote:
    """A vote service that records what it receives.

    Answers ``status`` to every request, except every ``fail_every``-th
    request, which gets ``fail_status``. Use it as the handler of an
    ``httpx2.MockTransport``.
    """

    def __init__(self, status: int = 200, fail_every: int = 0, fail_status: int = 503) -> None:
        self.requests: list[httpx2.Request] = []
        self.status = status
        self.fail_every = fail_every
        self.fail_status = fail_status

    def __call__(self, request: httpx2.Request) -> httpx2.Response:
        self.requests.append(request)
        if self.fail_every and len(self.requests) % self.fail_every == 0:
            return httpx2.Response(self.fail_status)
        return httpx2.Response(self.status, headers={"set-cookie": "voter_id=abc; Path=/"})

    def votes(self) -> list[str]:
        """The votes received, in the order they arrived."""
        result = []
        for request in self.requests:
            if request.url.path == "/api/votes":
                result.append(json.loads(request.content)["vote"])
            else:
                result.append(parse_qs(request.content.decode())["vote"][0])
        return result
