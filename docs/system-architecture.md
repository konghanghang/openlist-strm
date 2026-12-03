# 系统架构

本文档描述 OpenList-STRM 当前代码实现的真实结构。它回答 4 件事：

1. 程序如何启动
2. 核心模块分别负责什么
3. 关键数据和执行链路是什么
4. 哪些行为是当前实现已经确定的

如果本文档与代码冲突，以代码为准，并在完成改动后同步更新本文档。

## 1. 总体结构

OpenList-STRM 当前是一个单仓库、单后端进程 + 单前端构建产物的应用：

- `backend/`：Go 后端，负责配置加载、数据库、Alist 访问、STRM 生成、调度、API、媒体库通知
- `web/`：Vue 3 前端，构建后由 Go 服务托管
- `configs/`：配置模板
- `deployments/`：部署相关文档和文件
- `docs/`：项目文档

## 2. 启动流程

当前启动入口是 [backend/cmd/server/main.go](../backend/cmd/server/main.go)。

启动顺序：

1. 解析命令行参数，支持可选 `-config` 和 `-version`
2. 加载配置文件；未传 `-config` 时依次从当前工作目录、其上级目录、可执行文件目录、Docker 约定目录 `/app/configs/` 和 `/etc/openlist-strm/` 查找 `config.yaml` / `config.yml`
3. 初始化日志
4. 打开 SQLite 数据库并执行 GORM `AutoMigrate`
5. 创建 Alist 客户端并执行 `Ping`
6. 创建 STRM 生成器
7. 创建并启动调度器，调度器会从数据库读取映射配置和 Cron 表达式
8. 读取或生成会话签名密钥，创建登录管理器，并输出登录开启状态与默认密码、未配置 `api.token` 等警告
9. 创建 Gin API 服务
10. 如果启用了 Web UI，则注册前端静态资源路由
11. 启动 HTTP 服务并等待退出信号
12. 收到 `SIGINT` / `SIGTERM` 后依次：停止接收 HTTP 请求（最多 2 秒）→ 停止 Cron 调度并拒绝新任务 → 取消进行中任务的 context（Alist 请求随之中止）→ 最多等待 7 秒让任务写回 `failed`（错误信息 `interrupted: service shutting down`）→ 关闭数据库。合计控制在 Docker 默认 10 秒停止超时内；超时未写回的任务在下次启动时统一标记为失败

## 3. 核心模块

### 3.1 配置模块

文件：

- [backend/internal/config/config.go](../backend/internal/config/config.go)
- [backend/internal/config/loader.go](../backend/internal/config/loader.go)

职责：

- 读取 YAML 配置
- 校验基础配置
- 提供服务监听地址

当前稳定事实：

- 路径映射不再从 YAML 读取，而是由 Web UI 写入 SQLite
- Web UI 登录（单管理员）由 `web.auth_enabled` 控制，未配置时默认开启，显式设为 `false` 才关闭；`web.username` 为空时为 `admin`
- `web.password` 非空时使用配置密码；为空时首次启动自动生成 20 位随机初始密码，仅将加盐哈希存入 `settings` 表（`admin_password_hash`），明文只在生成当次的启动日志中打印一次
- `media_server` 配置用于任务完成后的 Emby/Jellyfin 通知
- 配置 `log.file` 后，标准库 `log` 与 `logger` 输出都会写入该文件，并按 `max_size`（MB）/`max_backups` 轮转

### 3.2 存储模块

文件：

- [backend/internal/storage/models.go](../backend/internal/storage/models.go)
- [backend/internal/storage/sqlite.go](../backend/internal/storage/sqlite.go)

职责：

- 管理 SQLite 连接
- 自动迁移表结构
- 提供 `files`、`tasks`、`mappings`、`users`、`settings` 数据访问；`settings` 保存会话签名密钥等系统级键值，`users` 表当前未使用

当前稳定事实：

- 映射配置以 `mappings` 表为准
- 任务历史以 `tasks` 表为准
- 数据库 schema 由启动时 `AutoMigrate` 维护，没有独立 SQL migration 体系

### 3.3 Alist 客户端

文件：

