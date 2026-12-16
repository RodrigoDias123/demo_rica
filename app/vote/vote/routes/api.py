"""JSON API. The interactive documentation is served at /docs."""

import logging

from fastapi import APIRouter, HTTPException, Response, status

from vote.dependencies import QueueDep, SettingsDep, VoterIdDep, remember_voter
from vote.votes import QueueUnavailableError, VoteIn, VoteOut

logger = logging.getLogger(__name__)

router = APIRouter(prefix="/api", tags=["api"])


@router.get("/options")
async def get_options(settings: SettingsDep) -> dict[str, str]:
    """The two options people vote between."""
    return {"a": settings.option_a, "b": settings.option_b}


@router.post("/votes", status_code=status.HTTP_202_ACCEPTED)
async def cast_vote(body: VoteIn, response: Response, queue: QueueDep, voter_id: VoterIdDep) -> VoteOut:
    """Queue a vote. A voter who votes again replaces their earlier vote.

    Returns 202 because the vote is queued, not yet stored: the worker
    stores it shortly after.
    """
    try:
        await queue.push(voter_id, body.vote)
    except QueueUnavailableError as exc:
        logger.warning("Could not queue vote: %s", exc)
        raise HTTPException(status.HTTP_503_SERVICE_UNAVAILABLE, "Vote queue unavailable") from exc
    logger.info("Received vote for %s", body.vote)
    remember_voter(response, voter_id)
    return VoteOut(voter_id=voter_id, vote=body.vote)
