// Liveness check: answers as long as the process runs. It does not touch the
// database, so a database outage does not get the app restarted.
export const dynamic = "force-dynamic";

export function GET() {
  return Response.json({ status: "ok" }, { headers: { "Cache-Control": "no-store" } });
}
