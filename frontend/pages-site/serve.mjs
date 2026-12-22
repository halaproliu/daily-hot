import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { extname } from "node:path";
import config from "./next.config.mjs";

const prefix = config.basePath + "/";
const types = { ".css": "text/css", ".html": "text/html; charset=utf-8", ".js": "text/javascript",
  ".json": "application/json", ".woff2": "font/woff2", ".txt": "text/plain" };

// Serve only the exported directory at its actual Pages mount point. No API or SPA fallback.
createServer(async (req, res) => {
  const path = new URL(req.url, "http://localhost").pathname;
  const relative = path.slice(prefix.length) || "index.html";
  if (!path.startsWith(prefix) || !/^[\w./-]+$/.test(relative) || relative.includes("..")) {
    return res.writeHead(404).end();
  }
  try {
    const body = await readFile(new URL("./out/" + relative, import.meta.url));
    res.writeHead(200, { "Content-Type": types[extname(relative)] || "application/octet-stream" }).end(body);
  } catch {
    res.writeHead(404).end();
  }
}).listen(4173, "127.0.0.1");
