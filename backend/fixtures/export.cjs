const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");

const root = path.resolve(__dirname, "../..");
const samples = vm.runInNewContext(fs.readFileSync(path.join(root, "data.js"), "utf8") + `
  snapshots.flatMap(day => sources.map(source => ({
    date: day.id, platform: source.id, updatedAt: day.id + "T" + day.time + ":00+08:00", sample: true,
    topics: listFor(source, day.id).map(topic => ({ ...topic, id: String(topic.id) })),
  })))
`);
fs.writeFileSync(path.join(__dirname, "snapshots.json"), JSON.stringify(samples, null, 2) + "\n");
