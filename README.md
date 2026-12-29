# Oak Video Editor 官网

[Oak](https://github.com/OakVideoEditorCommunity/oak-editor) 是一款从 Olive 分支发展而来的开源桌面视频编辑器，支持 Windows、macOS 和 Linux。0.6 测试版采用 C# 与 Avalonia 构建桌面界面，视频处理使用 [Quercus 引擎](https://github.com/OakVideoEditorCommunity/quercus-engine)。

剪辑时可以用代理素材降低预览负担，在多轨时间线上分别处理画面、对白和配乐。OpenFX 支持扩展效果，OpenColorIO 与 LUT 用于管理色彩转换。工程编辑记录默认写入 SQLite，也支持 PostgreSQL。OpenTimelineIO 和 Final Cut Pro XML 用于与其他剪辑软件交换序列。具体功能以对应版本为准。

这个仓库是官网。Go 通过 html/template 渲染双语页面，通过 embed 打包样式、脚本、图像和发布快照。前端使用原生 CSS 和 JavaScript，无需 Node、Rust 或单独的静态文件服务器。

## 本地运行

使用 go.mod 指定的 Go 版本，在仓库根目录执行

```sh
go run .
```

访问 [中文首页](http://127.0.0.1:18372/) 或 [英文首页](http://127.0.0.1:18372/en/)。修改模板或静态资源后重新启动。可通过 APP__SERVER__HOST 和 APP__SERVER__PORT 修改监听地址。

不配置数据库即可运行。反馈写入 data/ 下按 UUID 分隔的私有目录，下载跳转 GitHub，统计来自 GitHub。启用 PostgreSQL 后，统计改用本站下载日志。管理页面 /admin 仅供管理员登录。go run 读取进程环境变量，不自动读取 .env。

## 公告板

- 读者可在 /announcements 和 /en/announcements 查看已发布公告。首页和下载页显示最新一条公告，点击标题可打开独立链接。没有已发布公告时不显示提示条。
- 登录 /admin#announcements 后，新建公告或点击列表中的公告进行编辑。至少填写一种语言的标题和 Markdown 正文。缺少翻译时，两个站点都展示已有语言。
- 预览和公开页面共用 Markdown 渲染器。保存草稿不会发布。编辑已发布的公告时，选择“更新公告”立即更新，选择“撤下并存为草稿”会取消公开。多人同时编辑时，请复制未保存的修改并重新打开最新版本。
- 数据库模式使用 announcements 表，本地模式使用数据目录中的 announcements.json。公告日期使用北京时间。

## 管理员

没有公众注册入口。先用服务器终端初始化首个管理员，密码从标准输入读取。请使用独立的强密码。以下命令适用于 Bash，Docker 部署时请在容器启动后将 go run . init-admin alice 换成 docker compose exec -T website oak init-admin alice。

```bash
read -rsp 'Initial admin password: ' password
printf '%s' "$password" | go run . init-admin alice
unset password
```

- 只有空账号库可以初始化。生产环境使用 PostgreSQL 的 site_admins 表，本地模式使用 APP__DATA_DIR 下的 admins.json，密码使用 bcrypt 存储。切换存储前请备份账号数据。
- 登录 /admin 后可添加管理员、重设密码、停用和启用其他账号。用户名由 3–40 个英文字母、数字、点、下划线或短横线组成，以字母或数字开头。密码长度 12–72 字节。禁止停用自己。修改本人密码需验证原密码。改密和停用会撤销该账号的会话。
- 会话在单实例服务内存中保存 8 小时，重启后需要重新登录。反向代理应保留原始 Host，生产站点设置 HTTPS 的 APP__SERVER__PUBLIC_URL 以启用 Secure Cookie，限制登录请求速率。使用 HTTP 本地调试时设置对应的 http 地址。
- 公众可以下载和提交反馈。查看反馈、附件、同步进度及触发同步均要求登录。原管理员密钥已失效。账号系统仅用于官网，与 Oak 编辑器的项目库相互独立。

## VitePress 手册

[中文手册](https://docs.oakvideoeditor.org/) 和 [English guide](https://docs.oakvideoeditor.org/en/) 由 [oak-docs](https://github.com/OakVideoEditorCommunity/oak-docs) 独立维护和发布。官网导航和旧的 /docs 路由共用 APP__DOCS__PUBLIC_URL。

在 oak-docs 的 manual 目录运行 npm ci 和 npm run dev。预览官网时可运行以下命令。

```sh
APP__DOCS__PUBLIC_URL=http://127.0.0.1:5173 go run .
```

## 部署

```sh
cp .env.example .env
# 编辑 .env 后启动
docker compose up --build -d
```

Compose 启动 website 和 PostgreSQL 16。宿主机的 3000 与 8081 均映射到同一个 Go 服务的 8080 端口，便于沿用旧反代。生产环境请配置 HTTPS、反馈请求限流和数据备份，并初始化管理员账号。新建库时选择 URL 安全的数据库密码。已有卷须使用原密码。

从旧版迁移前，请备份 pgdata 和 R2，停止旧版写入并保持 Compose 项目名一致。保留 pgdata，切勿删除卷。schema.sql 仅在表不存在时创建表。同步按标签和文件名复用原有 UUID 和 R2 对象键。切换后停用旧的 frontend、backend 和 Watchtower 服务。新版不再依赖 Nuxt 的 CDN 域名前缀。prod-* 标签工作流发布单个镜像 ghcr.io/oakvideoeditorcommunity/oak-website，默认 Compose 从本地构建。

| 配置 | 行为 |
| --- | --- |
| APP__DATABASE__URL | 直接运行时指定 PostgreSQL 连接串，Compose 内自动设置 |
| APP__GITHUB__TOKEN | 可选，提升公开版本查询额度 |
| APP__R2__* | 配合数据库使用，配置 HTTPS 端点、桶、区域和访问密钥后启用镜像与附件存储 |
| APP__SMTP__* | 可选，反馈提交后发送通知，465 使用隐式 TLS，其他端口使用 STARTTLS |
| APP__SERVER__PUBLIC_URL | 邮件附件链接及公开页面 canonical / Open Graph 的站点前缀（须为无查询串的 http/https 根地址） |
| APP__DOCS__HTML_DIR | 可选，挂载预构建 HTML 目录，支持 versions.json 和旧式 zh、en 目录 |

未启用 R2 时，附件保存在 APP__DATA_DIR，容器默认使用 site-data 卷。请在切换存储前迁移附件。附件由官网鉴权后返回。

## 页面与接口

- / 与 /zh/ 为中文，/en/ 为英文。首页实机截图位于 web/static/editor.png，AI 剪辑示例在 web/ai.html 中维护。功能和路线图在 web/intro.html 中维护。
- /download、/downloads 和 /releases/{tag} 提供安装包和说明。/docs 及子路径跳转至独立文档站。
- GET /api/v1/health、/api/v1/releases、/api/v1/releases/latest、/api/v1/releases/{id} 和 /api/v1/stats/downloads 提供健康状态、版本与计数。
- GET /api/v1/releases/{id}/download 支持 asset_id 或 platform 与 arch，优先使用已镜像文件。GET /api/v1/update/latest 优先返回稳定版，没有时回退到预览版。
- POST /api/v1/bug-reports 接受 multipart 表单，必填 title、version（版本号或提交哈希）、os、cpu、gpu、ram（GB）、steps、expected、content（实际表现）。email 和 contact（平台与账号，例如 Telegram: @example）至少填写一项。可选 screenshot 和 log，每个附件不超过 10 MiB。GET /api/admin/bug-reports 供登录管理员查看完整反馈。SMTP 通知仅包含报告编号、版本和后台入口，不转发联系方式、报告正文或附件。
- GET /api/v1/docs、/api/v1/docs/versions 和 /api/v1/docs/{version}/{lang}/{slug} 读取本地文档，版本可省略。
- 管理接口使用 HttpOnly 会话 Cookie，POST 还需 X-Oak-Request 请求头，值为 admin。POST /api/admin/releases/sync 接受空对象或包含 tag 的 JSON，GET /api/admin/releases/sync/status 查看结果。

启动时优先加载数据库或本地 catalog.json，否则使用内置 releases.json。管理员手动发起同步后，网站并行读取 oak-editor 和 oak（APP__GITHUB__REPO 指定旧仓库），每页 100 条。两个仓库有相同标签的可下载版本时，整条采用 oak-editor 的发布说明和安装包。任一仓库请求失败时保留原列表。同步会更新整个公开列表，跳过草稿和调试包。可选 tag 仅限制 R2 镜像范围。后台显示处理阶段、当前文件、尝试次数、读取字节数和失败文件。已镜像的安装包会跳过。服务重启会清空当前任务进度。

## 验证

```sh
go test -race ./...
go vet ./...
docker compose config --quiet
docker compose build
```

设置 OAK_TEST_DATABASE 后测试还会在指定数据库创建表并写入测试数据。仅使用临时数据库。网站遵循仓库 LICENSE，Lucide 图标许可见 web/static/lucide-license.txt。
