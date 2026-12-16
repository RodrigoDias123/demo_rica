# seed

A command line load generator for the vote service. It sends votes the way the page does, many at a time, and reports how many vote accepted. It is not part of any exercise: use it when you want traffic, for example to watch several vote replicas share the requests. Built with Typer and httpx2.

Every request goes out without a cookie, so vote gives each one a new voter ID and every vote counts.

## Commands

```
python -m seed votes [--url URL] [-a 2000] [-b 1000] [-c 50] [--mode form|api] [--timeout 10] [-q]
python -m seed ping  [--url URL] [--timeout 5]
python -m seed --help | --version
```

| Option | Default | Notes |
|--------|---------|-------|
| `--url`, `-u` | `http://localhost:8080/` | Address of the vote service, with the trailing slash. Also read from `VOTE_URL`. |
| `--a`, `-a` / `--b`, `-b` | 2000 / 1000 | Votes for each option, sent alternately. |
| `--concurrency`, `-c` | 50 | Requests in flight at the same time. |
| `--mode` | `form` | `form` posts `vote=a` to the URL, as the page does. `api` posts `{"vote": "a"}` to `/api/votes`. |
| `--timeout` | 10 (5 for `ping`) | Seconds to wait for each answer. |
| `--quiet`, `-q` | off | No progress bar, only the result table. |

`votes` prints the votes accepted per option, the failures grouped by reason (`HTTP 503`, `ConnectError` ...), the time and the request rate. It exits with status 1 when any vote failed. `ping` exits with status 1 when the service does not answer with a 2xx.

## Configuration

| Variable | Default | Notes |
|----------|---------|-------|
| `VOTE_URL` | `http://localhost:8080/` | Same as `--url`; the option wins. |
| `STUB_PORT` | `8080` | Read by `compose.yaml` and `scripts/dev.sh` only: the port the vote stub publishes. |

seed reads no `LOG_LEVEL`: it prints its progress and result to the terminal.

## Run it on its own

You need Python 3.12 or later and Docker.

```bash
cd app/seed
scripts/setup.sh                        # .venv with the pinned dependencies
scripts/dev.sh                          # starts the vote stub, sends 3000 votes, prints what the stub counted
scripts/dev.sh -a 100 -b 50 --mode api  # extra arguments go to "seed votes"
```

`compose.yaml` starts `vote-stub`, a small HTTP server (`stub/server.py`, standard library only) that accepts the same requests as vote and counts them in memory (`GET /counts`). Stop it with `docker compose down`.

Against the voting app, from your machine, point `--url` at a port it publishes, for example vote run by its own `scripts/dev.sh`, or the nginx of the session 03 challenge:

```bash
.venv/bin/python -m seed votes --url http://localhost:8080/
```

## Tests and lint

```bash
scripts/test.sh           # pytest with coverage, fails under 80%; extra arguments go to pytest
scripts/lint.sh           # ruff format --check and ruff check; changes nothing
scripts/format.sh         # ruff format and ruff check --fix
```

The tests use a fake vote service (`tests/fakes.py`) behind `httpx2.MockTransport`, so they need neither Docker nor a network. With `-k` or a single file, only the selected tests count and the coverage check fails.

## Dependencies

`pyproject.toml` lists the direct dependencies. `requirements.txt` (runtime) and `requirements-dev.txt` (runtime and tests) pin every package. After changing `pyproject.toml`, regenerate both with `scripts/lock.sh` (needs [uv](https://docs.astral.sh/uv/)) and commit the three files. The version in `pyproject.toml` and in `seed/__init__.py` must match; a test checks it.

## Layout

```
seed/
  __main__.py     python -m seed
  cli.py          the Typer app: votes, ping, --version
  load.py         the vote plan, the HTTP client and the concurrent sender
tests/            unit tests, shared fakes in fakes.py
stub/server.py    stand-in for the vote service
scripts/          setup, dev, test, lint, format, lock
compose.yaml      the stub, for local development
```

## Packaging notes

seed is not deployed and has no image. To run it inside a container network instead of from your machine:

- Install: `pip install -r requirements.txt`.
- The code is the `seed/` folder; no build step.
- Start command: `python -m seed votes`, from the folder that contains `seed/`, with `VOTE_URL` set to the address of vote on that network (for example `http://vote:8080/`).
- Port: none. It exits when the votes are sent.
