## Decisions

- Go 通过 MySQL 驱动和事务写入榜单。每个平台在同一北京时间日期只有一份快照，写入失败时保留原快照。
- Go API 返回支持的平台、可选快照日期及该日实际可用榜单。Next.js 通过同源代理访问后端，收藏保存在浏览器本地。
- Next.js App Router 复用网站视觉样式和字体，以 React 渲染交互。榜单条目从 API 返回。
- 采集程序以北京时间 08:00 为计划时间。平台上游通过部署环境配置并提供统一 JSON 格式，授权令牌仅在 Go 进程内使用。缺少生产上游配置时使用可明确区分的示例快照或呈现无榜单状态。
- 验收环境使用隔离的 MySQL、实际 Go HTTP 服务、Next.js 和浏览器。采集以本地可控 HTTP 数据源验证成功、失败与重试，生产上游另行联调。

## 生产数据源

Google Trends 使用地区 RSS 导出，抖音使用官方热点词接口并缓存应用令牌。两者按北京时间采集日保存榜单，顺序和指标沿用上游。Google 用地区及标准化热词追踪名次，抖音用标准化热点词追踪名次。缺失指标显示为 `—`。

TikTok Business 的 Discovery 热门标签接口提供地区和时间范围筛选。项目使用最近一天窗口、地区播放量与上游排名。小红书和微博可显式配置 DataXAPI，选择创作灵感首屏和实时热搜榜。按北京时间核对快照日期，传入单次美元上限，以平台、榜单和日期生成重试幂等键。Reels 可直接使用 Scrape Creators 的近 7 天热门样本，按其返回顺序保存，缺失播放量用 `—`。

`collect [platform]` 可限定单一平台读取配置和采集，并复用当天已保存快照的跳过规则。

- [Google Trends](https://support.google.com/trends/answer/3076011) · [抖音榜单权限](https://open.douyin.com/platform/resource/docs/accession-guide/type-and-permission)
- [TikTok Creative Center](https://ads.tiktok.com/resources/help/article/how-to-use-trends) · [TikTok Research API](https://developers.tiktok.com/docs/en/research-api-faq/) · [Meta Insights](https://developers.facebook.com/docs/insights/overview/)
- [微博数据中心](https://data.weibo.com/datacenter/interface) · [小红书开放平台](https://open.xiaohongshu.com/document/developer)
- [TikTok 热门标签文档镜像](https://www.petworldai.com/project/tiktok-business-api/1825119032526849.html) · [DataXAPI 小红书](https://dataxapi.com/zh/apis/xiaohongshu/trends/list/) · [DataXAPI 微博](https://dataxapi.com/apis/weibo/trends/list/) · [DataXAPI 计费与幂等说明](https://dataxapi.com/docs/billing/)
- [Scrape Creators Reels 样本接口](https://docs.scrapecreators.com/v1/instagram/reels/trending/)
