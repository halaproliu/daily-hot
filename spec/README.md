# OpenSpec 清单

本项目将规格和变更文档放在根目录 `spec/`。

| 变更 | 文档 | 状态 |
| --- | --- | --- |
| 从 Figma 实现热点榜单网站 | [提案](changes/implement-figma-website/proposal.md) · [需求和验收场景](changes/implement-figma-website/specs/hotspot-website/spec.md) · [设计实施方式](changes/implement-figma-website/design.md) · [任务清单](changes/implement-figma-website/tasks.md) | 已实现并通过浏览器验收 |

上表记录网站 UI 的设计还原。全栈实现与采集验收见下方任务。

## 全栈迁移

[提案](changes/full-stack-hotspots/proposal.md) · [设计](changes/full-stack-hotspots/design.md) · [需求与验收场景](changes/full-stack-hotspots/specs/hotspot-system/spec.md) · [顺序任务与测试门槛](changes/full-stack-hotspots/tasks.md)

MySQL、Go API、Next.js 网站、每日采集、六平台数据源适配和按平台采集命令均已通过单元与本地端到端测试。Google Trends 美国榜单已经通过真实采集验收，其余五个平台待授权联调。

## 环境配置

[提案](changes/environment-config/proposal.md) · [设计](changes/environment-config/design.md) · [需求](changes/environment-config/specs/backend-environment/spec.md) · [任务与测试](changes/environment-config/tasks.md)

## 原生 iOS App

[提案](changes/native-ios-app/proposal.md) · [设计](changes/native-ios-app/design.md) · [需求](changes/native-ios-app/specs/ios-hotspots/spec.md) · [任务清单](changes/native-ios-app/tasks.md)

SwiftUI 首版包含榜单、历史、搜索、收藏与刷新重试。首版验收记录见任务清单。

## iOS 离线阅读与自动刷新

[提案](changes/ios-daily-refresh/proposal.md) · [设计](changes/ios-daily-refresh/design.md) · [需求](changes/ios-daily-refresh/specs/ios-hotspots/spec.md) · [任务清单](changes/ios-daily-refresh/tasks.md)

App 可离线阅读上次加载的「今日」榜单，回到前台和持续使用期间会自动检查更新。已通过 10 项 Swift 单元测试、2 项本地 Go/MySQL 端到端测试和 5 项 iOS 17.2 模拟器界面测试。

## iOS 历史榜单跨日搜索

[提案](changes/ios-history-search/proposal.md) · [设计](changes/ios-history-search/design.md) · [需求](changes/ios-history-search/specs/ios-hotspots/spec.md) · [任务清单](changes/ios-history-search/tasks.md)

历史搜索支持按日期分组、翻页、部分失败重试、查看话题和跳转当天榜单。已通过单元测试、本地 Go/MySQL 读取和模拟器交互验收。

## GitHub Pages 网站

[提案](changes/github-pages/proposal.md) · [设计](changes/github-pages/design.md) · [需求](changes/github-pages/specs/web-pages/spec.md) · [任务清单](changes/github-pages/tasks.md)
