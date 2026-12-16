import { beforeEach, describe, expect, it, vi } from "vitest";
import { silenceConsoleError } from "./helpers";

vi.mock("@/lib/db");

import { GET } from "@/app/readyz/route";
import { ping } from "@/lib/db";

beforeEach(() => {
  vi.mocked(ping).mockReset();
});

describe("GET /readyz", () => {
  it("answers ok when the database answers SELECT 1", async () => {
    vi.mocked(ping).mockResolvedValue();

    const res = await GET();

    expect(res.status).toBe(200);
    expect(res.headers.get("cache-control")).toBe("no-store");
    expect(await res.json()).toEqual({ status: "ok" });
  });

  it("answers 503 with reason postgres when the database does not answer", async () => {
    vi.mocked(ping).mockRejectedValue(new Error("timeout"));
    const log = silenceConsoleError();

    const res = await GET();

    expect(res.status).toBe(503);
    expect(await res.json()).toEqual({ status: "unavailable", reason: "postgres" });
    expect(log).toHaveBeenCalled();
  });
});
