# Oak Video Editor 官网

[Oak](https://github.com/OakVideoEditorCommunity/oak-editor) 是一款从 Olive 分支发展而来的开源桌面视频编辑器，支持 Windows、macOS 和 Linux。0.5 系列以 Rust 重写，桌面应用、命令行工具和后台工作进程共享 [Quercus 引擎](https://github.com/OakVideoEditorCommunity/quercus-engine)。

剪辑时可以用代理素材降低预览负担，在多轨时间线上分别处理画面、对白和配乐。OpenFX 支持扩展效果，OpenColorIO 与 LUT 用于管理色彩转换。工程编辑记录默认写入 SQLite，也支持 PostgreSQL。OpenTimelineIO 和 Final Cut Pro XML 用于与其他剪辑软件交换序列。具体功能以对应版本为准。

这个仓库是官网。Go 通过 html/template 渲染双语页面，通过 embed 打包样式、脚本、图像和发布快照。前端使用原生 CSS 和 JavaScript，无需 Node、Rust 或单独的静态文件服务器。

## 本地运行

使用 go.mod 指定的 Go 版本，在仓库根目录执行

```sh
go run .
```

访问 [中文首页](http://127.0.0.1:18372/) 或 [英文首页](http://127.0.0.1:18372/en/)。修改模板或静态资源后重新启动。可通过 APP__SERVER__HOST 和 APP__SERVER__PORT 修改监听地址。

不配置数据库即可运行。反馈写入 data/ 下按 UUID 分隔的私有目录，下载跳转 GitHub，统计来自 GitHub。启用 PostgreSQL 后，统计改用本站下载日志。管理页面 /admin 需要设置 APP__ADMIN__TOKEN，空值会禁用管理接口。go run 读取进程环境变量，不自动读取 .env。

## 部署

```sh
cp .env.example .env
# 编辑 .env 后启动
docker compose up --build -d
```

Compose 启动 website 和 PostgreSQL 16。宿主机的 3000 与 8081 均映射到同一个 Go 服务的 8080 端口，便于沿用旧反代。生产环境请配置 HTTPS、反馈请求限流和数据备份，设置强随机管理令牌。新建库时选择 URL 安全的数据库密码。已有卷须使用原密码。

从旧版迁移前，请备份 pgdata 和 R2，停止旧版写入并保持 Compose 项目名一致。保留 pgdata，切勿删除卷。schema.sql 仅在表不存在时创建表。同步按标签和文件名复用原有 UUID 和 R2 对象键。切换后停用旧的 frontend、backend 和 Watchtower 服务。新版不再依赖 Nuxt 的 CDN 域名前缀。prod-* 标签工作流发布单个镜像 ghcr.io/oakvideoeditorcommunity/oak-website，默认 Compose 从本地构建。

| 配置 | 行为 |
| --- | --- |
| APP__DATABASE__URL | 直接运行时指定 PostgreSQL 连接串，Compose 内自动设置 |
| APP__GITHUB__TOKEN | 可选，提升公开版本查询额度 |
| APP__R2__* | 配合数据库使用，配置 HTTPS 端点、桶、区域和访问密钥后启用镜像与附件存储 |
| APP__SMTP__* | 可选，反馈提交后发送通知，465 使用隐式 TLS，其他端口使用 STARTTLS |
| APP__SERVER__PUBLIC_URL | 邮件附件链接及公开页面 canonical / Open Graph 的站点前缀（须为无查询串的 http/https 根地址） |
| APP__DOCS__HTML_DIR | 可选，挂载预构建 HTML 目录，支持 versions.json 和旧式 zh、en 目录 |

未启用 R2 时，附件保存在 APP__DATA_DIR，容器默认使用 site-data 卷。请在切换存储前迁移附件。附件直链包含报告 UUID，持有链接的人可读取文件，请勿公开分享。

## 页面与接口

- / 与 /zh/ 为中文，/en/ 为英文。首页的山景和交互工作台是概念演示，实机截图取自 Oak 的 docs/imgs/screenshot.png。功能和路线图在 web/intro.html 中维护。
- /download、/downloads 和 /releases/{tag} 提供安装包和说明。/docs 及子路径跳转至独立文档站。
- GET /api/v1/health、/api/v1/releases、/api/v1/releases/latest、/api/v1/releases/{id} 和 /api/v1/stats/downloads 提供健康状态、版本与计数。
- GET /api/v1/releases/{id}/download 支持 asset_id 或 platform 与 arch，优先使用已镜像文件。GET /api/v1/update/latest 优先返回稳定版，没有时回退到预览版。
- POST /api/v1/bug-reports 接受 multipart 表单，必填 title、version、content，可选 email、screenshot、log，每个附件不超过 10 MiB。GET /api/admin/bug-reports 返回反馈列表。
- GET /api/v1/docs、/api/v1/docs/versions 和 /api/v1/docs/{version}/{lang}/{slug} 读取本地文档，版本可省略。
- 管理接口使用 Authorization Bearer 令牌。POST /api/admin/releases/sync 接受空对象或包含 tag 的 JSON，GET /api/admin/releases/sync/status 查看结果。

启用 PostgreSQL 且库中已有发布记录时，启动优先从数据库加载以保留存量版本、UUID 和 R2 键；未配数据库或空库时才加载内置 releases.json。随后每 30 分钟刷新 GitHub 最近 100 条发布记录，忽略草稿与调试包。刷新失败保留当前列表。自动刷新只更新元数据，管理员触发同步后才镜像缺失的安装包。若需更新离线快照，仅保留公开版本及必要字段。

## 验证

```sh
go test -race ./...
go vet ./...
docker compose config --quiet
docker compose build
```

设置 OAK_TEST_DATABASE 后测试还会在指定数据库创建表并写入测试数据。仅使用临时数据库。网站遵循仓库 LICENSE，Lucide 图标许可见 web/static/lucide-license.txt。
