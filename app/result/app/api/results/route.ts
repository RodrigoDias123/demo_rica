import { describeError, getScores } from "@/lib/db";

// Read the database on every request, never cache.
export const dynamic = "force-dynamic";

const headers = { "Cache-Control": "no-store" };

// GET /api/results -> { a, b, total }
export async function GET() {
  try {
    const { a, b } = await getScores();
    return Response.json({ a, b, total: a + b }, { headers });
  } catch (err) {
    console.error("GET /api/results: database error:", describeError(err));
    return Response.json({ detail: "database unavailable" }, { status: 503, headers });
  }
}
