const sources = [
  { id: "douyin", name: "抖音", sub: "热榜", color: "#171522", tint: "#eeedf2", metric: "热度", icon: "note", topics: [
    ["冬日里的第一场雪", "912.6万", 3], ["在家复刻圣诞热红酒", "784.2万", 2], ["打工人年末精神状态", "659.8万", -1], ["当北方人第一次见到海", "532.1万", 0], ["年末相册里的快乐碎片", "421.5万", 4], ["原来羽绒服还可以这样穿", "376.8万", -2],
  ] },
  { id: "google", name: "Google Trends", lang: "en", short: "Google", sub: "搜索趋势", color: "#2761ce", tint: "#edf3ff", metric: "搜索量", icon: "google", topics: [
    ["Winter solstice 2026", "200万+", 2], ["The Geminid meteor shower", "100万+", 0], ["Holiday markets near me", "50万+", 4], ["Best movies of 2026", "20万+", -2], ["Winter travel ideas", "10万+", 1], ["Hot chocolate recipes", "5万+", -1],
  ] },
  { id: "tiktok", name: "TikTok", lang: "en", sub: "热门话题", color: "#171522", tint: "#eeedf2", metric: "播放量", icon: "note", topics: [
    ["#WinterReset", "1280万", 5], ["#DecemberDiaries", "860万", 2], ["#CozySeason", "643万", -1], ["#YearInReview", "520万", 0], ["#HolidayBaking", "415万", 3], ["#SnowDayVlog", "300万", -2],
  ] },
  { id: "xiaohongshu", name: "小红书", sub: "热门笔记话题", color: "#d4224c", tint: "#fff0f3", metric: "热度", icon: "book", topics: [
    ["不费力的冬天通勤穿搭", "186.4万", 3], ["周末去看一场日落", "152.8万", 1], ["下班后的一人食日记", "118.3万", 0], ["年底断舍离挑战", "96.5万", -2], ["小户型也能拥有节日氛围", "84.1万", 2], ["居家拍出冬日胶片感", "60.2万", -1],
  ] },
  { id: "weibo", name: "微博", sub: "热搜榜", color: "#c65717", tint: "#fff3e9", metric: "热度", icon: "weibo", topics: [
    ["多地迎来今冬初雪", "423.9万", 4], ["年末电影片单", "308.6万", 1], ["这个周末适合去哪里", "252.7万", -1], ["年度关键词投票", "199.4万", 0], ["打卡冬日里的花市", "152.6万", 2], ["跨年倒数两周", "106.8万", -2],
  ] },
  { id: "reels", name: "Instagram Reels", lang: "en", short: "Reels", sub: "热门短视频话题", color: "#a52a88", tint: "#faeefa", metric: "播放量", icon: "reels", topics: [
    ["December photo dump", "960万", 4], ["Christmas market POV", "682万", 0], ["Slow mornings aesthetic", "518万", 2], ["2026 recap transition", "436万", -1], ["Snowy street walks", "380万", 3], ["Cozy apartment tour", "295万", -2],
  ] },
];

const snapshots = [
  { id: "2026-12-19", label: "12月19日", day: "星期六", relative: "今日", time: "08:00" },
  { id: "2026-12-18", label: "12月18日", day: "星期五", relative: "昨日", time: "08:00" },
  { id: "2026-12-17", label: "12月17日", day: "星期四", relative: "前日", time: "08:00" },
];

function listFor(source, date) {
  const offset = snapshots.findIndex(item => item.id === date);
  const yesterday = {
    douyin: [2, 0, 3, 1, 4, 5],
    google: [0, 3, 1, 5, 2, 4],
    tiktok: [4, 2, 1, 3, 0, 5],
    xiaohongshu: [1, 0, 2, 5, 4, 3],
    weibo: [3, 1, 2, 4, 0, 5],
    reels: [1, 3, 0, 5, 2, 4],
  }[source.id];
  const rankings = [[0, 1, 2, 3, 4, 5], yesterday, [3, 1, 0, 5, 2, 4]];
  const order = rankings[offset];
  const previous = rankings[offset + 1];
  return order.map((topicIndex, index) => {
    const [title, value, sampleChange] = source.topics[topicIndex];
    const amount = offset ? value.replace(/[\d.]+/, number =>
      (Number(number) * (1 - offset * .12)).toFixed(number.includes(".") ? 1 : 0)
    ) : value;
    return {
      id: topicIndex, title, value: amount, rank: index + 1,
      change: previous ? previous.indexOf(topicIndex) - index : sampleChange,
    };
  });
}
