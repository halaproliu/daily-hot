## Why

本地 Go 服务需要从配置文件读取数据库账号等设置，并按开发、测试和生产环境隔离。

## What Changes

- 后端按 `APP_ENV` 加载所选环境的 dotenv 文件。
- 支持独立 MySQL 字段，兼容现有 `MYSQL_DSN`。
- 版本库只保存示例文件。测试同时覆盖配置规则和进程实际连接 MySQL。
