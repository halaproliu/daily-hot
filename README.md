# 热浪 · 每日热点

网站使用 Next.js、Go 和 MySQL，覆盖抖音、Google Trends、TikTok、小红书、微博和 Instagram Reels。Figma 网站和 App 原型也保存在项目中。

## 运行网站

需要 Node.js 20.9+、Go 1.23+ 和 MySQL 8.0+。在 MySQL 创建专用数据库及应用账号，使用 `utf8mb4`。首次配置时，在项目根目录执行以下命令，再编辑 `backend/.env.development` 填入本地账号和密码。

如果看到 `invalid go version '1.23.0'`，先用 `go version` 和 `command -v go` 检查终端调用的版本和路径。将 Go 1.23 或更新版本的 `bin` 目录放到 `PATH` 前面，再运行迁移。[Go 工具链文档](https://go.dev/doc/toolchain)

```sh
cp -n "backend/.env.development.example" "backend/.env.development"
```

| 后端环境 | 选择方式 | 配置模板 |
| --- | --- | --- |
| 开发 | 默认，或 `APP_ENV=development` | [backend/.env.development.example](backend/.env.development.example) |
| 测试 | `APP_ENV=test` | [backend/.env.test.example](backend/.env.test.example) |
| 生产 | `APP_ENV=production` | [backend/.env.production.example](backend/.env.production.example) |

Go 从启动工作目录读取配置。对于项目内启动，请进入 `backend`。优先级从高到低为同名进程环境变量、`.env.<环境>.local`、`.env.<环境>`。开发环境还会按此顺序回退至 `.env.local` 和 `.env`。数据库配置使用 `MYSQL_HOST`、`MYSQL_PORT`、`MYSQL_DATABASE`、`MYSQL_USER` 和 `MYSQL_PASSWORD`，Unix socket 可用 `MYSQL_SOCKET`。设置了非空 `MYSQL_DSN` 时，连接使用该 DSN。含 `$` 或 `#` 的密码可用单引号包裹。实际配置文件已加入 Git 忽略规则。

开发、测试和生产的逻辑库名均为 `daily_hot`。使用不同的 MySQL 实例，以及各自的主机、端口或 socket 和账号进行隔离。`MYSQL_DATABASE` 可省略，默认就是 `daily_hot`；如果使用 `MYSQL_DSN`，其中的库名必须为 `daily_hot`。

```sh
cd "backend"
go run ./cmd/hotspots migrate
go run ./cmd/hotspots seed
go run ./cmd/hotspots serve
```

`seed` 导入示例快照，可根据需要跳过。HTTP 默认监听 `127.0.0.1:8080`，可用 `HTTP_ADDR` 修改。要用独立测试配置启动，可执行 `APP_ENV=test go run ./cmd/hotspots serve`。

```sh
cd frontend
npm ci
npm run dev
```

网站默认访问 `http://localhost:3000`。前端服务端用 `HOTSPOTS_API_URL` 指定 Go 服务地址，默认 `http://127.0.0.1:8080`。如需覆盖，可在 `frontend/.env.development.local` 或 `frontend/.env.production.local` 设置该地址。发布前可用 `npm run build` 和 `npm run start` 验证生产构建。[Next.js 环境变量文档](https://nextjs.org/docs/app/guides/environment-variables)

## GitHub Pages

[网站](https://halaproliu.github.io/daily-hot/) · [Actions 发布记录](https://github.com/halaproliu/daily-hot/actions/workflows/pages.yml) · [Pages 设置](https://github.com/halaproliu/daily-hot/settings/pages)

Pages 入口位于 `frontend/pages-site/`，与动态网站共用 Next.js 布局和榜单组件。仅上传 `frontend/pages-site/out/`，不部署 Go、MySQL 或 Next.js 服务端。原有 `npm run dev` 和 `npm run build` 用法保持不变。

1. 首次发布时，在仓库 **Settings → Pages → Build and deployment → Source** 中选择 **GitHub Actions**。如果之前的工作流只执行了检查，在 **Actions → Web · GitHub Pages** 手动运行一次。
2. 合并请求执行单元测试、静态构建和 Chrome 端到端测试。推送网站相关文件到 `master` 或从默认分支手动触发时，验证通过后自动部署。GitHub 返回的站点路径用于生成脚本、CSS 和字体地址。
3. 默认导出仓库中的三天六平台示例，页面保留「示例数据」标识。若需要每日更新，在 **Settings → Secrets and variables → Actions → Variables** 中设置 `PAGES_API_URL`，值为允许公开的 Go API 的 HTTPS 源地址，例如 `https://api.example.com`。设置后可手动运行一次，以后每天北京时间 08:37 计划刷新。

构建时读取 `/api/snapshots` 和指定日期的快照，发布最近 30 个上榜日。浏览器只读取站点内 JSON，无需访问本机数据库。导出的数据会公开，请勿配置含账号、令牌的 URL。已配置的数据源读取失败时，工作流停止发布，保留上一次成功版本。

本地验收在 `frontend/` 下执行，先用 `npm ci` 安装依赖，再运行以下命令。默认站点前缀为 `/daily-hot`。根路径测试需在构建和测试时都传入空的 `PAGES_BASE_PATH`。使用其他系统时可用本机 Chrome 可执行文件路径替换示例值。

```sh
npm test
npm run build:pages
RELANG_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" npm run test:pages
```

## 运行原生 iOS App

使用 Xcode 15.2 和 iOS 17.2 模拟器，App 最低支持 iOS 16。先按上方步骤启动 Go API，再在项目根目录打开工程并选择 `Relang` scheme。

```sh
open "ios/Relang.xcodeproj"
```

在 Xcode 顶部运行目标中选择 `Relang iPhone 15`，按 `⌘R` 构建并运行热浪。只需显示模拟器窗口时，在菜单栏选择 **Xcode → Open Developer Tool → Simulator**。若运行目标没有该名称，可选其他已安装的 iOS 16 及以上 iPhone 模拟器。

Debug 模拟器默认访问 `http://localhost:8080`。可在 Xcode 的 Run scheme 环境变量设置 `HOTSPOTS_API_URL`。真机和 Release 使用可访问的 HTTPS API，Release 在构建设置中提供 `HOTSPOTS_API_URL`，例如在 `xcodebuild` 命令末尾传入 `HOTSPOTS_API_URL=https://api.example.com`。

「今日」读取最新入库的榜单，来源日期按北京时间显示。App 回到前台时立即检查更新，持续在前台使用时每 15 分钟检查一次，保留搜索词和平台筛选。切到后台后暂停检查，服务器仍按自己的采集计划运行。

选择具体日期后，App 会停留在当天的榜单。下拉可手动刷新该日期，点击底部「今日」恢复自动更新。收藏保存在设备上。

点「历史」右上角的搜索按钮，可用标题或平台名称跨日搜索。每页最多查询 7 个有榜单的日期，点击「更早」继续查看。关键词仅在设备上匹配。点击话题查看当天排名和指标，点击「当天榜单」进入完整榜单。若部分日期暂时无法读取，可单独重试。关闭搜索即返回日期列表。

App 在系统缓存目录中只保存最近一次成功加载的最新榜单。断网或服务暂时不可用时，页面会标出缓存日期，仍可搜索、打开话题或点击「重试」。首次使用、缓存已被系统清理、服务地址或指定日期不匹配时，无法使用离线副本。服务明确返回 404 时也不会显示旧榜单。

[iOS 今日热点](previews/ios-today.png) · [六平台历史榜单](previews/ios-archive.png) · [跨日搜索](previews/ios-history-search.png) · [话题详情](previews/ios-detail.png) · [离线阅读](previews/ios-cached.png)

### 验证 iOS App

从项目根目录运行以下测试。Swift 集成测试和 XCUITest 需要已启动的本地 Go API 及多个上榜日期。界面测试使用 2026-12-18 和 2026-12-19 的抖音、Reels 示例，可在 `backend/` 中执行 `go run ./cmd/hotspots seed` 导入。模拟器测试通过 API 读取榜单，收藏写入模拟器本地。使用 `xcrun simctl list devices available` 查看设备名称，下面使用本项目的 `Relang iPhone 15`。

```sh
RELANG_IOS_E2E_URL=http://localhost:8080 swift test --package-path "ios"
xcodebuild test -project "ios/Relang.xcodeproj" -scheme Relang \
  -destination 'platform=iOS Simulator,name=Relang iPhone 15,OS=17.2' \
  -parallel-testing-enabled NO
```

单独运行单元测试可用 `swift test --package-path "ios"`。故障恢复用例通过本机测试服务模拟一次 HTTP 503，其余请求转发到 Go API。首页、历史榜、跨日搜索、话题详情和离线阅读截图保存在 Xcode 测试报告的附件中。

## 每日采集

| 平台 | 数据源与配置 |
| --- | --- |
| Google Trends | 设置 `HOTSPOTS_GOOGLE_REGION`，例如 `US`，读取该地区的 Trending Now RSS。搜索量保留 RSS 提供的估算区间。 |
| 抖音 | 设置 `HOTSPOTS_DOUYIN_CLIENT_KEY` 和 `HOTSPOTS_DOUYIN_CLIENT_SECRET`。抖音开放平台应用需要开通 `hotsearch` 权限。 |
| TikTok | 设置 `HOTSPOTS_TIKTOK_ADVERTISER_ID` 和 `HOTSPOTS_TIKTOK_ACCESS_TOKEN`，使用开通热门标签接口权限的 TikTok Business 广告账号。可设置 `HOTSPOTS_TIKTOK_REGION`，默认 `US`。榜单采用同一地区最近一天的播放量。 |
| 小红书、微博 | 可使用 DataXAPI。分别设定 `HOTSPOTS_XIAOHONGSHU_DATAXAPI_KEY`、`HOTSPOTS_WEIBO_DATAXAPI_KEY`，以及各自同前缀的 `_DATAXAPI_MAX_PRICE` 单次美元上限。小红书取创作灵感首屏，微博取有名次的热搜条目。 |
| Instagram Reels | 可设 `HOTSPOTS_REELS_SCRAPECREATORS_KEY`，采集 Scrape Creators 的近 7 天热门 Reels 样本和可用的播放量。榜单顺序沿用供数商。 |

六个平台均可使用对应的 `HOTSPOTS_<平台>_URL` 接入授权 JSON 数据源，平台代号为 `DOUYIN`、`GOOGLE`、`TIKTOK`、`XIAOHONGSHU`、`WEIBO` 和 `REELS`。每个平台选择一种方式。JSON 数据源使用 HTTPS，可设置同前缀的 `_TOKEN` 用于 Bearer 认证。密钥和令牌只配置在后端进程。

Go 向 JSON 数据源发送 `GET` 并传入北京时间日期参数 `date=YYYY-MM-DD`。响应须包含相同日期及按名次排序的条目。每个条目使用稳定 ID，`value` 为该平台展示的指标文本。

```json
{"date":"2026-12-19","topics":[{"id":"topic-01","title":"冬至","value":"500万"}]}
```

配置 MySQL 与数据源后，在 `backend` 执行 `go run ./cmd/hotspots worker`，北京时间 08:00 起执行采集，失败的平台当天每 15 分钟重试。可执行 `go run ./cmd/hotspots collect` 立即尝试一次。按平台联调时，可执行 `go run ./cmd/hotspots collect tiktok`，只读取该平台的配置并采集当天尚未入库的榜单。实时数据源按北京时间采集日归档。

来源文档：[Google Trends 导出说明](https://support.google.com/trends/answer/3076011) · [抖音实时热点词](https://open.douyin.com/platform/resource/docs/openapi/data-open-service/hot-video-data/get-current-hot-words/) · [TikTok 热门标签文档镜像](https://www.petworldai.com/project/tiktok-business-api/1825119032526849.html) · [DataXAPI 小红书](https://dataxapi.com/zh/apis/xiaohongshu/trends/list/) · [DataXAPI 微博](https://dataxapi.com/apis/weibo/trends/list/) · [Scrape Creators Reels](https://docs.scrapecreators.com/v1/instagram/reels/trending/)。

## MySQL 榜单存储

[建表 SQL](backend/hotspots/schema.sql) 定义两张 InnoDB 表。

| 表 | 唯一键 | 存储内容 |
| --- | --- | --- |
| `snapshots` | 北京日期、平台 | 榜单抓取时间及示例数据标记 |
| `topics` | 北京日期、平台、话题 ID | 标题、平台原始指标文本、名次和名次变化 |

Go 采集器先向已启用的平台拉取榜单并校验，再在同一个事务内写入快照和条目。每个平台每天保存一份榜单，写入失败时可继续查询已有快照。网站通过 Go API 读取此数据库，可切换日期查看历史。

## 测试

- Go 单元测试使用 `cd backend && go test ./...`。
- Next.js 单元测试使用 `cd frontend && npm test`。
- 完整验收需要两个独立的 MySQL 测试实例，以及 Chromium。两个实例均创建名为 `daily_hot` 的库。在专用测试库执行下面的标记 SQL，再把 `RELANG_TEST_MYSQL_DSN` 和 `RELANG_BROWSER_MYSQL_DSN` 分别指向它们。运行 `cd frontend && npx playwright install chromium` 安装测试浏览器，也可设置 `RELANG_CHROME` 指向现有 Chrome。然后在项目根目录执行 `bash scripts/test-stack.sh`。
- 按 [OpenSpec 任务清单](spec/changes/full-stack-hotspots/tasks.md) 更新验收结果。

```sql
USE daily_hot;
CREATE TABLE IF NOT EXISTS _relang_test_only (
    id TINYINT PRIMARY KEY,
    purpose VARCHAR(32) NOT NULL
);
INSERT IGNORE INTO _relang_test_only (id, purpose) VALUES (1, 'relang-integration');
```

## 原始浏览器原型

- 网站入口为 [index.html](index.html)。总览每个平台展示前四条，点击卡片右上角箭头查看完整样例榜单。
- App 入口为 [app.html](app.html)。横向平台筛选与纵向榜单配合，底部可切换今日、历史和收藏。
- 两端均可搜索示例热点、切换日期、打开话题详情并收藏。收藏存储在浏览器本地。

用浏览器直接打开入口文件，或在当前目录执行 `python3 -m http.server 8000` 后访问 `http://localhost:8000/` 和 `http://localhost:8000/app.html`。

## 导入 Figma

本目录中的 Figma 开发插件会创建「热浪 · 网站」和「热浪 · App」两个设计页，共 22 个画板。文字、图标、背景、图形和布局分层可编辑。可从任一端的「今日热点」画板进入原型，试点平台切换、历史、收藏页和抖音首条示例详情。

1. 用 Figma 桌面版打开一个有编辑权限的 Design 文件。
2. 在画布菜单选择 **Plugins → Development → Import plugin from manifest…**，打开 [figma/manifest.json](figma/manifest.json)。
3. 在 **Plugins → Development** 运行「热浪 · 网站与 App 设计」。

首次导入需要同时保留 `figma/manifest.json` 和 `figma/code.js`。运行时会新增设计页。详见 [Figma 开发插件导入说明](https://help.figma.com/hc/en-us/articles/360042786733-Create-a-classic-plugin-for-development)。

## 设计预览

- [网站总览](previews/web.png) · [网站详情](previews/web-detail.png)
- [App 总览](previews/app.png) · [App 详情](previews/app-detail.png)

界面以 1440 × 963 的桌面画板和 390 × 844 的手机画板为基准。榜单保留平台指标名称，包括热度、搜索量和播放量。

修改界面后，可运行 `node scripts/build-figma.cjs` 重新导出设计插件和预览。脚本使用本地 Google Chrome。其他安装路径可用 `RELANG_CHROME` 指定。
