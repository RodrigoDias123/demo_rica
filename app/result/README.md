# result

The page that shows the live results: the percentage of votes for each option and the total number of votes. It reads the `votes` table in PostgreSQL, which the worker fills from the Redis queue, and only reads: the worker creates the table and writes to it. Built with Next.js; the page asks `/api/results` for new numbers every second.

## Endpoints

| Method and path    | What it does                                                                                               | Status codes |
| ------------------ | ---------------------------------------------------------------------------------------------------------- | ------------ |
| `GET /`            | The results page. Loads without PostgreSQL; the browser then polls `/api/results`.                         | 200          |
| `GET /api/results` | The counts, `{"a": 3, "b": 2, "total": 5}`. When PostgreSQL is down: `{"detail": "database unavailable"}`. | 200, 503     |
| `GET /healthz`     | Liveness: the process answers. Does not touch PostgreSQL.                                                  | 200          |
| `GET /readyz`      | Readiness: PostgreSQL answers `SELECT 1`. Otherwise `{"status": "unavailable", "reason": "postgres"}`.     | 200, 503     |

No response is cached (`Cache-Control: no-store`), and errors are logged on the server without reaching the client.

Until the `votes` table exists, `/api/results` answers zeros and the page shows 50% / 50% and "No votes yet". While `/api/results` answers 503, the page keeps the last numbers and shows "Waiting for the database".

## Configuration

Every setting is an environment variable, read when the server runs, so the same build works everywhere.

| Variable               | Default               | Notes                                                                                                 |
| ---------------------- | --------------------- | ----------------------------------------------------------------------------------------------------- |
| `OPTION_A`, `OPTION_B` | `Cats`, `Dogs`        | The two options. Must match vote.                                                                     |
| `PGHOST`               | `localhost`           | Read by the `pg` library, like `psql` does.                                                           |
| `PGPORT`               | `5432`                |                                                                                                       |
| `PGDATABASE`           | the value of `PGUSER` |                                                                                                       |
| `PGUSER`               | the OS user name      |                                                                                                       |
| `PGPASSWORD`           | none                  | Secret.                                                                                               |
| `PORT`                 | `8080`                | Port of `npm run dev` and `npm start`. The standalone server defaults to 3000, see "Packaging notes". |

`LOG_LEVEL` is not read by result: Next.js writes its log to stdout as is.

## Run it on its own

You need Node.js 22 or later and Docker.

```bash
cd app/result
scripts/setup.sh          # npm ci
cp .env.example .env      # optional, edit to change options, ports or the password
scripts/dev.sh            # starts PostgreSQL with Docker Compose, then result with reload
```

Open http://localhost:8080. `compose.yaml` only starts PostgreSQL. On the first start it runs `db/init.sql`, which creates the `votes` table and adds 5 sample votes, so the page shows 60% / 40% and "5 votes". Add one and watch the page change:

```bash
docker compose exec db psql -U postgres -c "INSERT INTO votes VALUES ('me', 'b')"
curl -s localhost:8080/api/results
```

Stop it with `docker compose down -v`, which also deletes the data, so `init.sql` runs again next time.

## Tests and lint

```bash
scripts/test.sh           # vitest with coverage, fails under 80%; extra arguments go to vitest
scripts/lint.sh           # prettier --check, eslint and tsc --noEmit; changes nothing
scripts/format.sh         # prettier --write and eslint --fix
```

The tests replace the `pg` pool, `lib/db` and `fetch` with mocks (`tests/helpers.ts`), so they need neither Docker nor a network. The component tests run in jsdom.

## Dependencies

`package.json` lists the dependencies and `package-lock.json` pins every package, so `npm ci` installs the same versions everywhere. After changing `package.json`, run `npm install` and commit both files.

## Layout

```
app/
  layout.tsx              the HTML document
  page.tsx                GET /, reads OPTION_A and OPTION_B on each request
  globals.css             the page's styles
  api/results/route.ts    GET /api/results
  healthz/route.ts        GET /healthz
  readyz/route.ts         GET /readyz
components/Results.tsx    the results, polls /api/results every second in the browser
lib/
  db.ts                   shared pg Pool, getScores() and ping()
  scores.ts               counts, percentages and the "N votes" text
  options.ts              option names from the environment
tests/                    unit tests, shared fakes in helpers.ts
db/init.sql               votes table and sample votes for compose.yaml
public/                   static files served as they are (empty)
scripts/                  setup, dev, test, lint, format, build
compose.yaml              PostgreSQL for local development
```

## Packaging notes

- Build: `npm ci`, then `npm run build` (or `scripts/build.sh`). The build needs no environment variables.
- `next.config.ts` sets `output: "standalone"`, so the build writes `.next/standalone/`: `server.js` and only the `node_modules` it needs.
- The standalone folder does not include `.next/static/` or `public/`. Copy them to `.next/standalone/.next/static/` and `.next/standalone/public/`.
- Start command, from inside the standalone folder: `node server.js`.
- `server.js` listens on `PORT`, default 3000, so set `PORT=8080`. It binds to the address in `HOSTNAME`, default `0.0.0.0`. Docker and Kubernetes set `HOSTNAME` to the container name, so set `HOSTNAME=0.0.0.0` too.
