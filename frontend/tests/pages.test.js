import { test } from "node:test";
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { once } from "node:events";
import { snapshotPath } from "../pages-site/paths.js";
import { loadPagesBoards } from "../pages-site/snapshots.mjs";

test("Pages paths stay inside the export even for invalid URL parameters", () => {
  assert.equal(snapshotPath(""), "./snapshots/latest.json");
  assert.equal(snapshotPath("2026-12-19"), "./snapshots/2026-12-19.json");
  for (const input of ["../secret", "https://example.com", "2026-12-19?x", "12-19"]) {
    assert.equal(snapshotPath(input), null);
  }
});

test("default export uses all six sample platforms and preserves history", async () => {
  const boards = await loadPagesBoards();
  assert.equal(boards.length, 3);
  for (const board of boards) {
    assert.equal(board.platforms.length, 6);
    assert.equal(board.snapshots.length, 6);
    assert.ok(board.snapshots.every(row => row.sample && row.date === board.date));
    assert.deepEqual(board.dates, boards.map(day => day.date));
  }
});

async function serve(t, handler) {
  const server = createServer(handler).listen(0, "127.0.0.1");
  t.after(() => server.close());
  await once(server, "listening");
  return "http://127.0.0.1:" + server.address().port;
}

test("export uses the latest 30 days and strips non-public fields", async t => {
  const dates = Array.from({ length: 31 }, (_, i) => "2026-12-" + String(31 - i).padStart(2, "0"));
  const [sample] = await loadPagesBoards();
  const requests = [];
  const origin = await serve(t, (req, res) => {
    requests.push(req.url);
    const date = new URL(req.url, "http://localhost").searchParams.get("date") || dates[0];
    const snapshot = { ...sample.snapshots[0], date, sample: false, debug: "private" };
    res.end(JSON.stringify({ ...sample, dates, date, snapshots: [snapshot], debug: "private" }));
  });
  const boards = await loadPagesBoards(origin);
  assert.equal(requests.length, 30);
  assert.equal(requests[0], "/api/snapshots");
  assert.equal(requests.at(-1), "/api/snapshots?date=2026-12-02");
  assert.deepEqual(boards[0].dates, dates.slice(0, 30));
  assert.equal(boards[0].snapshots[0].sample, false);
  assert.ok(!JSON.stringify(boards).includes("private"));
});

test("failed or inconsistent feeds cannot silently publish sample boards", async t => {
  const [sample] = await loadPagesBoards();
  const offline = await serve(t, (_, res) => res.writeHead(503).end());
  const wrongDay = await serve(t, (_, res) => res.end(JSON.stringify(sample)));
  await assert.rejects(loadPagesBoards(offline), /503/);
  await assert.rejects(loadPagesBoards(wrongDay), /mismatched/);
  await assert.rejects(loadPagesBoards("http://example.com"), /HTTPS/);
  await assert.rejects(loadPagesBoards("https://user:pass@example.com"), /credentials/);
});
