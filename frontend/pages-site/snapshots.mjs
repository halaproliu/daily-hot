import { readFile } from "node:fs/promises";
import { runInNewContext } from "node:vm";
import { snapshotPath } from "./paths.js";

const maxDays = 30;

async function samples() {
  const prototype = await readFile(new URL("../../data.js", import.meta.url), "utf8");
  const platforms = runInNewContext(prototype + "\nsources.map(({id, name, short, sub, metric}) => ({id, name, short, sub, metric}))");
  const snapshots = JSON.parse(await readFile(new URL("../../backend/fixtures/snapshots.json", import.meta.url)));
  const dates = [...new Set(snapshots.map(row => row.date))].sort().reverse();
  return dates.map(date => ({
    date, dates, platforms, snapshots: snapshots.filter(row => row.date === date),
  }));
}

// Keep the exported schema public even if the Go service adds internal fields.
function publicBoard(board, date, dates) {
  if (board.date !== date || !board.snapshots?.length || !board.platforms?.length) {
    throw new Error(`Missing or mismatched board for ${date}`);
  }
  const platforms = board.platforms.map(({ id, name, short, sub, metric }) => ({ id, name, short, sub, metric }));
  const snapshots = board.snapshots.map(row => {
    if (row.date !== date || !row.topics?.length || typeof row.sample !== "boolean" ||
        !platforms.some(p => p.id === row.platform) || !Number.isFinite(Date.parse(row.updatedAt))) {
      throw new Error(`Invalid snapshot for ${date}`);
    }
    const topics = row.topics.map(({ id, title, value, rank, change }) => ({ id, title, value, rank, change }));
    return { date, platform: row.platform, updatedAt: row.updatedAt, sample: row.sample, topics };
  });
  return { date, dates, platforms, snapshots };
}

export async function loadPagesBoards(origin) {
  if (!origin) return samples();
  const base = new URL(origin);
  const local = base.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(base.hostname);
  if ((!local && base.protocol !== "https:") || base.username || base.password || base.search || base.hash) {
    throw new Error("PAGES_API_URL must be a public HTTPS URL without credentials or query parameters");
  }
  async function load(date) {
    const url = new URL("/api/snapshots", base);
    if (date) url.searchParams.set("date", date);
    const response = await fetch(url, { signal: AbortSignal.timeout(10000), redirect: "error" });
    if (!response.ok) throw new Error(`Snapshot service returned HTTP ${response.status}`);
    return response.json();
  }
  const latest = await load();
  const dates = [...new Set(latest.dates)].sort().reverse().slice(0, maxDays);
  if (!dates.length || dates.some(day => typeof day !== "string" || !day || !snapshotPath(day))) {
    throw new Error("Invalid or empty snapshot calendar");
  }
  const boards = [publicBoard(latest, dates[0], dates)];
  for (const date of dates.slice(1)) boards.push(publicBoard(await load(date), date, dates));
  return boards;
}