- [backend/internal/alist/client.go](../backend/internal/alist/client.go)
- [backend/internal/alist/types.go](../backend/internal/alist/types.go)

职责：

- 访问 Alist API
- 递归列出文件
- 获取可播放 URL
- 支持签名模式

### 3.4 STRM 生成器

文件：

- [backend/internal/strm/generator.go](../backend/internal/strm/generator.go)

职责：

- 根据源路径扫描结果生成 `.strm` 文件
- 支持 `incremental` / `full` 两种模式
- 支持 `alist_path` / `http_url` 两种 STRM 内容模式
- 以配置粒度控制并发

当前稳定事实：

- 先完成 Alist 递归扫描，扫描失败时不改动目标目录
- 映射可配置 `download_extensions`：命中的文件不生成 STRM，而是经 Alist 直链下载到目标目录同名路径（先写临时文件再改名，不携带 Alist Token；使用独立的下载超时 `alist.download_timeout`，默认 10 分钟，其余 Alist 请求使用 `alist.timeout`），计入 `files_downloaded`；与媒体扩展名重叠时 API 返回 `400`
- `full` 模式覆盖写入全部 `.strm` 和下载文件，再删除源端已不存在的 `.strm` 与 `download_extensions` 类文件，并清理因此变空的子目录；其他本地文件（如刮削生成但未配置为下载扩展名的 nfo、海报）保留，删除数计入 `files_deleted`。注意：配置为下载扩展名的本地文件若在源端不存在，会被视为失效删除
- `incremental` 模式下，目标 `.strm` 已存在则直接跳过；映射开启 `clean_stale`（默认关闭）时，按 `full` 模式相同规则清理失效文件，但扫描结果为 0 个文件时跳过清理，防止列表异常时误删整个目录
- 扩展名匹配不区分大小写；API 写入和执行时都会去掉空格与前导点、转小写并去重，规范化后为空时创建/更新返回 `400`
- 同名不同扩展名的媒体文件会按扩展优先级去重；下载类文件不参与去重

### 3.5 调度器

文件：

- [backend/internal/scheduler/scheduler.go](../backend/internal/scheduler/scheduler.go)

职责：

- 从数据库读取启用的映射配置
- 为带 `cron_expr` 的映射注册 Cron 任务
- 记录任务历史
- 在生成结束后触发媒体服务器通知

当前稳定事实：

- Cron 表达式以映射记录中的 `cron_expr` 为准
- 手动触发和 API 触发最终都会走 `RunMapping` / `RunAll`；请求中的 `mode` 会覆盖映射自身的更新模式，未传时使用映射自身的模式
- `RunAll` 为每个映射生成独立 `task_id`，接口返回的 `task_id` 仅作为批次标识出现在日志中
- 同一映射同一时刻只允许一个任务执行，重复触发会被跳过并记录日志
- 服务启动时把遗留的 `running` 任务标记为 `failed`
- 任务执行使用 `task_id` 作为 trace id 写日志

### 3.6 API 服务

文件：

- [backend/internal/api/router.go](../backend/internal/api/router.go)
- [backend/internal/api/handlers.go](../backend/internal/api/handlers.go)
- [backend/internal/api/middleware.go](../backend/internal/api/middleware.go)

职责：

- 提供健康检查、任务查询、映射配置管理、Webhook 触发、状态查询
- `/api` 统一经鉴权中间件（`/api/auth/*` 除外）：
  - 携带有效登录会话直接放行
  - 配置了 `api.token` 时 Token 正确放行，接受 `X-API-Token`、`Authorization: <token>` 与 `Authorization: Bearer <token>`
  - 未配置 `api.token`：未启用登录时全部放行；启用登录时仅 `/api/webhook` 免鉴权
- 登录接口：`POST /api/auth/login`、`POST /api/auth/logout`、`GET /api/auth/status`
  - 会话为无状态签名凭证，存于 `HttpOnly`、`SameSite=Lax` Cookie `openlist-strm_session`，有效期 7 天；HTTPS 或 `X-Forwarded-Proto: https` 时附加 `Secure`
  - 签名密钥首次启动时生成并存入 `settings` 表，并与用户名及当前凭证共同派生，修改密码后旧会话失效
  - `GET /api/auth/status` 的 `generated_password` 表示正在使用自动生成的初始密码，登录页据此提示查看启动日志
  - 登录失败固定延迟 1 秒并记录日志
