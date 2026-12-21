import "../../styles.css";
import "../../website.css";
import "./system.css";

export const metadata = { title: "热浪 · 每日热点", description: "六大平台的热榜与搜索趋势" };

export default function Layout({ children }) {
  return <html lang="zh-CN"><body>{children}</body></html>;
}
