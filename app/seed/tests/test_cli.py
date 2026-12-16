import subprocess
import sys
import tomllib
from collections.abc import Callable
from pathlib import Path

import pytest
from typer.testing import CliRunner

from seed import __version__, cli
from tests.fakes import FakeVote

runner = CliRunner()

Serve = Callable[[FakeVote], FakeVote]


def test_help_lists_the_commands() -> None:
    result = runner.invoke(cli.app, ["--help"])

    assert result.exit_code == 0
    assert "votes" in result.output
    assert "ping" in result.output


def test_version_matches_pyproject() -> None:
    pyproject = tomllib.loads((Path(__file__).parent.parent / "pyproject.toml").read_text())

    result = runner.invoke(cli.app, ["--version"])

    assert result.exit_code == 0
    assert result.output.strip() == f"seed {pyproject['project']['version']}" == f"seed {__version__}"


def test_runs_as_a_module() -> None:
    result = subprocess.run(
        [sys.executable, "-m", "seed", "--help"],
        capture_output=True,
        text=True,
        check=False,
        cwd=Path(__file__).parent.parent,
    )

    assert result.returncode == 0
    assert "votes" in result.stdout


def test_votes_sends_the_requested_counts(serve: Serve) -> None:
    fake = serve(FakeVote())

    result = runner.invoke(cli.app, ["votes", "--url", "http://vote:8080/", "-a", "4", "-b", "2", "-q"])

    assert result.exit_code == 0, result.output
    assert sorted(fake.votes()) == ["a"] * 4 + ["b"] * 2
    assert "Sending 6 votes to http://vote:8080/" in result.output


def test_votes_reads_the_url_from_vote_url(serve: Serve, monkeypatch: pytest.MonkeyPatch) -> None:
    fake = serve(FakeVote())
    monkeypatch.setenv("VOTE_URL", "http://from-env:9000/")

    result = runner.invoke(cli.app, ["votes", "-a", "1", "-b", "0", "-q"])

    assert result.exit_code == 0, result.output
    assert str(fake.requests[0].url) == "http://from-env:9000/"


def test_votes_api_mode(serve: Serve) -> None:
    fake = serve(FakeVote(status=202))

    result = runner.invoke(cli.app, ["votes", "-a", "1", "-b", "1", "--mode", "api", "-q"])

    assert result.exit_code == 0, result.output
    assert {r.url.path for r in fake.requests} == {"/api/votes"}


def test_votes_exits_1_when_votes_fail(serve: Serve) -> None:
    serve(FakeVote(status=503))

    result = runner.invoke(cli.app, ["votes", "-a", "2", "-b", "0", "-q"])

    assert result.exit_code == 1
    assert "HTTP 503" in result.output


def test_votes_with_progress_bar(serve: Serve) -> None:
    serve(FakeVote())

    result = runner.invoke(cli.app, ["votes", "-a", "3", "-b", "3"])

    assert result.exit_code == 0, result.output
    assert "Accepted for a" in result.output


def test_votes_rejects_negative_counts() -> None:
    result = runner.invoke(cli.app, ["votes", "-a", "-1"])

    assert result.exit_code == 2


def test_ping_reports_the_status(serve: Serve) -> None:
    serve(FakeVote())

    result = runner.invoke(cli.app, ["ping", "--url", "http://vote:8080/"])

    assert result.exit_code == 0
    assert "answered 200" in result.output


def test_ping_exits_1_when_vote_is_down(serve: Serve) -> None:
    serve(FakeVote(status=500))

    result = runner.invoke(cli.app, ["ping"])

    assert result.exit_code == 1
