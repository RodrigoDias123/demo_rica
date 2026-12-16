# vote

The page where people vote between two options, and a JSON API that does the same. Each vote goes to the Redis list `votes` as `{"voter_id": "...", "vote": "a"}`, where the worker picks it up and stores it in PostgreSQL. Built with FastAPI and served by uvicorn.

## Endpoints

| Method and path | What it does | Status codes |
|-----------------|--------------|--------------|
| `GET /` | The voting page. Loads without Redis. | 200 |
| `POST /` | Vote from the page's form (`vote=a` or `vote=b`). Shows the page with the choice marked. | 200, 422 for another value, 503 when Redis is down |
| `GET /api/options` | The two options, `{"a": "Cats", "b": "Dogs"}`. | 200 |
| `POST /api/votes` | Vote with JSON, `{"vote": "a"}`. Returns `{"voter_id": "...", "vote": "a"}`. When Redis is down: `{"detail": "Vote queue unavailable"}`. | 202, 422, 503 |
| `GET /healthz` | Liveness: the process answers. Does not touch Redis. | 200 |
| `GET /readyz` | Readiness: Redis answers a `PING`. Otherwise `{"status": "unavailable", "reason": "redis"}`. | 200, 503 |
| `GET /docs` | Interactive API documentation; the OpenAPI document is at `/openapi.json`. | 200 |

The voter is identified by the `voter_id` cookie. A request without it gets a new random ID, and a voter who votes again replaces their earlier vote. `POST /api/votes` answers 202 because the vote is queued, not yet stored.

## Configuration

Every setting is an environment variable, read at start. An empty variable counts as unset, and an invalid value stops the service with a message that names it.

| Variable | Default | Notes |
|----------|---------|-------|
| `OPTION_A`, `OPTION_B` | `Cats`, `Dogs` | The two options. Must match result. |
| `APP_VERSION` | `dev` | Shown at the bottom of the page, next to the container ID. |
| `REDIS_HOST` | `redis` | |
| `REDIS_PORT` | `6379` | 1 to 65535. |
| `REDIS_PASSWORD` | none | Secret. Only when Redis requires a password. |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`, in any case. |

The port is not a setting of the app: it is the `--port` given to uvicorn. `scripts/dev.sh` uses `PORT`, default 8080.

## Run it on its own

You need Python 3.12 or later and Docker.

```bash
cd app/vote
scripts/setup.sh          # .venv with the pinned dependencies
cp .env.example .env      # optional, edit to change options, ports or the password
scripts/dev.sh            # starts Redis with Docker Compose, then vote with reload
```

Open http://localhost:8080 and vote. `compose.yaml` only starts Redis; when `REDIS_PASSWORD` is set in `.env`, Redis requires it. The votes wait in the Redis list, because the worker is not running:

```bash
curl -s -X POST localhost:8080/api/votes -H 'content-type: application/json' -d '{"vote": "b"}'
docker compose exec redis redis-cli lrange votes 0 -1
```

Stop it with `docker compose down -v`.

## Tests and lint

```bash
scripts/test.sh           # pytest with coverage, fails under 80%; extra arguments go to pytest
scripts/lint.sh           # ruff format --check and ruff check; changes nothing
scripts/format.sh         # ruff format and ruff check --fix
```

The tests replace Redis with an in-memory fake (`tests/fakes.py`) or with fakeredis, so they need neither Docker nor a network. With `-k` or a single file, only the selected tests count and the coverage check fails.

## Dependencies

`pyproject.toml` lists the direct dependencies. `requirements.txt` (runtime) and `requirements-dev.txt` (runtime and tests) pin every package, so `pip install -r requirements.txt` installs the same versions everywhere. After changing `pyproject.toml`, regenerate both with `scripts/lock.sh` (needs [uv](https://docs.astral.sh/uv/)) and commit the three files.

## Layout

```
vote/
  main.py           create_app(): settings, Redis queue, routes; app = create_app() for uvicorn
  config.py         Settings, read from the environment
  votes.py          vote models, RedisVoteQueue, voter IDs
  dependencies.py   FastAPI dependencies (settings, queue, voter ID)
  routes/
    pages.py        GET / and POST /
    api.py          /api/options and /api/votes
    health.py       /healthz and /readyz
  templates/        the page
  static/           its stylesheet
tests/              unit tests, shared fakes in fakes.py
scripts/            setup, dev, test, lint, format, lock
compose.yaml        Redis for local development
```

## Packaging notes

- Install: `pip install -r requirements.txt`. It needs only `requirements.txt`, so it can run before the code is copied.
- The code is the `vote/` folder. It needs no build step and no files outside that folder at run time.
- Start command: `uvicorn vote.main:app --host 0.0.0.0 --port 8080`, from the folder that contains `vote/`. `--workers N` runs N processes.
- Port: 8080, the one given to uvicorn.
- Stop signal: SIGTERM, handled by uvicorn as a clean stop.
