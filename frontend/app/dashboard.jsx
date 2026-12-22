"use client";

import { useEffect, useRef, useState } from "react";
import { Badge, Empty, Header, History, Movement, Overview, PlatformHeading, Sidebar, TopicList } from "./boards";
import { Icon } from "./glyph";
import { dateText, entriesFor, entryKey, findEntries, timeText, toggleFavorite } from "../lib/board";

const storageKey = "relang-hotspot-favorites";
const blankBoard = { date: "", dates: [], platforms: [], snapshots: [] };

export function Dashboard({ initialBoard, initialError, initialView, initialSource, currentDate, snapshotPath, initialDate }) {
  const [board, setBoard] = useState(initialBoard || blankBoard);
  const [error, setError] = useState(initialError);
  const [loading, setLoading] = useState(Boolean(snapshotPath));
  const [view, setView] = useState(initialView);
  const [sourceID, setSource] = useState(initialSource);
  const [query, setQuery] = useState("");
  const [favorites, setFavorites] = useState([]);
  const [detail, setDetail] = useState(null);
  const trigger = useRef(null);
  const pending = useRef(null);

  useEffect(() => {
    try {
      const stored = JSON.parse(localStorage.getItem(storageKey) || "[]");
      if (Array.isArray(stored)) setFavorites(stored);
    } catch {}
    if (snapshotPath) refresh(initialDate);
    return () => pending.current?.abort();
  }, []);

  const entries = entriesFor(board);
  const source = board.platforms.find(platform => platform.id === sourceID);
  const isFavorite = entry => favorites.some(item => entryKey(item) === entryKey(entry));

  function save(entry) {
    const next = toggleFavorite(favorites, entry);
    setFavorites(next);
    try { localStorage.setItem(storageKey, JSON.stringify(next)); } catch {}
  }

  function open(entry, control) {
    trigger.current = control;
    setDetail(entry);
  }

  function dismiss() {
    setDetail(null);
    requestAnimationFrame(() => trigger.current?.focus());
  }

  async function refresh(date = "") {
    pending.current?.abort();
    const request = new AbortController();
    pending.current = request;
    setLoading(true);
    setError("");
    try {
      const params = date ? "?" + new URLSearchParams({ date }) : "";
      const path = snapshotPath ? snapshotPath(date) : "/api/snapshots" + params;
      if (!path) throw new Error("该日期没有榜单。");
      const response = await fetch(path, { cache: "no-store", signal: request.signal });
      if (!response.ok) throw new Error(response.status === 404 ? "该日期没有榜单。" : "暂时无法加载榜单。");
      const result = await response.json();
      if (!request.signal.aborted) setBoard(result);
    } catch (cause) {
      if (!request.signal.aborted) setError(cause instanceof TypeError ? "暂时无法加载榜单。" : cause.message);
    } finally {
      if (!request.signal.aborted) setLoading(false);
    }
  }

  function go(next) {
    setView(next);
    setQuery("");
    setSource("");
    if (next === "today") refresh();
    window.scrollTo(0, 0);
  }

  function choose(id) {
    setSource(id);
    setQuery("");
    setView("today");
    window.scrollTo(0, 0);
  }

  function selectDate(date) {
    setQuery("");
    setView("today");
    refresh(date);
    window.scrollTo(0, 0);
  }

  const listProps = { open, save, isFavorite };
  let main;
  if (query.trim() || view === "saved") {
    const matches = findEntries(view === "saved" ? favorites : entries, query);
    const savedPage = view === "saved" && !query.trim();
    main = <><h1 className="page-title">{savedPage ? "我的收藏" : "搜索结果"}</h1>
      {matches.length ? <TopicList {...listProps} entries={matches} showSource label={savedPage ? undefined : `${matches.length} 条话题`} /> :
        <Empty title={savedPage ? "还没有收藏" : "没有匹配的话题"} glyph={savedPage ? "save" : "search"}
          message={savedPage ? "打开任一话题即可收藏。" : "试试其他关键词。"} />}
    </>;
  } else if (loading) {
    main = <Empty title="正在加载榜单…" glyph="clock" />;
  } else if (error) {
    main = <Empty title={error} action={() => refresh()} />;
  } else if (view === "history") {
    main = <History dates={board.dates} selectDate={selectDate} />;
  } else if (!board.date) {
    main = <Empty title="暂无榜单数据" message="采集完成后，热点将在这里显示。" glyph="clock" />;
  } else if (source) {
    const rows = entries.filter(entry => entry.source.id === source.id);
    main = <><PlatformHeading source={source} snapshots={board.snapshots} date={board.date} choose={choose} />
      {rows.length ? <TopicList {...listProps} entries={rows} source={source} /> : <Empty title="该日期暂无榜单" />}
    </>;
  } else {
    main = <Overview board={board} entries={entries} choose={choose} open={open} currentDate={currentDate} />;
  }

  return <div className="site-shell">
    <Sidebar platforms={board.platforms} view={view} source={sourceID} choose={choose} go={go} inactive={Boolean(detail)} />
    <div className="work-area" inert={Boolean(detail)}>
      <Header view={view} dates={board.dates} date={board.date} selectDate={selectDate} search={setQuery} query={query} loading={loading} />
      <main className="desktop-main" aria-busy={loading}>{main}</main>
    </div>
    {detail && <Detail entry={detail} favorite={isFavorite(detail)} save={save} dismiss={dismiss} />}
  </div>;
}

function Detail({ entry, favorite, save, dismiss }) {
  const close = useRef(null);
  const action = useRef(null);
  const { source, topic, snapshot } = entry;
  useEffect(() => { close.current.focus(); }, []);
  function onKey(event) {
    if (event.key === "Escape") dismiss();
    if (event.key !== "Tab") return;
    const edge = event.shiftKey ? close.current : action.current;
    if (document.activeElement === edge) {
      event.preventDefault();
      (event.shiftKey ? action.current : close.current).focus();
    }
  }

  return <div className="detail-overlay" onClick={event => { if (event.target === event.currentTarget) dismiss(); }}>
    <section className="detail-sheet" role="dialog" aria-modal="true" aria-labelledby="detail-title" onKeyDown={onKey}>
      <header><div><Badge source={source} size={20} /><span>{source.name}</span></div>
        <button type="button" ref={close} className="close" aria-label="关闭话题详情" onClick={dismiss}><Icon name="close" /></button>
      </header>
      <p className="detail-date">{dateText(snapshot.date).label} · {timeText(snapshot.updatedAt)} 更新</p>
      <h2 id="detail-title">{topic.title}</h2>
      <div className="detail-metrics">
        <div><span>榜单排名</span><strong>#{topic.rank}</strong></div>
        <div><span>{source.metric}</span><strong>{topic.value}</strong></div>
        <div><span>名次变化</span><Movement change={topic.change} /></div>
      </div>
      <button type="button" ref={action} className={`primary-button${favorite ? " is-saved" : ""}`} onClick={() => save(entry)} aria-pressed={favorite}>
        <Icon name="save" size={18} /><span>{favorite ? "已收藏" : "收藏话题"}</span>
      </button>
      <p className="detail-foot">{snapshot.sample ? "示例数据 · " : ""}{snapshot.date}</p>
    </section>
  </div>;
}
