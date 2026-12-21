import assert from "node:assert/strict";
import { test } from "node:test";
import { boardStatus, dateText, entriesFor, entryKey, findEntries, toggleFavorite } from "../lib/board.js";

const source = { id: "google", name: "Google Trends" };
const snapshot = {
  platform: "google", date: "2026-12-19", updatedAt: "2026-12-19T00:00:00Z", sample: true,
  topics: [{ id: "winter:solstice", title: "Winter solstice 2026", rank: 1 }],
};

test("maps the real snapshots to platform topics and searches case-insensitively", () => {
  const entries = entriesFor({ platforms: [source, { id: "weibo" }], snapshots: [snapshot] });
  assert.equal(entries.length, 1);
  assert.deepEqual(findEntries(entries, " SOLSTICE "), entries);
  assert.deepEqual(findEntries(entries, "google"), entries);
  assert.deepEqual(findEntries(entries, "missing"), []);
});

test("labels mixed snapshots and formats times in Beijing", () => {
  const result = boardStatus([snapshot, { ...snapshot, sample: false, updatedAt: "2026-12-19T01:15:00Z" }]);
  assert.deepEqual(result, { time: "09:15", sample: true, label: "含示例数据" });
  assert.equal(dateText(snapshot.date).label, "12月19日");
});

test("favorites use platform and provider IDs independently of the snapshot date", () => {
  const entry = { source, topic: snapshot.topics[0], snapshot };
  const later = { ...entry, snapshot: { ...snapshot, date: "2026-12-20" } };
  assert.equal(entryKey(entry), entryKey(later));
  assert.deepEqual(toggleFavorite(toggleFavorite([], entry), later), []);
});
