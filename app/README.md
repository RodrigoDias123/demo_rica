# Voting app

The application you package, run and deploy in every exercise of this module. It started as a copy of Docker's [example-voting-app](https://github.com/dockersamples/example-voting-app) (Apache-2.0, see [LICENSE](LICENSE)); every service has since been rewritten (see the end of this file).

There are no Dockerfiles, and no Compose files that run the services. Writing them is the work of the exercises. Each service has a `compose.yaml` that starts only what it depends on (Redis, PostgreSQL), so you can run and change one service on your machine without the others.

```
 browser ──> vote ──> redis ──> worker ──> db (PostgreSQL) <── result <── browser
```

| Service | Folder | Built with | What it does | Listens on |
|---------|--------|------------|--------------|------------|
| vote | [`vote/`](vote/README.md) | Python 3.12+, FastAPI, uvicorn | Voting page and JSON API. Pushes each vote to the Redis list `votes`. | 8080 (the port you give uvicorn) |
| result | [`result/`](result/README.md) | Node.js 22+, Next.js | Page with the live results, read from PostgreSQL every second. | `PORT`, 8080 |
| worker | [`worker/`](worker/README.md) | Go 1.26+ | Moves votes from Redis to the `votes` table in PostgreSQL. | none |
| redis | none | official `redis` image | Queue between vote and worker. | 6379 |
| db | none | official `postgres` image | Stores the votes. | 5432 |

[`seed/`](seed/README.md) is a command line load generator for the vote service, built with Typer (`python -m seed votes`). It is not part of any exercise; use it when you want traffic, for example to see several vote replicas answer.

Every service follows the same rules, listed in [CONVENTIONS.md](CONVENTIONS.md): the same README sections, the same scripts, a `compose.yaml` for its dependencies only, unit tests that need neither Docker nor the other services, and at least 80% coverage.

| Script | What it does |
|--------|--------------|
| `scripts/setup.sh` | Installs the pinned dependencies (`.venv`, `node_modules` or Go modules). |
| `scripts/dev.sh` | Loads `.env` (copy `.env.example`), starts the dependencies with `docker compose up -d --wait`, then runs the service. For seed: starts a stand-in for vote and sends votes to it. |
| `scripts/test.sh` | Runs the unit tests with coverage; fails under 80%. |
| `scripts/lint.sh` | Checks formatting, lint rules and, for result, types. Changes nothing. |
| `scripts/format.sh` | Fixes what the formatter and the linter can fix. |

`scripts/check.sh` in this folder runs `lint.sh` and `test.sh` in every service.

## Configuration

| Variable | Used by | Default | Notes |
|----------|---------|---------|-------|
| `OPTION_A`, `OPTION_B` | vote, result | `Cats`, `Dogs` | The two options. Give both services the same values. |
| `APP_VERSION` | vote | `dev` | Shown at the bottom of the page, next to the container ID. Set it at build time with `ARG` so each image shows its own version. |
| `REDIS_HOST`, `REDIS_PORT` | vote, worker | `redis`, `6379` | |
| `REDIS_PASSWORD` | vote, worker | none | Only when Redis is started with a password. |
| `PGHOST`, `PGPORT`, `PGDATABASE`, `PGUSER` | result, worker | `localhost`, `5432`, the user name, the OS user | Standard PostgreSQL variables, the same ones `psql` reads. |
| `PGPASSWORD` | result, worker | none | |
| `PORT` | result | `8080` | The standalone Next.js server defaults to 3000; set `PORT=8080` in the image. |
| `LOG_LEVEL` | vote, worker | `info` | `debug`, `info`, `warn` or `error`. worker also reads `LOG_FORMAT` (`json` or `text`). |

Credentials (`PGPASSWORD`, `REDIS_PASSWORD`) are secrets. Everything else is configuration.

## Starting order and health checks

Each service can start before the ones it depends on:

- vote serves its page without Redis. Only a vote needs Redis, and it fails with a 503 while Redis is down.
- result serves its page without PostgreSQL. `/api/results` answers 503 until it connects, and the page shows "Waiting for the database" meanwhile. Until the worker creates the `votes` table, it shows no votes.
- worker retries Redis and PostgreSQL every second. It creates the `votes` table when it first connects. If PostgreSQL goes down while it is processing, it puts the vote back in Redis and tries again.

| Service | Liveness (the process answers) | Readiness (its dependency answers) |
|---------|-------------------------------|-----------------------------------|
| vote | `GET /healthz` | `GET /readyz` (Redis) |
| result | `GET /healthz` | `GET /readyz` (PostgreSQL) |

worker has no HTTP port. It logs every vote it saves, and stops cleanly on `SIGTERM`.

## Running a service without containers

To try one service before you write a Dockerfile, from its folder:

```bash
cd app/vote        # or app/result, app/worker
scripts/setup.sh
scripts/dev.sh     # http://localhost:8080 for vote and result
```

Each `compose.yaml` has its own project name and publishes Redis on 6379 and PostgreSQL on 5432. To run several services together on your machine, start the dependencies of one of them only (for example `docker compose up -d` in `worker/`, which starts both Redis and PostgreSQL), and stop the others, or change their ports in `.env`.

## Changes from upstream

Based on commit `63e9150` of dockersamples/example-voting-app.

- Removed every Dockerfile, the Compose and Swarm files, `k8s-specifications/`, `healthchecks/`, the result tests and the CI workflows.
- `vote/` rewritten with FastAPI (it was Flask): the same page and form, plus a JSON API (`/api/options`, `/api/votes`), OpenAPI documentation at `/docs`, health endpoints, settings validated with pydantic-settings, and unit tests.
- `result/` rewritten with Next.js and TypeScript (it was Express, socket.io and AngularJS). The page polls `/api/results` every second instead of keeping a socket open. Unit tests with Vitest.
- `worker/` rewritten in Go (it was C#/.NET), with the standard layout (`cmd/`, `internal/`), structured logs (`log/slog`), validation of each message, configuration checked at start, an upsert instead of insert-then-update, a clean stop on `SIGTERM`, and unit tests.
- `seed-data/` renamed to `seed/` and rewritten as a Typer command line tool (it was `ab`, a shell script and a Dockerfile).
- Each service has a README, scripts, a `compose.yaml` for its dependencies and an `.env.example`, following [CONVENTIONS.md](CONVENTIONS.md).
