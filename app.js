const icons = {
  wave: '<path d="M2 13c3.6 0 3.4-7 7-7s3.4 12 7 12 3.4-7 6-7"/><path d="M2 18c2.1 0 3.5-2 4.5-4m11-3c1-2 2.4-4 4.5-4" opacity=".48"/>',
  home: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>',
  clock: '<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5v5l3.5 2"/>',
  save: '<path d="M6 5a1.5 1.5 0 0 1 1.5-1.5h9A1.5 1.5 0 0 1 18 5v15l-6-4-6 4z"/>',
  search: '<circle cx="10.7" cy="10.7" r="5.7"/><path d="m15 15 4.5 4.5"/>',
  calendar: '<rect x="4" y="5.5" width="16" height="15" rx="2"/><path d="M8 3.5v4m8-4v4M4 10h16m-12 5h3"/>',
  down: '<path d="m6 9 6 6 6-6"/>',
  chevron: '<path d="m9 6 6 6-6 6"/>',
  right: '<path d="M4 12h15m-6-6 6 6-6 6"/>',
  back: '<path d="M20 12H5m6-6-6 6 6 6"/>',
  arrowUp: '<path d="M12 19V5m-5 5 5-5 5 5"/>',
  arrowDown: '<path d="M12 5v14m-5-5 5 5 5-5"/>',
  note: '<path d="M14 4v12a3.6 3.6 0 1 1-3.6-3.6M14 4c.4 3.4 2.6 5.1 5.5 5.3" stroke-width="2.5"/>',
  google: '<path d="M20 12h-8m4.8-5.5a7.1 7.1 0 1 0 2.5 7.8" stroke-width="2.7"/>',
  book: '<rect x="5" y="4" width="14" height="16" rx="3"/><path d="M9 8h6m-6 4h6m-6 4h3"/>',
  weibo: '<path d="M5.6 12.7c2.7-3.1 5.3-4.1 7.3-3.2 1.4.7.4 1.7 1.7 1.9 2.6.4 3.2 2.2 1.7 4.1-2 2.6-7.3 3.9-10.5 2.4-2.1-1.1-1.8-3.4-.2-5.2Zm9.4-6a4 4 0 0 1 4 4m-3.1-6.3a6 6 0 0 1 5.5 5.5"/><ellipse cx="9.8" cy="14.8" rx="1.8" ry="1.2"/>',
  reels: '<rect x="4" y="4" width="16" height="16" rx="4"/><path d="M4 9h16m-9 3v5l4-2.5zM8 4l3 5m3-5 3 5"/>',
  close: '<path d="m6 6 12 12M18 6 6 18"/>',
  trend: '<path d="m3 17 6-6 4 4 7-8m-5 0h5v5"/>',
};
const icon = (name, size = 20) => `<svg width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${icons[name]}</svg>`;

