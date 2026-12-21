const weekday = new Intl.DateTimeFormat("zh-CN", { weekday: "long", timeZone: "UTC" });
const updateTime = new Intl.DateTimeFormat("zh-CN", {
  hour: "2-digit", minute: "2-digit", hourCycle: "h23", timeZone: "Asia/Shanghai",
});

export function dateText(date) {
  if (!date) return { label: "暂无日期", weekday: "" };
  const value = new Date(date + "T00:00:00Z");
  return { label: `${value.getUTCMonth() + 1}月${value.getUTCDate()}日`, weekday: weekday.format(value) };
}

export function timeText(iso) {
  return iso ? updateTime.format(new Date(iso)) : "—";
}

export function boardStatus(snapshots) {
  const lastUpdated = snapshots.reduce((latest, entry) =>
    !latest || Date.parse(entry.updatedAt) > Date.parse(latest) ? entry.updatedAt : latest, "");
  const hasSample = snapshots.some(item => item.sample);
  return {
    time: timeText(lastUpdated),
    sample: hasSample,
    label: hasSample ? snapshots.every(item => item.sample) ? "示例数据" : "含示例数据" : "",
  };
}

export function entriesFor(board) {
  const snapshots = new Map(board.snapshots.map(row => [row.platform, row]));
  return board.platforms.flatMap(source => {
    const snapshot = snapshots.get(source.id);
    return snapshot ? snapshot.topics.map(topic => ({ source, topic, snapshot })) : [];
  });
}

export function findEntries(entries, input) {
  const query = input.trim().toLowerCase();
  return entries.filter(({ source, topic }) => `${source.name} ${topic.title}`.toLowerCase().includes(query));
}

export function entryKey({ source, topic }) {
  return JSON.stringify([source.id, topic.id]);
}

export function toggleFavorite(favorites, entry) {
  const key = entryKey(entry);
  const existing = favorites.find(item => entryKey(item) === key);
  return existing ? favorites.filter(item => entryKey(item) !== key) : [entry, ...favorites];
}
