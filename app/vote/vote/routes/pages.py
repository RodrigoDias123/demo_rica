"""The voting page, for browsers and for the load generator in app/seed."""

import logging
import socket
from pathlib import Path
from typing import Annotated

from fastapi import APIRouter, Form, Request
from fastapi.responses import HTMLResponse
from fastapi.templating import Jinja2Templates

from vote.config import Settings
from vote.dependencies import QueueDep, SettingsDep, VoterIdDep, remember_voter
from vote.votes import Choice, QueueUnavailableError

logger = logging.getLogger(__name__)

router = APIRouter(tags=["page"])
templates = Jinja2Templates(directory=Path(__file__).parent.parent / "templates")
HOSTNAME = socket.gethostname()

QUEUE_DOWN_MESSAGE = "Your vote could not be recorded. Try again in a moment."


def render(
    request: Request,
    settings: Settings,
    voter_id: str,
    vote: Choice | None = None,
    error: str | None = None,
    status_code: int = 200,
) -> HTMLResponse:
    response = templates.TemplateResponse(
        request,
        "index.html",
        {
            "option_a": settings.option_a,
            "option_b": settings.option_b,
            "app_version": settings.app_version,
            "hostname": HOSTNAME,
            "vote": vote,
            "error": error,
        },
        status_code=status_code,
    )
    remember_voter(response, voter_id)
    return response


@router.get("/", response_class=HTMLResponse)
async def show_page(request: Request, settings: SettingsDep, voter_id: VoterIdDep) -> HTMLResponse:
    return render(request, settings, voter_id)


@router.post("/", response_class=HTMLResponse)
async def vote_from_form(
    request: Request,
    settings: SettingsDep,
    queue: QueueDep,
    voter_id: VoterIdDep,
    vote: Annotated[Choice, Form()],
) -> HTMLResponse:
    try:
        await queue.push(voter_id, vote)
    except QueueUnavailableError as exc:
        logger.warning("Could not queue vote: %s", exc)
        return render(request, settings, voter_id, error=QUEUE_DOWN_MESSAGE, status_code=503)
    logger.info("Received vote for %s", vote)
    return render(request, settings, voter_id, vote=vote)
