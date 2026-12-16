import { beforeEach, describe, expect, it, vi } from "vitest";
import { fakePg, pgError, silenceConsoleError } from "./helpers";

// Replace the pg Pool with a fake, so no database is needed.
vi.mock("pg", async () => (await import("./helpers")).fakePg.module);

import { describeError, getScores, ping } from "@/lib/db";

beforeEach(() => {
  fakePg.reset();
});

describe("getScores", () => {
  it("runs the grouped count query and returns the counts as { a, b }", async () => {
    fakePg.query.mockResolvedValue({
      rows: [
        { vote: "a", count: "3" },
        { vote: "b", count: "2" },
      ],
    });

    await expect(getScores()).resolves.toEqual({ a: 3, b: 2 });
    expect(fakePg.query).toHaveBeenCalledWith(
      "SELECT vote, COUNT(id) AS count FROM votes GROUP BY vote",
    );
  });

  it("returns zeros when the votes table does not exist yet (42P01)", async () => {
    fakePg.query.mockRejectedValue(pgError('relation "votes" does not exist', "42P01"));

    await expect(getScores()).resolves.toEqual({ a: 0, b: 0 });
  });

  it("throws when the database cannot be reached", async () => {
    fakePg.query.mockRejectedValue(pgError("connect ECONNREFUSED", "ECONNREFUSED"));

    await expect(getScores()).rejects.toThrow("ECONNREFUSED");
  });
});

describe("getPool", () => {
  // Load a fresh copy of lib/db so no Pool exists yet.
  async function freshDb() {
    vi.resetModules();
    return import("@/lib/db");
  }

  it("creates one shared Pool on first use and reuses it", async () => {
    const db = await freshDb();
    expect(fakePg.Pool).not.toHaveBeenCalled();

    const first = db.getPool();
    const second = db.getPool();

    expect(first).toBe(second);
    expect(fakePg.Pool).toHaveBeenCalledTimes(1);
    expect(fakePg.on).toHaveBeenCalledWith("error", expect.any(Function));
  });

  it("logs idle client errors instead of crashing", async () => {
    const db = await freshDb();
    db.getPool();
    const handler = fakePg.on.mock.calls.find(([event]) => event === "error")?.[1];
    const log = silenceConsoleError();

    handler(new Error("terminating connection"));

    expect(log).toHaveBeenCalledWith("PostgreSQL pool error:", "terminating connection");
  });
});

describe("ping", () => {
  it("runs SELECT 1", async () => {
    fakePg.query.mockResolvedValue({ rows: [{ "?column?": 1 }] });

    await ping();

    expect(fakePg.query).toHaveBeenCalledWith("SELECT 1");
  });

  it("throws when the database does not answer", async () => {
    fakePg.query.mockRejectedValue(new Error("timeout exceeded when trying to connect"));

    await expect(ping()).rejects.toThrow("timeout");
  });
});

describe("describeError", () => {
  it("uses the message, then the code, then the error name", () => {
    expect(describeError(new Error("boom"))).toBe("boom");
    expect(describeError(pgError("", "ECONNREFUSED"))).toBe("ECONNREFUSED");
    expect(describeError(new AggregateError([]))).toBe("AggregateError");
    expect(describeError("text")).toBe("text");
  });
});
