## ADDED Requirements

### Requirement: 后端环境隔离

后端 SHALL 根据 `APP_ENV` 读取相应配置，且同名进程变量优先于配置文件。

#### Scenario: 测试环境使用独立数据库

- **WHEN** 在含开发及测试配置的目录以 `APP_ENV=test` 启动 Go 程序
- **THEN** 程序使用测试配置建立 MySQL 连接，忽略开发配置中的凭证

#### Scenario: 已有部署继续使用 DSN

- **WHEN** 进程显式传入 `MYSQL_DSN`
- **THEN** 后端沿用该连接方式，并将配置错误中的凭证保留在进程内

### Requirement: 统一库名

开发、测试和生产 SHALL 使用 `daily_hot` 作为库名。各环境通过独立 MySQL 实例隔离。

#### Scenario: 配置指定其他库名

- **WHEN** 数据库配置或 DSN 指向其他库名
- **THEN** 后端在连接前返回配置错误
