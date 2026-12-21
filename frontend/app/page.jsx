import { loadBoard } from "../lib/api";
import { Dashboard } from "./dashboard";

export default async function Page({ searchParams }) {
  const query = await searchParams;
  const date = typeof query.date === "string" ? query.date : "";
  let board = null;
  let error = "";
  try {
    const response = await loadBoard(date);
    if (!response.ok) throw new Error(String(response.status));
    board = await response.json();
  } catch (cause) {
    error = cause.message === "404" ? "该日期没有榜单。" : "暂时无法加载榜单。";
  }
  return <Dashboard initialBoard={board} initialError={error}
    currentDate={new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Shanghai" }).format(new Date())}
    initialView={["history", "saved"].includes(query.view) ? query.view : "today"}
    initialSource={typeof query.source === "string" ? query.source : ""} />;
}
