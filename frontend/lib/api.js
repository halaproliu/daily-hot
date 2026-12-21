export function loadBoard(date) {
  const base = process.env.HOTSPOTS_API_URL || "http://127.0.0.1:8080";
  const url = new URL("/api/snapshots", base);
  if (date) url.searchParams.set("date", date);
  return fetch(url, { cache: "no-store", signal: AbortSignal.timeout(6000) });
}
