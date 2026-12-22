import { mkdir, writeFile } from "node:fs/promises";
import { loadPagesBoards } from "./snapshots.mjs";
import { snapshotPath } from "./paths.js";

const output = new URL("./out/", import.meta.url);
const boards = await loadPagesBoards(process.env.PAGES_API_URL);
await mkdir(new URL("snapshots/", output), { recursive: true });
for (const board of boards) {
  await writeFile(new URL(snapshotPath(board.date), output), JSON.stringify(board));
}
await writeFile(new URL(snapshotPath(), output), JSON.stringify(boards[0]));
await writeFile(new URL(".nojekyll", output), "");
console.log(`Exported ${boards.length} days from ${process.env.PAGES_API_URL ? "Go API" : "sample data"}`);
