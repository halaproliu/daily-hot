import { Icon } from "./glyph";
import { boardStatus, dateText, entryKey, timeText } from "../lib/board";

const sourceDesign = {
  douyin: ["#171522", "#eeedf2", "note"],
  google: ["#2761ce", "#edf3ff", "google"],
  tiktok: ["#171522", "#eeedf2", "note"],
  xiaohongshu: ["#d4224c", "#fff0f3", "book"],
  weibo: ["#c65717", "#fff3e9", "weibo"],
  reels: ["#a52a88", "#faeefa", "reels"],
};

const navItems = [
  ["today", "home", "今日热点"], ["history", "clock", "历史榜单"], ["saved", "save", "我的收藏"],
];
const platformSubtitle = source => `${source.sub} · ${source.metric}`;
const boldLanguage = source => ["google", "tiktok", "reels"].includes(source.id) ? "en" : undefined;
const tint = source => ({ "--source-color": sourceDesign[source.id][0], "--source-tint": sourceDesign[source.id][1] });

export function Badge({ source, size = 21 }) {
  return <span className="source-badge" style={tint(source)}><Icon name={sourceDesign[source.id][2]} size={size} /></span>;
}

export function Sidebar({ platforms, view, source, go, choose, inactive }) {
  return <aside className="sidebar" inert={inactive}>
    <div className="brand"><span className="brand-mark"><Icon name="wave" size={23} /></span>
      <strong>热浪<span> / </span><small>RELANG</small></strong>
    </div>
    <nav className="main-nav" aria-label="主导航">
      {navItems.map(([value, icon, label]) => <button type="button" key={value}
        className={view === value ? "active" : ""} aria-current={view === value ? "page" : undefined} onClick={() => go(value)}>
        <Icon name={icon} size={18} /><span>{label}</span>
      </button>)}
    </nav>
    <div className="side-section"><p>平台榜单</p>
      <nav className="source-nav" aria-label="平台榜单">
        {platforms.map(platform => <button type="button" key={platform.id}
          className={view === "today" && platform.id === source ? "active" : ""} onClick={() => choose(platform.id)}>
          <Badge source={platform} size={15} /><span>{platform.name}</span>
        </button>)}
      </nav>
    </div>
    <div className="side-footer"><span className="footer-glyph"><Icon name="clock" size={18} /></span>
      <div><strong>每日更新</strong><span>08:00 · 北京时间</span></div>
    </div>
  </aside>;
}

export function Header({ view, dates, date, selectDate, search, query, loading }) {
  return <header className="topbar">
    <div className="breadcrumb"><span>热点中心</span><Icon name="chevron" size={13} />
      <strong>{navItems.find(([value]) => value === view)?.[2]}</strong>
    </div>
    <div className="top-tools">
      <label className="search"><Icon name="search" size={17} />
        <input type="search" aria-label="搜索热点" placeholder="搜索热点…" value={query} onChange={event => search(event.target.value)} />
      </label>
      <label className="date-control">
        <Icon name="calendar" size={17} /><span>{dateText(date).label}</span><Icon name="down" size={13} />
        <select aria-label="选择榜单日期" value={date} disabled={loading || dates.length === 0} onChange={event => selectDate(event.target.value)}>
          {!date && <option value="">暂无日期</option>}
          {dates.map(day => <option key={day} value={day}>{dateText(day).label} · {dateText(day).weekday}</option>)}
        </select>
      </label>
    </div>
  </header>;
}

function HeroArt() {
  const heights = [29, 43, 37, 55, 42, 76, 65, 90, 75, 108, 95, 126, 111, 149, 129, 171, 144, 190, 170, 211];
  return <div className="hero-art" aria-hidden="true">
    <div className="hero-rings">{[0, 1, 2, 3].map(index => <div className={`ring ring-${index}`} key={index} />)}</div>
    <div className="hero-bars">{heights.map((height, index) => <i key={height} style={{ height, opacity: .26 + index * .032 }} />)}</div>
    <i className="hero-orb orb-one" /><i className="hero-orb orb-two" /><i className="hero-orb orb-three" />
  </div>;
}

function Status({ snapshots }) {
  if (!snapshots.length) return null;
  const { time, label } = boardStatus(snapshots);
  return <div className="update-status"><i /><span>{time} 已更新</span>
    {label && <><span className="status-divider" /><span>{label}</span></>}
  </div>;
}

export function Movement({ change }) {
  if (!change) return <span className="movement flat" aria-label="名次持平">—</span>;
  const up = change > 0;
  return <span className={`movement ${up ? "up" : "down"}`} aria-label={`${up ? "上升" : "下降"}${Math.abs(change)}名`}>
    <Icon name={up ? "arrowUp" : "arrowDown"} size={12} /><span>{Math.abs(change)}</span>
  </span>;
}

