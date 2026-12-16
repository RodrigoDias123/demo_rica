// Shared fakes for the unit tests. Nothing here needs Docker or a network.
import { vi } from "vitest";

// A fake of the `pg` module. Use it with
//   vi.mock("pg", async () => (await import("./helpers")).fakePg.module);
// and set `fakePg.query` results in each test.
const query = vi.fn();
const on = vi.fn();
const Pool = vi.fn(function () {
  return { query, on };
});

export const fakePg = {
  query,
  on,
  Pool,
  module: { Pool, default: { Pool } },
  reset() {
    Pool.mockClear();
    on.mockClear();
    query.mockReset();
  },
};

// An error like the ones pg and Node throw, with a `code` property.
export function pgError(message: string, code: string): Error & { code: string } {
  return Object.assign(new Error(message), { code });
}

// A fetch Response with a JSON body.
export function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

// Replaces the global fetch with a mock. Undo with vi.unstubAllGlobals().
export function stubFetch() {
  const fetchMock = vi.fn<typeof fetch>();
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

// Hides the error lines the code under test logs on purpose, and returns the
// spy so a test can check them. Restored by `restoreMocks` in vitest.config.mts.
export function silenceConsoleError() {
  return vi.spyOn(console, "error").mockImplementation(() => {});
}
