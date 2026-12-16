# worker

Moves votes from the Redis list `votes`, where the vote service puts them, to the PostgreSQL table `votes`, where the result service reads them. Written in Go. It has no HTTP port.

## What it does

1. Takes one message at a time from the list with `BLPOP votes 1`: it waits up to one second for a message, then checks again.
2. Checks the message. It must be JSON like `{"voter_id": "...", "vote": "a"}`, with a non-empty `voter_id` and a `vote` of `a` or `b`.
3. Writes the vote to the table, one row per voter. A voter who votes again changes their row:

   ```sql
   CREATE TABLE IF NOT EXISTS votes (
     id   VARCHAR(255) NOT NULL UNIQUE,
     vote VARCHAR(255) NOT NULL
   );
   INSERT INTO votes (id, vote) VALUES ($1, $2)
   ON CONFLICT (id) DO UPDATE SET vote = EXCLUDED.vote;
   ```

   The worker creates the table when it starts.

When something fails:

- Redis or PostgreSQL is not reachable at start: the worker logs a warning and tries again every second, so it can start before them. If PostgreSQL answers but creating the table fails (for example, the user may not create tables), the worker exits with code 1.
- A message is invalid: it is logged and dropped.
- PostgreSQL fails while saving: the worker puts the message back at the front of the list (`LPUSH`), waits one second and tries again, so the vote is not lost.
- Redis fails while reading: the worker logs it and tries again after one second.
- SIGINT (Ctrl-C) or SIGTERM: the worker finishes the current message, stops within about a second and logs `stopped`. A vote being saved when the signal arrives goes back to Redis first. A second Ctrl-C kills it at once.

Because the write is an upsert, saving the same message twice gives the same result.

## Configuration

Every setting is an environment variable. An empty variable counts as unset.

| Variable | Default | Notes |
|----------|---------|-------|
| `REDIS_HOST` | `redis` | |
| `REDIS_PORT` | `6379` | |
| `REDIS_PASSWORD` | none | Secret. Only when Redis requires a password. |
| `PGHOST` | local Unix socket, then `localhost` | Read by the pgx driver, like the other `PG*` variables. |
| `PGPORT` | `5432` | |
| `PGUSER` | the current OS user | |
| `PGPASSWORD` | none | Secret. |
| `PGDATABASE` | the value of `PGUSER` | |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`, in any case. |
| `LOG_FORMAT` | `json` | `json` or `text`. |

pgx also reads the other libpq variables, such as `PGSSLMODE`. An invalid `REDIS_PORT`, `LOG_LEVEL` or `LOG_FORMAT` stops the worker at start with exit code 1 and a message that names the variable.

Logs go to standard output, one line per event, with fields such as `voter_id`, `vote` and `err`.

## Run it on its own

You need Go 1.26 or later and Docker.

```bash
cd app/worker
scripts/setup.sh          # downloads the Go modules
cp .env.example .env      # optional, edit to change ports or passwords
scripts/dev.sh            # starts Redis and PostgreSQL with Docker Compose, then the worker
```

`scripts/dev.sh` points the worker at `localhost` with the Compose defaults and sets `LOG_FORMAT=text`, which is easier to read in a terminal. Values in `.env` take precedence.

In a second terminal, push a vote and check that it reached PostgreSQL:

```bash
docker compose exec redis redis-cli rpush votes '{"voter_id":"x","vote":"a"}'
docker compose exec db psql -U postgres -c 'SELECT * FROM votes;'
```

If `REDIS_PASSWORD` is set in `.env`, Redis requires it; add `-a "$REDIS_PASSWORD"` to `redis-cli`. Stop the worker with Ctrl-C, and stop Redis and PostgreSQL with `docker compose down -v`, which also deletes the data.

Without the scripts, the command that runs the worker is:

```bash
go run ./cmd/worker
```

## Tests and lint

```bash
scripts/test.sh           # go test -race with coverage; fails under 80%; extra arguments go to go test
scripts/lint.sh           # golangci-lint, or gofmt -l and go vet when it is not installed; changes nothing
scripts/format.sh         # gofmt -w, and golangci-lint fmt when it is installed
scripts/build.sh          # static binary at bin/worker
```

The loop is tested with fakes for the queue and the store, `internal/queue` against an in-process Redis ([miniredis](https://github.com/alicebob/miniredis)), and `internal/store` against a fake of the pgx pool, so the tests need neither Redis, PostgreSQL nor Docker. Connecting to a real PostgreSQL is checked only by `scripts/dev.sh`.

`scripts/test.sh` writes `coverage.out` and prints the total. With `-run`, only the selected tests count, so the total usually falls under 80% and the script fails.

## Dependencies

`go.mod` lists the direct dependencies and `go.sum` pins every module, so `scripts/setup.sh` downloads the same versions everywhere:

- `github.com/jackc/pgx/v5`: PostgreSQL driver and connection pool.
- `github.com/redis/go-redis/v9`: Redis client.
- `github.com/alicebob/miniredis/v2`: in-process Redis, used only by the tests.

To update them, run `go get -u ./...` and then `go mod tidy`.

## Layout

```
cmd/worker/        main: config, logger, signals, connections, exit code
internal/config/   reads and checks the environment variables
internal/vote/     the Vote type and Parse, which validates a message
internal/worker/   the loop; depends only on its Queue and Store interfaces
internal/queue/    Queue on the Redis list (go-redis)
internal/store/    Store on PostgreSQL (pgx): Migrate creates the table, Save upserts
internal/wait/     retries a ping every second until a service answers
scripts/           setup, dev, test, lint, format, build
compose.yaml       Redis and PostgreSQL for local development
```

## Packaging notes

- Main package: `./cmd/worker`, not the module root.
- Build: `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/worker ./cmd/worker` (what `scripts/build.sh` runs). The result is one static binary with no C dependencies.
- Start command: the binary, with no arguments.
- Port: none.
- Files needed at run time: none. All configuration is in the environment variables above.
- Stop signal: SIGTERM, handled as a clean stop.