- Web UI：启用登录时由路由守卫跳转 `/login`，接口返回 401 时回到登录页；未启用登录时通过右上角钥匙图标把 API Token 存入浏览器 `localStorage`

当前稳定事实：

- 健康检查路由是 `GET /health`
- 业务 API 路由挂在 `/api` 下
- `POST /api/generate` 支持触发全部映射或指定映射
- `POST /api/webhook` 用于外部事件触发
- 创建或更新映射时名称与其他映射重复返回 `409`
- `/health` 与 `/api/status` 返回构建时注入的 `main.version`
- `GET /api/configs` 为每个映射附带 `recent_runs`：最近 7 次任务的状态、是否有错误、变化文件数（生成 + 下载 + 清理）与开始时间，按时间正序；任务按 `config_name` 关联，映射改名后旧任务不再计入
- `POST /api/cron/preview` 接收 6 字段 cron 表达式，返回未来 N 次（1~10）触发时间，时区与调度器一致；与 createMapping 校验严格对齐，不接受 5 字段

### 3.7 Web UI 托管

文件：

- [backend/internal/web/handler.go](../backend/internal/web/handler.go)
- `web/src/**`

职责：

- 托管前端构建产物
- 在开发场景优先使用外部 `web/dist`
- 在生产场景使用 embed 打包的静态资源

当前前端页面：

- `Login`：登录页，启用登录时由路由守卫进入，不渲染外框
- `Dashboard`：读数条、媒体库概览（含最近运行柱）、最近任务
- `Configs`：映射行列表与新增 / 编辑表单
- `Tasks`：任务列表与详情

视觉规范见 [前端设计规范](./design-system/index.md)。
## 4. 关键数据模型

### 4.1 Mapping

当前映射记录包含：

- 名称
- Alist 源路径
- STRM 目标路径
- 扩展名列表
- 直接下载扩展名列表
- 并发数
- 更新模式
- STRM 模式
- 是否强制刷新 Alist 缓存
- 增量模式是否清理失效文件
- 是否启用
- Cron 表达式

它是调度、手动执行、Webhook 命中的核心配置实体。

### 4.2 Task

任务记录包含：

- `task_id`
- `config_name`
- `mode`
- `status`
- `files_created`
- `files_deleted`
- `files_skipped`
- `files_downloaded`
- `errors`
- `started_at`
- `completed_at`

它是 Web UI 和 API 查询执行结果的主要数据来源。

## 5. 关键链路

### 5.1 手动/API 触发链路

1. 前端或调用方请求 API
2. API 创建后台任务上下文和 `task_id`
3. 调度器定位目标映射
4. 生成器扫描 Alist 并写入 `.strm`
5. 调度器更新任务记录
6. 如有文件新增、下载或删除，则通知 Emby/Jellyfin 扫描库

### 5.2 Cron 自动执行链路

1. 服务启动时读取数据库映射
2. 为启用且带 `cron_expr` 的映射注册任务
3. 触发时走与手动执行相同的 `RunMapping` 链路

### 5.3 Webhook 链路

1. 外部系统调用 `POST /api/webhook`
2. 服务按请求中的配置名或路径定位映射
3. 调度器执行对应映射
4. 任务结果进入 `tasks` 表，必要时触发媒体库刷新

## 6. 当前实现边界

- 当前项目的“配置中心”是 YAML + SQLite 混合模式：
  - 全局参数来自 YAML
  - 映射配置来自 SQLite
- 当前数据库使用 SQLite，且依赖 GORM 自动迁移
- 当前认证是单管理员登录 + 可选 API Token，不是完整用户权限体系
- 当前 Web UI 是单页应用，由 Go 进程直接托管
- 当前媒体服务器通知支持 Emby / Jellyfin 两类目标

## 7. 关联文档

- [开发指南](./development-guide.md)
- [路线图](./roadmap.md)
- [测试计划](./TESTING.md)
- [部署文档](../deployments/README.md)