function TopicRow({ entry, open, save, expanded, showSource, favorite }) {
  const { source, topic } = entry;
  return <li className={`topic-row${expanded ? " expanded" : ""}`}>
    <button type="button" className="topic-button" onClick={event => open(entry, event.currentTarget)}>
      <span className={`rank${topic.rank <= 3 ? " rank-hot" : ""}`}>{String(topic.rank).padStart(2, "0")}</span>
      <span className="topic-copy"><strong>{topic.title}</strong>
        {showSource && <span className="topic-source"><i style={tint(source)} />{source.name} · {source.metric}</span>}
      </span>
      <span className="topic-value">{topic.value}</span><Movement change={topic.change} />
    </button>
    {expanded && <button type="button" className={`row-save${favorite ? " is-saved" : ""}`}
      aria-label={favorite ? "取消收藏" : "收藏"} aria-pressed={favorite} onClick={() => save(entry)}><Icon name="save" size={17} /></button>}
  </li>;
}

export function Empty({ title, message, glyph = "search", action }) {
  return <section className="list-panel empty-state" aria-live="polite">
    <Icon name={glyph} size={28} /><h3>{title}</h3>{message && <p>{message}</p>}
    {action && <button type="button" className="panel-action" onClick={action}>重试</button>}
  </section>;
}

export function TopicList({ entries, open, save, isFavorite, source, showSource, label }) {
  return <section className="list-panel">
    {label && <h2>{label}</h2>}
    <div className="list-legend"><span>排名</span><span>话题</span><span>{source?.metric || "平台指标"}</span><span>升降</span><span /></div>
    <ol>{entries.map(entry => <TopicRow key={entryKey(entry)} entry={entry} open={open} save={save} expanded
      showSource={showSource} favorite={isFavorite(entry)} />)}</ol>
  </section>;
}

export function Overview({ board, entries, choose, open, currentDate }) {
  const { label, weekday } = dateText(board.date);
  const { time, sample } = boardStatus(board.snapshots);
  const latestSample = sample && board.snapshots.every(row => row.sample) && board.date === board.dates[0];
  return <>
    <section className="hero"><HeroArt /><div className="hero-content">
      <div className="hero-date"><i /><span>{board.date.replaceAll("-", ".")} · {weekday}</span></div>
      <h1>{currentDate === board.date || latestSample ? "今日热点" : label + "热点"}</h1>
      <p>六大平台的热榜与搜索趋势，一处速览。</p>
      <div className="hero-stats">
        <div><strong>{String(board.snapshots.length).padStart(2, "0")}</strong><span>平台</span></div>
        <div><strong>{String(entries.length).padStart(2, "0")}</strong><span>热点条目</span></div>
        <div><strong>{time}</strong><span>榜单更新时间</span></div>
      </div>
    </div></section>
    <div className="section-header"><div><h2>平台热榜</h2><p>查看各平台排名前 4 的热点</p></div><Status snapshots={board.snapshots} /></div>
    <div className="platform-grid">{board.platforms.map(source => {
      const rows = entries.filter(entry => entry.source.id === source.id).slice(0, 4);
      return <section className="platform-card" key={source.id}><header className="card-header">
        <Badge source={source} /><div><h3 lang={boldLanguage(source)}>{source.name}</h3><p>{platformSubtitle(source)}</p></div>
        <button type="button" className="card-link" aria-label={`查看${source.name}榜单`} onClick={() => choose(source.id)}><Icon name="right" size={18} /></button>
      </header>
      {rows.length > 0 ? <ol className="card-list">{rows.map(entry => <TopicRow key={entryKey(entry)} entry={entry} open={open} />)}</ol> : <p className="card-empty">该日期暂无榜单</p>}
      </section>;
    })}</div>
  </>;
}

export function PlatformHeading({ source, snapshots, date, choose }) {
  return <div className="single-top">
    <button type="button" className="back-button" onClick={() => choose("")}><Icon name="back" size={17} /><span>全部平台</span></button>
    <div className="platform-heading"><Badge source={source} size={25} />
      <div><h1 lang={boldLanguage(source)}>{source.name}</h1><p>{platformSubtitle(source)} · {dateText(date).label}</p></div>
    </div>
    <Status snapshots={snapshots.filter(snapshot => snapshot.platform === source.id)} />
  </div>;
}

export function History({ dates, selectDate }) {
  return <><h1 className="page-title">历史榜单</h1>{!dates.length ? <Empty title="暂无历史榜单" glyph="calendar" /> :
    <section className="history-list">{dates.map(date => <button type="button" className="history-row" key={date} onClick={() => selectDate(date)}>
      <span className="history-icon"><Icon name="calendar" /></span>
      <span className="history-copy"><strong>{dateText(date).label} · {dateText(date).weekday}</strong><span>{date}</span></span>
      <Icon name="right" size={19} />
    </button>)}</section>}</>;
}
