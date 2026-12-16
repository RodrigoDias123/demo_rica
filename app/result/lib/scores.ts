// Pure functions for vote counts. No I/O here, so they are easy to test and
// can run on both the server and the browser.

export type Scores = { a: number; b: number };

// One row of `SELECT vote, COUNT(id) AS count FROM votes GROUP BY vote`.
// pg returns COUNT() as a string because it is a bigint.
export type VoteRow = { vote: string; count: string | number };

export function collectVotes(rows: readonly VoteRow[]): Scores {
  const scores: Scores = { a: 0, b: 0 };
  for (const row of rows) {
    if (row.vote === "a" || row.vote === "b") {
      scores[row.vote] = Number(row.count);
    }
  }
  return scores;
}

// Percentages for the two options. a is rounded and b gets the rest, so the
// two always add up to 100. With no votes both are 50.
export function getPercentages(a: number, b: number): Scores {
  const total = a + b;
  if (total <= 0) {
    return { a: 50, b: 50 };
  }
  const percentA = Math.round((a / total) * 100);
  return { a: percentA, b: 100 - percentA };
}

export function formatVoteCount(total: number): string {
  if (total <= 0) return "No votes yet";
  if (total === 1) return "1 vote";
  return `${total} votes`;
}
