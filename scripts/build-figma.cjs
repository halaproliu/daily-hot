const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { spawn } = require("node:child_process");
const { pathToFileURL } = require("node:url");

const root = path.resolve(__dirname, "..");
const browser = process.env.RELANG_CHROME || "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const profile = fs.mkdtempSync(path.join(os.tmpdir(), "relang-chrome-"));
const chrome = spawn(browser, [
  "--headless", "--disable-gpu", "--no-first-run", "--remote-debugging-pipe",
  "--disable-background-networking", `--user-data-dir=${profile}`, "about:blank",
], { stdio: ["ignore", "ignore", "inherit", "pipe", "pipe"] });

let nextId = 0;
let buffer = Buffer.alloc(0);
const pending = new Map();
const listeners = new Map();
chrome.stdio[4].on("data", chunk => {
  buffer = Buffer.concat([buffer, chunk]);
  for (let end = buffer.indexOf(0); end >= 0; end = buffer.indexOf(0)) {
    const message = JSON.parse(buffer.subarray(0, end).toString("utf8"));
    buffer = buffer.subarray(end + 1);
    const callback = pending.get(message.id);
    if (callback) {
      pending.delete(message.id);
      if (message.error) callback.reject(new Error(message.error.message));
      else callback.resolve(message.result);
    }
    const key = `${message.sessionId}:${message.method}`;
    if (listeners.has(key)) {
      listeners.get(key)();
      listeners.delete(key);
    }
  }
});
for (const event of ["exit", "error"]) chrome.on(event, () => {
  for (const { reject } of pending.values()) reject(new Error("Chrome 已退出，无法继续导出。"));
  pending.clear();
});
function send(method, params, sessionId) {
  const id = ++nextId;
  return new Promise((resolve, reject) => {
    pending.set(id, { resolve, reject });
    chrome.stdio[3].write(JSON.stringify({ id, method, params, sessionId }) + "\0");
  });
}

const platforms = [
  ["douyin", "抖音"], ["google", "Google Trends"], ["tiktok", "TikTok"],
  ["xiaohongshu", "小红书"], ["weibo", "微博"], ["reels", "Instagram Reels"],
];
const views = [
  ["today", "今日热点", "", "home"],
  ...platforms.map(([id, label]) => [id, label + "榜单", `source=${id}`]),
  ["detail", "话题详情", "source=douyin&topic=0", "detail"],
  ["history", "历史榜单", "view=history"],
  ["saved", "收藏状态", "view=saved"],
  ["previous", "昨日快照", "date=2026-12-18"],
];
const modes = [
  { id: "web", label: "网站", width: 1440, height: 963 },
  { id: "app", label: "App", width: 390, height: 844 },
];

async function run() {
  const { targetId } = await send("Target.createTarget", { url: "about:blank" });
  const { sessionId } = await send("Target.attachToTarget", { targetId, flatten: true });
  const dispatch = (method, arguments_) => send(method, arguments_, sessionId);
  await dispatch("Page.enable");
  await dispatch("Runtime.enable");

  async function evaluate(expression) {
    const result = await dispatch("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
    if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description || result.exceptionDetails.text);
    return result.result.value;
  }
  async function load(mode, query) {
    await dispatch("Emulation.setDeviceMetricsOverride", {
      width: mode.width, height: mode.height, deviceScaleFactor: 1, mobile: mode.id === "app",
      screenWidth: mode.width, screenHeight: mode.height,
    });
    const loaded = new Promise(resolve => listeners.set(`${sessionId}:Page.loadEventFired`, resolve));
    const filename = mode.id === "app" ? "app.html" : "index.html";
    const pageFile = pathToFileURL(path.join(root, filename)).href;
    await dispatch("Page.navigate", { url: `${pageFile}?${query}` });
    await loaded;
    await evaluate("document.fonts.ready.then(() => true)");
  }

  const readScreen = fs.readFileSync(path.join(__dirname, "capture.js"), "utf8");
  const screens = [];
  for (const mode of modes) {
    for (const [id, title, query, preview] of views) {
      await load(mode, query);
      const scene = await evaluate(`${readScreen}\ncaptureScreen()`);
      assert.equal(scene.width, mode.width);
      assert.equal(scene.height, mode.height);
      assert.ok(scene.tree);
      screens.push({ ...scene, mode: mode.id, modeLabel: mode.label, id, title });
      if (preview) {
        const filename = mode.id + (preview === "home" ? "" : "-detail") + ".png";
        const { data } = await dispatch("Page.captureScreenshot", { format: "png" });
        fs.writeFileSync(path.join(root, "previews", filename), Buffer.from(data, "base64"));
      }
    }
  }

  // Try the same controls a reviewer can use in each preview.
  for (const mode of modes) {
    await load(mode, "");
    const outcome = await evaluate(`(() => {
      const click = selector => document.querySelector(selector).click();
      const selectSource = id => click('[data-action="source"][data-value="' + id + '"]');
      const count = document.querySelectorAll(".topic-row").length;
      for (const id of ["douyin", "google", "tiktok", "xiaohongshu", "weibo", "reels"]) {
        selectSource(id);
        if (document.querySelectorAll(".topic-row").length !== 6) return "platform";
      }
      selectSource("douyin");
      click('[data-action="topic"][data-value="douyin:0"]');
      if (!document.querySelector('[role="dialog"]')) return "topic";
      click('.detail-sheet [data-action="save"]');
      click(".close");
      click('[data-action="view"][data-value="saved"]');
      if (!document.querySelector('[data-action="topic"][data-value="douyin:0"]')) return "saved";
      click('[data-action="view"][data-value="history"]');
      click('[data-action="snapshot"][data-value="2026-12-18"]');
      if (!document.querySelector("h1").textContent.includes("12月18日")) return "date";
      if (document.body.classList.contains("app-mode")) click(".search-toggle");
      const search = document.querySelector("#search");
      search.value = "Geminid";
      search.dispatchEvent(new Event("input", { bubbles: true }));
      if (document.querySelectorAll(".topic-row").length !== 1) return "search";
      localStorage.removeItem("relang-saved");
      return count;
    })()`);
    assert.equal(outcome, mode.id === "web" ? 24 : 12, mode.label);
  }

  const importer = fs.readFileSync(path.join(__dirname, "figma-importer.js"), "utf8");
  fs.writeFileSync(path.join(root, "figma", "code.js"), `const screens = ${JSON.stringify(screens)};\n${importer}`);
  console.log(`已导出 ${screens.length} 个 Figma 画板、4 张预览，网站和 App 的交互检查通过。`);
}

run().catch(error => {
  console.error(error);
  process.exitCode = 1;
}).finally(() => {
  chrome.kill();
  chrome.once("exit", () => fs.rmSync(profile, { recursive: true, force: true }));
});
