import { describeError, ping } from "@/lib/db";

// Readiness check: 200 only when PostgreSQL answers `SELECT 1`.
export const dynamic = "force-dynamic";

const headers = { "Cache-Control": "no-store" };

export async function GET() {
  try {
    await ping();
    return Response.json({ status: "ok" }, { headers });
  } catch (err) {
    console.error("GET /readyz: database error:", describeError(err));
    return Response.json({ status: "unavailable", reason: "postgres" }, { status: 503, headers });
  }
}
