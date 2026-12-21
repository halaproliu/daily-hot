## Decisions

- 采用 SwiftUI，最低 iOS 16，兼容 Xcode 15.2 和 Swift 5.9。界面参考项目已有的手机 Figma 原型。
- App 调用现有 Go HTTP API，数据继续由 MySQL 保存。开发模拟器默认连接本机 Go API，部署时配置 HTTPS 地址。
- 榜单模型、搜索、日期格式和收藏持久化放在本地 Swift Package。UI 使用期望的加载、空状态、失败重试及示例数据标记。
- 收藏按平台和话题 ID 去重，保留收藏时的日期和指标，跨日期和应用重启可读。
