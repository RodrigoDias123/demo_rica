# Conventions

Rules that every service in `app/` follows, so that moving from one to another needs no relearning. When a service breaks one of these rules, its README says why.

## What each service folder contains

```
<service>/
  README.md        same sections in the same order (see "Documentation")
  compose.yaml     the service's dependencies only, never the service itself
  .env.example     every variable the service and compose.yaml read, with local values
  scripts/         setup.sh, dev.sh, test.sh, lint.sh, format.sh (and language extras)
  tests/ or *_test.go
```

There is no `Dockerfile` and no `.dockerignore` in any service folder: writing them is the work of exercises 01 to 03. Each README ends with "Packaging notes", which lists the facts needed to write one (the start command, the port, the build output) and nothing more.

Each service works on its own: `scripts/dev.sh` starts its dependencies with Compose and runs it on your machine, and its unit tests run without Docker, a network or the other services.

## Contract between the services

| Item | Value |
|------|-------|
| Redis list | `votes`, each item `{"voter_id": "<hex>", "vote": "a" \| "b"}` |
| PostgreSQL table | `votes (id VARCHAR(255) NOT NULL UNIQUE, vote VARCHAR(255) NOT NULL)`, created by worker |
| HTTP port | 8080 for vote and result |
| Options | `OPTION_A`, `OPTION_B`, defaults `Cats`, `Dogs`, the same in vote and result |

## HTTP services (vote, result)

- `GET /healthz`: liveness. Answers `200 {"status": "ok"}` without touching any dependency.
- `GET /readyz`: readiness. `200 {"status": "ok"}` when the dependency answers, otherwise `503 {"status": "unavailable", "reason": "redis" | "postgres"}`.
- `GET /` serves the page and answers 200 even when the dependency is down.
- JSON endpoints live under `/api/`. Errors are `{"detail": "<message>"}` with the matching status code (422 invalid input, 503 dependency down). Responses never include a stack trace.

## Configuration

- Only environment variables, read at start (at run time, never at build time).
- Names: `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`; the libpq variables `PGHOST`, `PGPORT`, `PGDATABASE`, `PGUSER`, `PGPASSWORD`; `OPTION_A`, `OPTION_B`; `LOG_LEVEL`.
- `LOG_LEVEL` is `debug`, `info`, `warn` or `error`, in any case, default `info`.
- An empty variable counts as unset. An invalid value stops the service at start with a message that names the variable. The exception is result: it hands the `PG*` variables to the `pg` library unchanged, so a wrong value shows up as `503` on `/readyz` and in the log, not at start.
- Passwords have no default in the code and are marked "Secret" in the README and in `.env.example`.

## Scripts

Every script starts with:

```bash
#!/usr/bin/env bash
# <one line: what it does>
set -euo pipefail
cd "$(dirname "$0")/.."
```

| Script | Does |
|--------|------|
| `setup.sh` | Installs the exact dependency versions from the lock file. |
| `dev.sh` | Loads `.env` if present, runs `docker compose up -d --wait`, then runs the service with reload where the language allows. |
| `test.sh` | Runs the unit tests with coverage and fails under 80%. Extra arguments go to the test runner. |
| `lint.sh` | Checks formatting and lint rules (and types, for TypeScript). Changes nothing. |
| `format.sh` | Rewrites the files the formatter and the linter can fix. |

Language extras: `lock.sh` (Python, regenerates the pinned requirements), `build.sh` (Go and Next.js, builds what the image will run). `app/scripts/check.sh` runs `lint.sh` and `test.sh` in every service.

## Compose files

- `name: <service>-deps`, images at the versions in `images.txt`, one healthcheck per service with `interval: 5s`, `timeout: 3s`, `retries: 10`, `start_period: 5s`.
- Redis starts with `--requirepass` only when `REDIS_PASSWORD` is set. PostgreSQL takes its user, password and database from the `PG*` variables, defaults `postgres`, with a named volume on `/var/lib/postgresql`.
- Published ports come from the same variables the service reads (`REDIS_PORT`, `PGPORT`), so `.env` changes both at once.

## Code style

| | Python (vote, seed) | TypeScript (result) | Go (worker) |
|-|---------------------|---------------------|-------------|
| Version | 3.12 or later | Node.js 22 or later | Go 1.26 or later |
| Formatter | `ruff format` | Prettier | `gofmt` |
| Linter | `ruff check`, same rule set in both projects | ESLint (`eslint-config-next`), `tsc --noEmit` | `go vet`, golangci-lint when installed |
| Line length | 110 | 100 | gofmt decides |
| Dependencies | `pyproject.toml`; `requirements.txt` and `requirements-dev.txt` pinned with `uv pip compile` | `package.json` and `package-lock.json` | `go.mod` and `go.sum` |
| Package | `vote/`, `seed/`; run with `uvicorn vote.main:app`, `python -m seed` | Next.js App Router: `app/`, `components/`, `lib/` | `cmd/worker`, `internal/...` |
| HTTP client and test doubles | httpx2, fakeredis | `fetch`, mocked `pg` | go-redis, pgx, miniredis |

`app/.editorconfig` sets indentation and line endings for every editor.

## Tests

- Unit tests are mandatory for every module with logic. A new module comes with its tests.
- They need no Docker, no network and no other service: Redis is replaced by fakeredis or miniredis, HTTP by `httpx2.MockTransport` or mocked `fetch`, PostgreSQL by a mocked `pg` pool or pgxmock.
- One test file per module: `tests/test_<module>.py`, `tests/<module>.test.ts(x)`, `<file>_test.go` next to the code.
- Test names say the behaviour they check (`test_form_shows_an_error_when_redis_is_down`, `TestRequeuePutsTheMessageFirst`).
- Shared fakes live in one place per service: `tests/fakes.py` (fixtures in `tests/conftest.py`), `tests/helpers.ts`, or a fake type in the package's `_test.go` file.
- Minimum coverage 80%, enforced by `test.sh` over the whole suite. Running only some tests (`-k`, `-run`, a file name) fails the coverage check; that is expected.

## Documentation

Every README has these sections, in this order, in English:

1. `# <service>` and one paragraph: what it does and where it sits in the flow.
2. `## Endpoints` (vote, result), `## What it does` (worker) or `## Commands` (seed).
3. `## Configuration`: a table `Variable | Default | Notes`.
4. `## Run it on its own`
5. `## Tests and lint`
6. `## Dependencies`
7. `## Layout`
8. `## Packaging notes`
