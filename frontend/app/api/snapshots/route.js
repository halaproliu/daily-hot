import { loadBoard } from "../../../lib/api";

export async function GET(request) {
  try {
    const response = await loadBoard(new URL(request.url).searchParams.get("date"));
    return new Response(response.body, {
      status: response.status,
      headers: { "Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store" },
    });
  } catch {
    return Response.json({ error: "hotspot data is temporarily unavailable" }, { status: 503 });
  }
}
