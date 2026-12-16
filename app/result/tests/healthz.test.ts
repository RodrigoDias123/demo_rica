import { describe, expect, it, vi } from "vitest";

vi.mock("@/lib/db");

import { GET } from "@/app/healthz/route";
import { getScores, ping } from "@/lib/db";

describe("GET /healthz", () => {
  it("answers ok without touching the database", async () => {
    const res = GET();

    expect(res.status).toBe(200);
    expect(res.headers.get("cache-control")).toBe("no-store");
    expect(await res.json()).toEqual({ status: "ok" });
    expect(getScores).not.toHaveBeenCalled();
    expect(ping).not.toHaveBeenCalled();
  });
});
