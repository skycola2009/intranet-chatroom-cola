# 内网聊天室（单 EXE）

一个面向学校老旧机房内网环境的浏览器聊天室。单个 EXE 程序在一台 Windows 机器上拉起 Web 服务，机房内所有机器通过浏览器（Edge / Chrome）直接访问，无需安装客户端。

## 项目目标

- **单 EXE 部署**：一个可执行文件启动全部服务（前端 + 后端 + 数据库），内网即开即用。
- **高性能低占用**：适配老旧机器（4G 内存、i5 5~6 代），内存占用目标低于 100MB。
- **内网聊天室全功能**：注册登录、在线状态、群聊/私聊、好友、@提及、消息撤回、禁言、管理员后台 + 统计大屏。
- **浏览器兼容**：面向 Edge / Chrome；IE 访问时提示改用 Edge / Chrome。

## 技术栈

| 层 | 选型 | 说明 |
|---|---|---|
| 后端 | Go | 单一静态二进制、内存占用极低、高并发（goroutine） |
| 数据库 | SQLite（`modernc.org/sqlite`） | 单文件、零配置、纯 Go 免 CGO，能打进 EXE |
| 实时通信 | WebSocket（`github.com/coder/websocket`） | 双向低延迟 |
| 认证 | JWT + bcrypt | 无状态、密码安全 |
| 前端 | Vue 3 + TypeScript + Vite + Element Plus | 构建产物静态嵌入 |
| 统计大屏 | ECharts | 数据可视化 |
| 打包 | Go `embed` + 单 EXE | 前端资源、数据库全部内置 |

### 关键决策记录

1. 服务器兼容 **Windows 7 / 8 / 10 / 11 64 位** → 采用 **Go 1.20.14**（最后一个官方支持 Win7 的版本），纯 Go 免 CGO，同一 EXE 在 Win7 老机房与 Win10 新机房通用。
2. 内存 4G / CPU i5 → 资源充足，无需特殊降级。
3. 同时在线 **≤ 20 人** → SQLite + WAL 模式完全满足。
4. **不使用 nginx**：Go 的 `net/http` 原生服务静态文件、gzip、WebSocket，足以支撑本规模；省去额外进程与配置，契合"单 EXE + 老机器"目标。
5. **聊天记录全量保留**，不做清理；通过索引保证查询性能。

## 功能清单

- 用户注册 / 登录 / 个人信息管理
- 在线状态（实时上线 / 下线）
- 群组聊天 + 私聊
- 好友添加 / 删除
- 群聊 @提及（被 @ 方收到系统提示 + 浏览器通知）
- 消息撤回
- 群主 / 群管理员禁言（单人 / 全员、时长 / 永久）
- 管理员后台（用户 / 群组 / 消息管理、操作审计、系统配置）
- 统计大屏（实时在线、消息趋势、用户增长、群活跃等）

## 下载与运行（便携版）

**系统要求**：Windows 7 SP1 / 8 / 8.1 / 10 / 11，64 位（无需安装任何运行时）。

