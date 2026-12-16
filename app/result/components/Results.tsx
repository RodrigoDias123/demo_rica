"use client";

import { useEffect, useState } from "react";
import { formatVoteCount, getPercentages, type Scores } from "@/lib/scores";

export const POLL_INTERVAL_MS = 1000;

type Props = { optionA: string; optionB: string };

export default function Results({ optionA, optionB }: Props) {
  const [scores, setScores] = useState<Scores>({ a: 0, b: 0 });
  const [waitingForDb, setWaitingForDb] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;

    async function poll() {
      try {
        const res = await fetch("/api/results", {
          cache: "no-store",
          signal: controller.signal,
        });
        if (res.ok) {
          const data = (await res.json()) as Scores;
          setScores({ a: Number(data.a) || 0, b: Number(data.b) || 0 });
          setWaitingForDb(false);
        } else {
          // Keep the last values. 503 means the database is unreachable.
          setWaitingForDb(res.status === 503);
        }
      } catch {
        // Network error or aborted request: keep the last values.
      }
      // Schedule the next request after this one finishes, so slow answers
      // do not pile up.
      if (!controller.signal.aborted) {
        timer = setTimeout(poll, POLL_INTERVAL_MS);
      }
    }

    poll();
    return () => {
      controller.abort();
      clearTimeout(timer);
    };
  }, []);

  const total = scores.a + scores.b;
  const percent = getPercentages(scores.a, scores.b);

  return (
    <>
      <div id="background-stats">
        <div id="background-stats-1" style={{ width: `${percent.a}%` }} />
        <div id="background-stats-2" style={{ width: `${percent.b}%` }} />
      </div>
      <div id="content-container">
        <div id="content-container-center">
          <div id="choice">
            <div className="choice option-a">
              <div className="label">{optionA}</div>
              <div className="stat" data-testid="percent-a">
                {percent.a.toFixed(1)}%
              </div>
            </div>
            <div className="divider" />
            <div className="choice option-b">
              <div className="label">{optionB}</div>
              <div className="stat" data-testid="percent-b">
                {percent.b.toFixed(1)}%
              </div>
            </div>
          </div>
        </div>
      </div>
      {waitingForDb && (
        <div id="status" role="status">
          Waiting for the database
        </div>
      )}
      <div id="result">{formatVoteCount(total)}</div>
    </>
  );
}
