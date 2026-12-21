const icons = {
  wave: <><path d="M2 13c3.6 0 3.4-7 7-7s3.4 12 7 12 3.4-7 6-7"/><path d="M2 18c2.1 0 3.5-2 4.5-4m11-3c1-2 2.4-4 4.5-4" opacity=".48"/></>,
  home: <><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></>,
  clock: <><circle cx="12" cy="12" r="8.5"/><path d="M12 7.5v5l3.5 2"/></>,
  save: <><path d="M6 5a1.5 1.5 0 0 1 1.5-1.5h9A1.5 1.5 0 0 1 18 5v15l-6-4-6 4z"/></>,
  search: <><circle cx="10.7" cy="10.7" r="5.7"/><path d="m15 15 4.5 4.5"/></>,
  calendar: <><rect x="4" y="5.5" width="16" height="15" rx="2"/><path d="M8 3.5v4m8-4v4M4 10h16m-12 5h3"/></>,
  down: <><path d="m6 9 6 6 6-6"/></>,
  chevron: <><path d="m9 6 6 6-6 6"/></>,
  right: <><path d="M4 12h15m-6-6 6 6-6 6"/></>,
  back: <><path d="M20 12H5m6-6-6 6 6 6"/></>,
  arrowUp: <><path d="M12 19V5m-5 5 5-5 5 5"/></>,
  arrowDown: <><path d="M12 5v14m-5-5 5 5 5-5"/></>,
  note: <><path d="M14 4v12a3.6 3.6 0 1 1-3.6-3.6M14 4c.4 3.4 2.6 5.1 5.5 5.3" strokeWidth="2.5"/></>,
  google: <><path d="M20 12h-8m4.8-5.5a7.1 7.1 0 1 0 2.5 7.8" strokeWidth="2.7"/></>,
  book: <><rect x="5" y="4" width="14" height="16" rx="3"/><path d="M9 8h6m-6 4h6m-6 4h3"/></>,
  weibo: <><path d="M5.6 12.7c2.7-3.1 5.3-4.1 7.3-3.2 1.4.7.4 1.7 1.7 1.9 2.6.4 3.2 2.2 1.7 4.1-2 2.6-7.3 3.9-10.5 2.4-2.1-1.1-1.8-3.4-.2-5.2Zm9.4-6a4 4 0 0 1 4 4m-3.1-6.3a6 6 0 0 1 5.5 5.5"/><ellipse cx="9.8" cy="14.8" rx="1.8" ry="1.2"/></>,
  reels: <><rect x="4" y="4" width="16" height="16" rx="4"/><path d="M4 9h16m-9 3v5l4-2.5zM8 4l3 5m3-5 3 5"/></>,
  close: <><path d="m6 6 12 12M18 6 6 18"/></>,
  trend: <><path d="m3 17 6-6 4 4 7-8m-5 0h5v5"/></>,
};

export function Icon({ name, size = 20 }) {
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor"
    strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{icons[name]}</svg>;
}
