"""Command line interface. Run ``seed --help``."""

import asyncio
from typing import Annotated

import httpx2
import typer
from rich.console import Console
from rich.progress import BarColumn, MofNCompleteColumn, Progress, TextColumn, TimeElapsedColumn
from rich.table import Table

from seed import __version__
from seed.load import Choice, Mode, Report, build_plan, new_client, send_votes

app = typer.Typer(
    help="Load generator for the vote service of the voting app.",
    no_args_is_help=True,
    add_completion=False,
)
console = Console()
errors = Console(stderr=True)

# Tests replace this to send requests to a fake vote service.
transport: httpx2.AsyncBaseTransport | None = None

UrlOption = Annotated[
    str,
    typer.Option(
        "--url", "-u", envvar="VOTE_URL", help="Address of the vote service, with the trailing slash."
    ),
]
TimeoutOption = Annotated[float, typer.Option(min=0.1, help="Seconds to wait for each answer.")]


def version_callback(value: bool) -> None:
    if value:
        console.print(f"seed {__version__}")
        raise typer.Exit()


@app.callback()
def main(
    version: Annotated[
        bool, typer.Option("--version", callback=version_callback, is_eager=True, help="Show the version.")
    ] = False,
) -> None:
    """Load generator for the vote service of the voting app."""


@app.command()
def votes(
    url: UrlOption = "http://localhost:8080/",
    votes_a: Annotated[int, typer.Option("--a", "-a", min=0, help="Votes for option a.")] = 2000,
    votes_b: Annotated[int, typer.Option("--b", "-b", min=0, help="Votes for option b.")] = 1000,
    concurrency: Annotated[int, typer.Option("--concurrency", "-c", min=1, help="Requests in flight.")] = 50,
    mode: Annotated[Mode, typer.Option(help="form posts like the page; api uses /api/votes.")] = Mode.FORM,
    timeout: TimeoutOption = 10.0,
    quiet: Annotated[bool, typer.Option("--quiet", "-q", help="No progress bar.")] = False,
) -> None:
    """Send votes to the vote service. Each vote comes from a new voter.

    Exits with status 1 when any vote fails.
    """
    plan = build_plan(votes_a, votes_b)
    console.print(f"Sending {len(plan)} votes to {url} ({mode} mode, {concurrency} at a time)")

    report = asyncio.run(_run(url, plan, concurrency, mode, timeout, quiet))
    print_report(report)
    if report.failed:
        raise typer.Exit(code=1)


async def _run(
    url: str, plan: list[Choice], concurrency: int, mode: Mode, request_timeout: float, quiet: bool
) -> Report:
    async with new_client(request_timeout, transport) as client:
        if quiet:
            return await send_votes(client, url, plan, concurrency=concurrency, mode=mode)
        with Progress(
            TextColumn("Votes"), BarColumn(), MofNCompleteColumn(), TimeElapsedColumn(), console=console
        ) as progress:
            task = progress.add_task("votes", total=len(plan))
            return await send_votes(
                client, url, plan, concurrency=concurrency, mode=mode, on_sent=lambda: progress.advance(task)
            )


def print_report(report: Report) -> None:
    table = Table(title="Result", show_header=False)
    table.add_row("Accepted for a", str(report.accepted["a"]))
    table.add_row("Accepted for b", str(report.accepted["b"]))
    for reason, count in sorted(report.failed.items()):
        table.add_row(f"Failed ({reason})", str(count), style="red")
    table.add_row("Time", f"{report.elapsed:.2f} s")
    table.add_row("Requests per second", f"{report.rate:.0f}")
    console.print(table)


@app.command()
def ping(url: UrlOption = "http://localhost:8080/", timeout: TimeoutOption = 5.0) -> None:
    """Check that the vote service answers. Exits with status 1 when it does not."""
    try:
        with httpx2.Client(timeout=timeout, transport=_sync_transport()) as client:
            response = client.get(url)
        response.raise_for_status()
    except httpx2.HTTPError as exc:
        errors.print(f"{url} did not answer: {exc}")
        raise typer.Exit(code=1) from exc
    console.print(f"{url} answered {response.status_code}")


def _sync_transport() -> httpx2.BaseTransport | None:
    # httpx2.MockTransport works for both sync and async clients.
    return transport if isinstance(transport, httpx2.BaseTransport) else None
