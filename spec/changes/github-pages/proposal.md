## Why

GitHub Pages 只提供静态托管，当前 Next.js 页面在请求时读取 Go 服务，切换日期时还会调用服务端代理。

## What Changes

- 为现有 Next.js 网站增加独立的静态导出入口，支持项目子路径和根路径。
- 在 GitHub Actions 中验证、构建和发布网站。保留原有动态网站和 Go 服务的启动方式。
