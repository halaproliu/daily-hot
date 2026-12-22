"use client";

import { useEffect, useState } from "react";
import { Dashboard } from "../../app/dashboard";
import { snapshotPath } from "../paths";

export default function PagesHome() {
  const [params, setParams] = useState(null);
  useEffect(() => setParams(new URLSearchParams(window.location.search)), []);
  if (!params) return <main aria-busy="true">正在加载榜单…</main>;
  const view = params.get("view");
  return <Dashboard initialView={["history", "saved"].includes(view) ? view : "today"}
    initialSource={params.get("source") || ""} initialDate={params.get("date") || ""}
    snapshotPath={snapshotPath} initialError=""
    currentDate={new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Shanghai" }).format(new Date())} />;
}