const root = document.querySelector("#root");
const params = new URLSearchParams(location.search);
const appMode = document.documentElement.dataset.mode === "app" || params.get("mode") === "app";
const state = {
  view: params.get("view") || "today",
  source: sources.find(source => source.id === params.get("source"))?.id || "",
  date: snapshots.find(date => date.id === params.get("date"))?.id || snapshots[0].id,
  topic: null,
  query: "",
  saved: new Set(),
};
try { state.saved = new Set(JSON.parse(localStorage.getItem("relang-saved") || "[]")); } catch {}
if (params.has("topic")) state.topic = { source: state.source || "douyin", id: Number(params.get("topic")) };
document.body.classList.toggle("app-mode", appMode);
const escape = string => string.replace(/[&<>"']/g, char => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[char]);
const navItems = [["today", "home", "今日热点"], ["history", "clock", "历史榜单"], ["saved", "save", "我的收藏"]];
const sourceStyle = source => `--source-color:${source.color};--source-tint:${source.tint}`;
const sourceBadge = (source, size = 21) => `<span class="source-badge" style="${sourceStyle(source)}">${icon(source.icon, size)}</span>`;
const keyFor = (source, item) => `${source.id}:${item.id}`;
const platformLanguage = source => source.lang ? ` lang="${source.lang}"` : "";
const subtitle = source => `${source.sub} · ${source.metric}`;
const selectedDate = () => snapshots.find(date => date.id === state.date);
const show = (action, value = "") => `data-action="${action}" data-value="${value}"`;
const button = (action, value, content, className = "", label = "") =>
  `<button type="button" class="${className}" ${show(action, value)}${label ? ` aria-label="${label}"` : ""}>${content}</button>`;

function brand() {
  return `<div class="brand"><span class="brand-mark">${icon("wave", 23)}</span><strong>热浪<span> / </span><small>RELANG</small></strong></div>`;
}
function nav(mobile = false) {
  return `<nav class="${mobile ? "bottom-nav" : "main-nav"}" aria-label="主导航">${navItems.map(([view, glyph, label]) =>
    `<button type="button" class="${state.view === view ? "active" : ""}" ${show("view", view)} ${state.view === view ? 'aria-current="page"' : ""}>${icon(glyph, mobile ? 19 : 18)}<span>${mobile ? { today: "今日", history: "历史", saved: "收藏" }[view] : label}</span></button>`
  ).join("")}</nav>`;
}
function sidebar() {
  return `<aside class="sidebar">${brand()}${nav()}<div class="side-section"><p>平台榜单</p><nav class="source-nav" aria-label="平台榜单">${sources.map(source =>
    `<button type="button" ${show("source", source.id)} class="${state.view === "today" && state.source === source.id ? "active" : ""}">${sourceBadge(source, 15)}<span>${source.name}</span></button>`
  ).join("")}</nav></div><div class="side-footer"><span class="footer-glyph">${icon("clock", 18)}</span><div><strong>每日更新</strong><span>08:00 · 北京时间</span></div></div></aside>`;
}
function header() {
  const label = navItems.find(([view]) => view === state.view)?.[2] || "今日热点";
  return `<header class="topbar"><div class="breadcrumb"><span>热点中心</span>${icon("chevron", 13)}<strong>${label}</strong></div><div class="top-tools"><label class="search">${icon("search", 17)}<input id="search" type="search" placeholder="搜索热点…" value="${escape(state.query)}" aria-label="搜索热点"></label>${dateControl()}</div></header>`;
}
function dateControl() {
  return `<label class="date-control">${icon("calendar", 17)}<span>${selectedDate().label}</span>${icon("down", 13)}<select id="date" aria-label="选择榜单日期">${snapshots.map(date => `<option value="${date.id}" ${date.id === state.date ? "selected" : ""}>${date.label} · ${date.day}</option>`).join("")}</select></label>`;
}
function heroArt() {
  const heights = [29, 43, 37, 55, 42, 76, 65, 90, 75, 108, 95, 126, 111, 149, 129, 171, 144, 190, 170, 211];
  return `<div class="hero-art" aria-hidden="true"><div class="hero-rings">${[0, 1, 2, 3].map(index => `<div class="ring ring-${index}"></div>`).join("")}</div><div class="hero-bars">${heights.map((height, index) => `<i style="height:${height}px;opacity:${.26 + index * .032}"></i>`).join("")}</div><i class="hero-orb orb-one"></i><i class="hero-orb orb-two"></i><i class="hero-orb orb-three"></i></div>`;
}
function hero() {
  const date = selectedDate();
  return `<section class="hero">${heroArt()}<div class="hero-content"><div class="hero-date"><i></i><span>${date.id.replaceAll("-", ".")} · ${date.day}</span></div><h1>${date.relative === "今日" ? "今日热点" : date.label + "热点"}</h1><p>六大平台的热榜与搜索趋势，一处速览。</p><div class="hero-stats"><div><strong>06</strong><span>平台</span></div><div><strong>36</strong><span>热点条目</span></div><div><strong>${date.time}</strong><span>榜单更新时间</span></div></div></div></section>`;
}
function changeBadge(change) {
  if (!change) return '<span class="movement flat" aria-label="名次持平">—</span>';
  const up = change > 0;
  return `<span class="movement ${up ? "up" : "down"}" aria-label="${up ? "上升" : "下降"}${Math.abs(change)}名">${icon(up ? "arrowUp" : "arrowDown", 12)}<span>${Math.abs(change)}</span></span>`;
}
function topicRow(source, item, expanded = false) {
  const key = keyFor(source, item);
  const showSource = (appMode && !state.source && state.view === "today") || state.query || state.view === "saved";
  return `<li class="topic-row ${expanded ? "expanded" : ""}">${button("topic", key,
    `<span class="rank ${item.rank <= 3 ? "rank-hot" : ""}">${String(item.rank).padStart(2, "0")}</span><span class="topic-copy"><strong>${escape(item.title)}</strong>${showSource ? `<span class="topic-source"><i style="${sourceStyle(source)}"></i>${source.name} · ${source.metric}</span>` : ""}</span><span class="topic-value">${item.value}</span>${changeBadge(item.change)}`, "topic-button"
  )}${expanded && !appMode ? button("save", key, icon("save", 17), `row-save ${state.saved.has(key) ? "is-saved" : ""}`, state.saved.has(key) ? "取消收藏" : "收藏") : ""}</li>`;
}
function card(source) {
  return `<section class="platform-card"><header class="card-header">${sourceBadge(source)}<div><h3${platformLanguage(source)}>${source.name}</h3><p>${subtitle(source)}</p></div>${button("source", source.id, icon("right", 18), "card-link", `查看${source.name}榜单`)}</header><ol class="card-list">${listFor(source, state.date).slice(0, 4).map(item => topicRow(source, item)).join("")}</ol></section>`;
}
function status() {
  return `<div class="update-status"><i></i><span>${selectedDate().time} 已更新</span><span class="status-divider"></span><span>示例数据</span></div>`;
}
function platformHeading(source) {
  return `<div class="platform-heading">${sourceBadge(source, 25)}<div><h1${platformLanguage(source)}>${source.name}</h1><p>${subtitle(source)} · ${selectedDate().label}</p></div></div>`;
}
function listPanel(entries, heading = "", source = null) {
  return `<section class="list-panel">${heading ? `<h2>${heading}</h2>` : ""}${entries.length ? `<div class="list-legend"><span>排名</span><span>话题</span><span>${source?.metric || "平台指标"}</span><span>升降</span>${appMode ? "" : "<span></span>"}</div><ol>${entries.map(([platform, item]) => topicRow(platform, item, true)).join("")}</ol>` : `<div class="empty-state">${icon(state.view === "saved" ? "save" : "search", 28)}<h3>${state.view === "saved" && !state.query ? "还没有收藏" : "没有匹配的话题"}</h3><p>${state.view === "saved" && !state.query ? "打开任一话题即可收藏。" : "试试其他关键词。"}</p></div>`}</section>`;
}
function entriesFor(platforms = sources) {
  return platforms.flatMap(source => listFor(source, state.date).map(item => [source, item]));
}
function tabs() {
  return `<nav class="platform-tabs" aria-label="筛选平台">${[["", "全部"], ...sources.map(source => [source.id, source.short || source.name])].map(([id, name]) =>
    `<button type="button" ${show("source", id)} aria-pressed="${state.source === id}">${name}</button>`
  ).join("")}</nav>`;
}
function main() {
  const source = sources.find(item => item.id === state.source);
  const all = entriesFor();
  if (state.query) {
    const searchEntries = state.view === "saved" ? all.filter(([platform, item]) => state.saved.has(keyFor(platform, item))) : all;
    const matches = searchEntries.filter(([platform, item]) => `${platform.name} ${item.title}`.toLowerCase().includes(state.query.toLowerCase().trim()));
    return `<h1 class="page-title">搜索结果</h1>${listPanel(matches, `${matches.length} 条话题`)}`;
  }
  if (state.view === "saved") return `<h1 class="page-title">我的收藏</h1>${listPanel(all.filter(([platform, item]) => state.saved.has(keyFor(platform, item))))}`;
  if (state.view === "history") return `<h1 class="page-title">历史榜单</h1><section class="history-list">${snapshots.map(date => button("snapshot", date.id,
    `<span class="history-icon">${icon("calendar", 20)}</span><span class="history-copy"><strong>${date.label} · ${date.day}</strong><span>${date.time} · 6 个平台</span></span>${icon("right", 19)}`, "history-row")
  ).join("")}</section>`;
  if (appMode) {
    const overview = source ? entriesFor([source]) : sources.flatMap(platform => listFor(platform, state.date).slice(0, 2).map(item => [platform, item])).sort((a, b) => a[1].rank - b[1].rank);
    return `${hero()}${tabs()}<div class="section-header"><h2>${source ? source.name + "榜单" : "平台速览"}</h2>${status()}</div>${listPanel(overview, "", source)}`;
  }
  if (source) return `<div class="single-top">${button("source", "", `${icon("back", 17)}<span>全部平台</span>`, "back-button")}${platformHeading(source)}${status()}</div>${listPanel(entriesFor([source]), "", source)}`;
  return `${hero()}<div class="section-header"><div><h2>平台热榜</h2><p>查看各平台排名前 4 的热点</p></div>${status()}</div><div class="platform-grid">${sources.map(card).join("")}</div>`;
}
function detail() {
  if (!state.topic) return "";
  const source = sources.find(item => item.id === state.topic.source);
  const item = source && listFor(source, state.date).find(topic => topic.id === state.topic.id);
  if (!item) return "";
  const key = keyFor(source, item);
  const saved = state.saved.has(key);
  return `<div class="detail-overlay" ${show("dismiss")}><section class="detail-sheet" role="dialog" aria-modal="true" aria-labelledby="detail-title"><header><div>${sourceBadge(source, 20)}<span>${source.name}</span></div>${button("dismiss", "", icon("close", 20), "close", "关闭话题详情")}</header><p class="detail-date">${selectedDate().label} · ${selectedDate().time} 更新</p><h2 id="detail-title">${escape(item.title)}</h2><div class="detail-metrics"><div><span>榜单排名</span><strong>#${item.rank}</strong></div><div><span>${source.metric}</span><strong>${item.value}</strong></div><div><span>名次变化</span>${changeBadge(item.change)}</div></div>${button("save", key, `${icon("save", 18)}<span>${saved ? "已收藏" : "收藏话题"}</span>`, `primary-button ${saved ? "is-saved" : ""}`)}<p class="detail-foot">示例数据 · ${selectedDate().id}</p></section></div>`;
}
function appHeader() {
  return `<header class="app-header"><div class="phone-status"><strong>9:41</strong><svg width="48" height="13" viewBox="0 0 48 13" fill="none" aria-hidden="true"><path d="M1 11V8m3 3V6m3 5V4m3 7V2" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/><path d="M16 5a7.5 7.5 0 0 1 10 0m-8 2.2a4.5 4.5 0 0 1 6 0m-4 2.1a1.5 1.5 0 0 1 2 0" stroke="currentColor" stroke-width="1.45" stroke-linecap="round"/><rect x="31" y="3" width="14" height="7" rx="2" stroke="currentColor"/><rect x="32.5" y="4.5" width="11" height="4" rx="1" fill="currentColor"/><path d="M47 5.5v2" stroke="currentColor" stroke-linecap="round"/></svg></div><div class="app-toolbar">${brand()}<div class="app-tools">${button("search", "", icon("search", 20), "search-toggle", "搜索热点")}${dateControl()}</div></div>${state.query || document.activeElement?.id === "search" || state.searchOpen ? `<label class="search app-search">${icon("search", 17)}<input id="search" type="search" placeholder="搜索热点…" value="${escape(state.query)}" aria-label="搜索热点"></label>` : ""}</header>`;
}
function render() {
  if (appMode) root.innerHTML = `<div class="app-shell">${appHeader()}<main class="app-main">${main()}</main>${nav(true)}${detail()}</div>`;
  else root.innerHTML = `<div class="site-shell">${sidebar()}<div class="work-area">${header()}<main class="desktop-main">${main()}</main></div>${detail()}</div>`;
}

let topicTrigger;
root.addEventListener("click", event => {
  const control = event.target.closest("[data-action]");
  if (!control) return;
  const { action, value } = control.dataset;
  if (action === "dismiss" && control.classList.contains("detail-overlay") && event.target !== control) return;
  if (["view", "source", "snapshot"].includes(action)) {
    state.view = action === "view" ? value : "today";
    state.source = action === "source" ? value : "";
    if (action === "snapshot") state.date = value;
    if (action === "view" && value === "today") state.date = snapshots[0].id;
    state.query = "";
    state.searchOpen = false;
  }
  if (action === "search") {
    state.searchOpen = !state.searchOpen;
    if (!state.searchOpen) state.query = "";
  }
  if (action === "topic") {
    topicTrigger = value;
    const [source, id] = value.split(":");
    state.topic = { source, id: Number(id) };
  }
  if (action === "dismiss") state.topic = null;
  if (action === "save") {
    if (state.saved.has(value)) state.saved.delete(value);
    else state.saved.add(value);
    try { localStorage.setItem("relang-saved", JSON.stringify([...state.saved])); } catch {}
  }
  render();
  if (["view", "source", "snapshot"].includes(action)) window.scrollTo(0, 0);
  if (action === "search" && state.searchOpen) document.getElementById("search")?.focus();
  if (action === "topic") root.querySelector(".close")?.focus();
  if (action === "dismiss" && topicTrigger) root.querySelector(`[data-action="topic"][data-value="${topicTrigger}"]`)?.focus();
  if (action === "save") {
    const focusArea = state.topic ? root.querySelector(".detail-sheet") : root;
    focusArea?.querySelector(`[data-action="save"][data-value="${value}"]`)?.focus();
  }
});
root.addEventListener("input", event => {
  if (event.target.id !== "search") return;
  state.query = event.target.value;
  root.querySelector("main").innerHTML = main();
});
root.addEventListener("change", event => {
  if (event.target.id !== "date") return;
  state.date = event.target.value;
  state.view = "today";
  render();
  root.querySelector("#date")?.focus();
});
document.addEventListener("keydown", event => {
  if (event.key === "Escape" && state.topic) root.querySelector(".close")?.click();
  if (event.key === "Tab" && state.topic) {
    const controls = [...root.querySelectorAll(".detail-sheet button")];
    const edge = event.shiftKey ? controls[0] : controls[controls.length - 1];
    if (document.activeElement === edge) {
      event.preventDefault();
      (event.shiftKey ? controls[controls.length - 1] : controls[0]).focus();
    }
  }
});
render();
