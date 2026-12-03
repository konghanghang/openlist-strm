# OpenList-STRM

[English](./README_EN.md) | 中文

[![Test](https://github.com/konghanghang/openlist-strm/actions/workflows/test.yml/badge.svg?branch=master)](https://github.com/konghanghang/openlist-strm/actions/workflows/test.yml)
[![Release](https://img.shields.io/github/v/release/konghanghang/openlist-strm?display_name=tag)](https://github.com/konghanghang/openlist-strm/releases)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)](https://github.com/konghanghang/openlist-strm/blob/master/backend/go.mod)
[![License](https://img.shields.io/github/license/konghanghang/openlist-strm)](./LICENSE)
[![GHCR](https://img.shields.io/badge/GHCR-latest-181717?logo=github)](https://github.com/konghanghang/openlist-strm/pkgs/container/openlist-strm)

将 Alist 网盘中的媒体文件批量生成 STRM 文件，供 Emby / Jellyfin / Plex 直接播放。Go 语言实现，单二进制部署，Web UI 管理。

技术栈：`Go 1.23` + `Gin` + `GORM` + `SQLite` + `Vue 3` + `Vite 5` + `Element Plus`

从源码构建要求：`Go 1.23+`、`Node 20+`

## 特性

- **免挂载** — 无需挂载网盘，STRM 文件直接播放
- **高性能** — Go 并发处理，每配置独立并发控制（防风控）
- **增量更新** — 智能增量同步，只处理变更文件
- **独立调度** — 每个配置独立 Cron 定时任务，可视化编辑器
- **双模式** — 支持 `alist_path`（配合 MediaWarp）和 `http_url`（直链）
- **直接下载** — 指定扩展名（如 nfo、封面、字幕）直接下载到本地，与 STRM 同目录
- **Web UI** — Vue 3 现代界面，仪表盘 + 配置管理 + 任务监控
- **Webhook** — 接收外部通知自动触发，支持路径映射
- **媒体通知** — 任务完成后自动通知 Emby / Jellyfin 扫描媒体库

## 快速开始

### Docker Compose（推荐）

```bash
mkdir openlist-strm && cd openlist-strm

# 下载示例配置
wget https://raw.githubusercontent.com/konghanghang/openlist-strm/master/configs/config.example.yaml -O config.yaml

# 编辑配置（填入 Alist URL 和 Token）
vim config.yaml
```

创建 `docker-compose.yml`：

```yaml
services:
  openlist-strm:
    image: ghcr.io/konghanghang/openlist-strm:latest
    container_name: openlist-strm
    restart: unless-stopped
    ports:
      - 8080:8080
    volumes:
      - ./config.yaml:/app/configs/config.yaml:ro
      - ./data:/app/data
      - ./strm:/mnt/strm
    environment:
      - TZ=Asia/Shanghai
```

```bash
docker-compose up -d
```

访问 `http://localhost:8080` 进入 Web UI。

### 从源码构建

```bash
git clone https://github.com/konghanghang/openlist-strm.git
cd openlist-strm

# 构建前端
cd web && npm install && npm run build && cd ..

# 构建后端（前端资源自动嵌入）
make build

# 运行
./bin/openlist-strm
```

默认会按顺序查找配置文件：

1. 当前工作目录下的 `config.yaml` / `config.yml`
2. 当前工作目录下的 `configs/`
3. 当前工作目录的上一级目录及其 `configs/`
4. 可执行文件所在目录及其上一级目录的同名位置
5. Docker 约定路径 `/app/configs/`
6. 系统路径 `/etc/openlist-strm/`

仍然可以通过 `-config /path/to/config.yaml` 显式覆盖。

## 最小配置

```yaml
server:
  host: "0.0.0.0"
  port: 8080

alist:
  url: "http://your-alist-url:5244"
  token: "your-alist-token"

database:
  path: "./data/openlist-strm.db"
```

路径映射通过 Web UI 管理，不在配置文件中设置。完整配置参考 [config.example.yaml](./configs/config.example.yaml)。

## 登录

Web UI 默认需要登录，用户名为 `web.username`（留空为 `admin`）：

- 配置了 `web.password`：使用该密码
- 未配置 `web.password`：首次启动自动生成初始密码，打印在启动日志中（只打印一次，可用 `docker logs openlist-strm` 查看）；想换成自己的密码，在配置中设置 `web.password` 后重启
- 设置 `web.auth_enabled: false` 可关闭登录（管理界面将无保护）

修改密码后重启生效，已登录的会话会失效。

> 从旧版本升级：升级后会出现登录页。配置里已有 `web.password`（如模板默认的 `admin123`）的，用该密码登录并尽快修改；否则到启动日志中查看自动生成的初始密码。启用登录后，如未配置 `api.token`，只有 `/api/webhook` 保持免鉴权；用脚本直接调用其他接口（如 `/api/generate`）需要配置 `api.token`。

## STRM 模式

| 模式 | STRM 内容 | 适用场景 |
|------|-----------|---------|
| `alist_path` | Alist 路径，如 `/media/movies/movie.mp4` | 配合 [MediaWarp](https://github.com/AkimioJR/MediaWarp) 302 重定向，推荐 |
| `http_url` | 完整 URL，如 `http://alist.example.com/d/...` | 直接播放，简单场景 |

## API

```bash
# 生成 STRM（增量）
curl -X POST http://localhost:8080/api/generate \
  -H "Content-Type: application/json" \
  -d '{"mode": "incremental"}'

# 查询任务
curl http://localhost:8080/api/tasks

# Webhook 触发
curl -X POST http://localhost:8080/api/webhook \
  -H "Content-Type: application/json" \
  -d '{"path": "/aliyun/movies/new-movie.mp4", "event": "file.upload"}'
```

如配置了 API Token，请求需携带 `X-API-Token: <token>` 或 `Authorization: Bearer <token>` 头。未启用登录时，Web UI 点击右上角钥匙图标填写 Token；启用登录后 Web UI 使用登录会话，无需填写。

详细 API 和 Webhook 用法见 [Webhook 集成指南](./deployments/WEBHOOK.md)。

## 文档

| 文档 | 说明 |
|------|------|
| [开发指南](./docs/development-guide.md) | 开发阅读顺序、文档判断规则、最小验证要求 |
| [系统架构](./docs/system-architecture.md) | 当前真实代码结构、关键执行链路 |
| [配置文件示例](./configs/config.example.yaml) | 完整配置项说明 |
| [Docker 部署指南](./deployments/README.md) | Docker 部署、Alist 集成、故障排查 |
| [Webhook 集成指南](./deployments/WEBHOOK.md) | Webhook API、下载器集成、自动化 |
| [项目需求文档](./docs/PRD.md) | 产品目标、功能需求、非功能约束 |
| [路线图](./docs/roadmap.md) | 当前阶段、版本方向、待完成项 |
| [测试计划](./docs/TESTING.md) | 测试策略、进度跟踪 |

## 推荐配套工具

- [MediaWarp](https://github.com/AkimioJR/MediaWarp) — Emby/Jellyfin STRM 302 重定向代理
- [Strm Assistant](https://github.com/sjtuross/StrmAssistant) — Emby STRM 优化插件
- [ChineseSubFinder](https://github.com/ChineseSubFinder/ChineseSubFinder) — 中文字幕自动下载

## 贡献

欢迎提交 Issue 和 Pull Request。

## 许可证

[MIT License](./LICENSE)

## 致谢

- [Alist](https://alist.nn.ci/) — 文件列表程序
- [tefuirZ/alist-strm](https://github.com/tefuirZ/alist-strm) — 项目灵感来源
