import { beforeEach, describe, expect, it, vi } from "vitest";
import { silenceConsoleError } from "./helpers";

vi.mock("@/lib/db");

import { GET } from "@/app/api/results/route";
import { getScores } from "@/lib/db";

beforeEach(() => {
  vi.mocked(getScores).mockReset();
});

describe("GET /api/results", () => {
  it("returns a, b and their total without caching", async () => {
    vi.mocked(getScores).mockResolvedValue({ a: 3, b: 2 });

    const res = await GET();

    expect(res.status).toBe(200);
    expect(res.headers.get("cache-control")).toBe("no-store");
    expect(await res.json()).toEqual({ a: 3, b: 2, total: 5 });
  });

  it("returns 503 with a detail message and no error details when the database is down", async () => {
    vi.mocked(getScores).mockRejectedValue(new Error("connect ECONNREFUSED"));
    const log = silenceConsoleError();

    const res = await GET();
    const body = await res.json();

    expect(res.status).toBe(503);
    expect(body).toEqual({ detail: "database unavailable" });
    expect(JSON.stringify(body)).not.toContain("ECONNREFUSED");
    expect(log).toHaveBeenCalled();
  });
});