前往 [Releases](https://github.com/skycola2009/intranet-chatroom-cola/releases) 下载 `intranet-chatroom-cola-v1.1.0-windows-amd64.exe`：

1. 把 EXE 复制到任意目录（U 盘、机房机器均可），双击运行即可。
2. **无需安装任何依赖**：Go 静态编译（CGO 关闭），前端页面与 SQLite 数据库全部内嵌在 EXE 中。
3. 首次启动会在 **EXE 同目录** 创建 `data/`（`chatroom.db`、`uploads/`、`logs/`），整个文件夹可随 U 盘一起拷走，数据跟着走。
4. 浏览器打开 `http://localhost:8080`；同一局域网其他电脑访问 `http://本机IP:8080`。
5. 默认管理员 `admin` / `admin123`，登录后请立即修改密码。

## 目录结构

```
内网聊天室V0.1/
├── cmd/
│   └── server/           # 主程序入口
├── internal/
│   ├── api/              # HTTP 接口处理
│   ├── auth/             # JWT 与密码加密
│   ├── config/           # 配置加载
│   ├── db/               # 数据库连接、迁移
│   ├── httpx/            # JSON 响应工具
│   ├── logger/           # 日志
│   ├── model/            # 数据模型
│   ├── repo/             # 数据访问层
│   ├── server/           # HTTP 服务、路由、中间件
│   ├── service/          # 业务逻辑
│   └── ws/               # WebSocket 连接管理
├── frontend/             # Vue 3 前端源码（Vite）
├── web/                  # 前端构建产物 + embed 入口
├── go.mod / go.sum
├── TODO.md               # 项目任务清单
└── README.md
```

## 开发与构建

### 环境

- Go 1.20.14（本机免安装版位于 `C:\Users\zhang\sdk\go1.20.14`；为兼容 Windows 7 必须使用 ≤ 1.20 的 Go，`log/slog` 已改用 `golang.org/x/exp/slog`）
- Node.js + pnpm（前端，后续接入）

### 后端

```bash
# 安装依赖（国内可走 goproxy.cn 加速）
GOPROXY=https://goproxy.cn,direct go mod tidy

# 编译为单文件（Win7 兼容：Go 1.20 工具链 + 关闭 CGO）
$env:CGO_ENABLED = "0"
C:\Users\zhang\sdk\go1.20.14\bin\go.exe build -trimpath -ldflags "-s -w" -o chatroom.exe ./cmd/server

# 运行（默认端口 8080，数据目录自动建在 exe 旁 data/）
./chatroom.exe -port 8080

# 健康检查
curl http://127.0.0.1:8080/healthz
```

### 命令行参数

| 参数 | 默认值 | 说明 |
|---|---|---|
| `-host` | `0.0.0.0` | 监听地址 |
| `-port` | `8080` | 监听端口 |
| `-data` | exe 旁 `data/` | 数据目录（数据库、上传、日志） |
| `-log-level` | `info` | 日志级别：debug / info / warn / error |
| `-admin-password` | `admin123` | 初始管理员密码（仅首次创建时生效） |

### 前端

```bash
cd frontend
pnpm install
pnpm build   # 产物输出到 web/dist，随后 go build 会将其嵌入
```

## 快速部署（单 EXE）

```powershell
# 一键构建（先构建前端，再编译嵌入前端的 Go 单文件）
pwsh -File scripts\build.ps1

# 或手动两步
cd frontend && pnpm install && pnpm build && cd ..
go build -trimpath -ldflags "-s -w" -o chatroom.exe ./cmd/server
```

运行 `chatroom.exe`（默认端口 8080，数据自动保存在 exe 旁的 `data/` 目录），控制台会打印局域网访问地址。机房内其它电脑用浏览器打开 `http://<服务器IP>:8080` 即可，无需安装任何客户端。

### 默认管理员账号

| 账号 | 密码 | 说明 |
|---|---|---|
| `admin` | `admin123` | 首次启动自动创建，可用 `-admin-password` 指定，登录后请尽快修改 |

登录后在聊天页右上角点「后台」即可进入管理后台（统计大屏 / 用户 / 群组 / 消息 / 日志）。

## 进度

- [x] **Phase 0**：需求确认与技术选型（Go + SQLite + Vue3，不用 nginx）
- [x] **Phase 1**：后端骨架（配置 / 日志 / HTTP 服务 / 中间件 / 健康检查 / 优雅启停）
- [x] **Phase 2**：数据库层（SQLite WAL 接入 + 全量 schema 建表 + 索引）
- [x] **Phase 3**：前端骨架（Vue3 + Vite + Element Plus + IE 检测 + 单 EXE embed 静态服务）
- [x] **Phase 4**：用户与认证（注册 / 登录 / JWT / bcrypt / 个人信息 / 搜索 + 前端登录对接与路由守卫）
- [x] **Phase 6（核心）**：WebSocket 实时通信（连接管理 Hub / 在线状态 / 心跳 / 私聊收发与历史记录）
- [x] **Phase 5**：好友系统（申请 / 同意 / 拒绝 / 删除 / 列表）
- [x] **前端聊天界面**：好友列表 / 在线状态 / 私聊窗口 / 消息历史 / 好友管理
- [x] **Phase 8**：群组系统（后端 + 前端：建群 / 加群 / 群聊 / 成员管理 / 禁言 / 管理员 / 踢人）
- [x] **Phase 7 + 9**：消息撤回、@提及、系统通知（后端 + 前端：撤回按钮 / @面板 / 通知中心 / 浏览器通知）
- [x] **Phase 10 + 11**：管理员后台 + 统计大屏（RBAC / 用户/群组/消息管理 / 审计日志 / ECharts 大屏）
- [x] **Phase 12 + 13 + 14**：安全加固（bcrypt/JWT/参数化查询/XSS 转义）、单 EXE 打包、冒烟测试与部署文档
- [x] **UI 美化**：Dark Luxury 黑金风格、lucide 矢量图标、favicon、WebSocket 发送队列与连接状态加固
- [x] **体验修复**：好友申请/好友列表 WebSocket 实时推送、用户头像上传与展示、撤回 3 分钟+系统提示、EXE 文件图标
- [x] **聊天体验**：消息气泡头像（微信样式）、@ 气泡移开范围才关闭、输入 @ 开头模糊查询群成员
- [x] **安全与体验**：注册人机验证（dchest/captcha）、登录多次失败需验证码、封禁强制下线、侧栏标签间距修复
- [x] **管理后台增强**：系统账号保护（不可封禁/删除/改角色）、删除账号、在线状态、最近登录 IP、群成员查看
- [x] **缓存与安全修复**：favicon 版本化 URL + no-cache 头（解决旧 301 被缓存）、管理员独立修改密码入口
- [x] **网站首屏**：黑金风格落地页（产品预览、局域网拓扑、功能条），根路径 `/` 即首屏
- [x] **首屏动效与图标修复**：消息逐条入场、输入中指示、信号脉冲、数据包游动、鼠标视差、功能条揭示；图标改用 `/brand.ico` 绕开缓存
- [x] **功能详情区**：首屏「了解功能」平滑滚动到功能详情（6 项能力），滚动揭示 + 悬停金色高亮
- [x] **首屏粒子网络 + uiverse 风格交互**：金色粒子连线随鼠标排斥；聊天窗 3D 倾斜 + 旋转金色描边；功能区鼠标聚光、功能行悬停金条
- [x] **Windows 7 兼容**：改用 Go 1.20.14 编译（`log/slog`→`x/exp/slog`、依赖降级、自研兼容 Go1.22 `{id}` 语法的极简路由器），单 EXE 同时支持 Win7/Win8/Win10/Win11

> 测试提示：设置环境变量 `CHATROOM_TEST_SKIP_CAPTCHA=1` 可跳过验证码（仅供自动化测试，生产环境请勿设置）。

## 提交规范

每次提交记录写明更新内容；README 随功能推进实时更新。
