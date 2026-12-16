"""FastAPI dependencies shared by the routes."""

from typing import Annotated

from fastapi import Depends, Request, Response

from vote.config import Settings
from vote.votes import VOTER_COOKIE, VoteQueue, voter_id_or_new


def get_settings(request: Request) -> Settings:
    return request.app.state.settings


def get_queue(request: Request) -> VoteQueue:
    return request.app.state.queue


def get_voter_id(request: Request) -> str:
    return voter_id_or_new(request.cookies.get(VOTER_COOKIE))


def remember_voter(response: Response, voter_id: str) -> None:
    response.set_cookie(VOTER_COOKIE, voter_id, httponly=True, samesite="lax")


SettingsDep = Annotated[Settings, Depends(get_settings)]
QueueDep = Annotated[VoteQueue, Depends(get_queue)]
VoterIdDep = Annotated[str, Depends(get_voter_id)]
