export function snapshotPath(date) {
  if (!date) return "./snapshots/latest.json";
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) return null;
  return `./snapshots/${date}.json`;
}
