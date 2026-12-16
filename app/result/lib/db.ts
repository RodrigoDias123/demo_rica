import { Pool } from "pg";
import { collectVotes, type Scores, type VoteRow } from "@/lib/scores";

// PostgreSQL error code for "relation does not exist". The worker service
// creates the votes table, so it can be missing when this app starts first.
const UNDEFINED_TABLE = "42P01";

const SCORES_QUERY = "SELECT vote, COUNT(id) AS count FROM votes GROUP BY vote";

let pool: Pool | undefined;

// One Pool for the whole process, created on first use. new Pool() reads
// PGHOST, PGPORT, PGDATABASE, PGUSER and PGPASSWORD from the environment.
export function getPool(): Pool {
  if (!pool) {
    pool = new Pool({
      // Fail fast when the database is down instead of waiting for the OS
      // TCP timeout. The page polls every second.
      connectionTimeoutMillis: 2000,
    });
    // An idle client can lose its connection (for example when the database
    // restarts). Without this handler the error would crash the process.
    pool.on("error", (err) => {
      console.error("PostgreSQL pool error:", describeError(err));
    });
  }
  return pool;
}

export async function getScores(): Promise<Scores> {
  try {
    const result = await getPool().query<VoteRow>(SCORES_QUERY);
    return collectVotes(result.rows);
  } catch (err) {
    if (errorCode(err) === UNDEFINED_TABLE) {
      return { a: 0, b: 0 };
    }
    throw err;
  }
}

// Throws when the database cannot be reached.
export async function ping(): Promise<void> {
  await getPool().query("SELECT 1");
}

// A short, one-line description of an error for the server log.
// Connection errors from Node can have an empty message but a code
// (for example ECONNREFUSED), so fall back to the code.
export function describeError(err: unknown): string {
  if (err instanceof Error) {
    return err.message || errorCode(err) || err.name;
  }
  return String(err);
}

function errorCode(err: unknown): string | undefined {
  if (typeof err === "object" && err !== null && "code" in err) {
    const { code } = err as { code: unknown };
    return typeof code === "string" ? code : undefined;
  }
  return undefined;
}
