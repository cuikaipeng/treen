<div align="center">

<img src="./resources/icon.png" alt="Treen 图标" width="96" height="96" />

# Treen

**一个简单、纯粹、轻量的跨平台原生 Git 客户端（纯 Go 开发）。**

无 Electron · 无 WebView · 无 cgo · 支持 macOS / Windows / Linux

[English](./README.md) | **简体中文**

</div>

---

![Treen — 轻霜 Frost 浅色主题：固定左侧仓库栏与单栏代码差异视图](./docs/screenshots/frost-light.png)

## 简介

**Treen** 是一款专注日常 Git 工作流的轻量级桌面客户端：功能上对标 GitHub Desktop 的清晰体验，同时在左侧提供**固定仓库列表**，方便在多个本地项目之间一键快速切换。

项目基于 [MyGo](https://github.com/egoist/mygo) 纯 Go 原生 GPU 渲染开发，不依赖浏览器内核，启动快、占用低，原生支持 **macOS**、**Windows** 与 **Linux**。

## 安装

请前往 [Releases](https://github.com/cuikaipeng/treen/releases) 页面下载对应平台的安装包（macOS / Windows / Linux）。

### macOS 安装说明（未签名 / 未公证应用）

由于目前暂未使用 Apple Developer 证书对发布包进行签名与公证，从浏览器下载后首次打开可能会触发 macOS Gatekeeper 拦截，提示 **「“Treen.app”已损坏，无法打开」** 或 **「无法验证开发者」**。

将 `Treen.app` 拖入「应用程序（`/Applications`）」目录后，在终端执行以下命令清除隔离属性即可正常打开：

```bash
xattr -cr /Applications/Treen.app
```

如果系统仅提示未验证开发者，也可以在 **系统设置 → 隐私与安全性** 中点击 **「仍要打开」**。

## 核心特性

- **固定左侧仓库栏**
  - 常驻可调整宽度、可折叠的仓库列表，毫秒级切换仓库
  - 支持搜索过滤、置顶收藏、自定义分组、拖拽排序，以及直接拖入本地文件夹导入仓库
  - 实时显示未提交变更状态与领先/落后提交数（Ahead / Behind）
- **变更与差异（Changes & Diff）**
  - 支持单栏（Unified）与双栏（Split）差异对比（默认单栏并开启长行自动换行）
  - 语法高亮、行内词级差异与图片双栏对比预览
  - 支持按文件、按代码块（Hunk）与按行（Line）暂存、取消暂存与丢弃变更
  - 支持提交（Commit）、修订（Amend）、撤销上次提交（Undo）以及可折叠的 **暂存区（Stashed Changes）** 面板（差异预览、恢复、应用、丢弃）
- **历史与分支管理**
  - 虚拟滚动提交历史，支持搜索与分支对比（Behind / Ahead）
  - 支持多选压缩（Squash）、未推送线性提交拖拽重排、回滚（Revert）、拣选（Cherry-pick）与标签（Tags）管理
  - 集成 **分支 / 标签 / Pull Requests** 切换弹层，支持合并、变基、重命名、删除及交互式冲突解决横幅
- **GitHub 集成**
  - 支持自动检测 `gh` CLI、浏览器 OAuth Device Flow 授权登录，以及 Personal Access Token（安全存储于系统钥匙串）
  - 支持浏览并克隆 GitHub 仓库、预览 PR 的 Markdown 详情与 CI 检查状态、检出 PR 分支及创建新 PR
- **四套原创主题（均支持浅色 / 深色）**
  - **轻霜 Frost** *(默认)* — macOS 原生侧边栏毛玻璃质感与悬浮工作区
  - **纸墨 Ink** — 零阴影 1px 精密分割线，温暖宣纸浅色与纯黑曜石暗色
  - **石墨 Graphite** — 通栏命令标题栏（`⌘K` / `Ctrl+K`）、字母徽标与底部状态栏
  - **松林 Grove** — 舒缓双悬浮卡片布局，北欧雾绿浅色与天鹅绒松绿暗色
- **效率与更新**
  - 全局命令面板（`⌘K` / `Ctrl+K`）、仓库设置（Remote 地址、本地 Git 身份、`.gitignore`）、外部编辑器 / 终端 / 文件管理器快捷打开
  - 支持可选的后台定时 Fetch（默认关闭）以及内置自动/手动检查更新
  - 完整支持 **英文** 与 **简体中文** 界面

## 界面预览

| 轻霜 Frost（深色）· 提交历史 | 纸墨 Ink（深色）· 曜石黑 |
| :---: | :---: |
| ![轻霜 Frost 深色 — 提交历史](./docs/screenshots/frost-dark-history.png) | ![纸墨 Ink 深色主题](./docs/screenshots/ink-dark.png) |
| **石墨 Graphite（深色）· 双栏对比** | **松林 Grove（浅色）· 北欧雾绿** |
| ![石墨 Graphite 深色 — 双栏 Diff](./docs/screenshots/graphite-dark-split.png) | ![松林 Grove 浅色主题](./docs/screenshots/grove-light.png) |

## 常用快捷键

| 操作 | macOS | Windows / Linux |
| :--- | :--- | :--- |
| 命令面板 | `⌘ K` | `Ctrl + K` |
| 折叠 / 展开左侧仓库栏 | `⌘ \` | `Ctrl + \` |
| 切换 变更 / 历史 视图 | `⌘ 1` / `⌘ 2` | `Ctrl + 1` / `Ctrl + 2` |
| 切换 单栏 / 双栏 Diff | `⌘ ⇧ D` | `Ctrl + Shift + D` |
| 分支切换 / 分支对比 | `⌘ B` / `⌘ ⇧ B` | `Ctrl + B` / `Ctrl + Shift + B` |
| 新建分支 | `⌘ ⇧ N` | `Ctrl + Shift + N` |
| 推送 / 拉取 / 获取（Fetch） | `⌘ P` / `⌘ ⇧ P` / `⌘ ⇧ T` | `Ctrl + P` / `Ctrl + Shift + P` / `Ctrl + Shift + T` |
| 刷新状态与历史 | `⌘ R` | `Ctrl + R` |
| 添加本地 / 克隆 / 创建仓库 | `⌘ O` / `⌘ ⇧ O` / `⌘ N` | `Ctrl + O` / `Ctrl + Shift + O` / `Ctrl + N` |
| 在终端 / 编辑器 / 文件夹中打开 | `` Ctrl + ` `` / `⌘ ⇧ A` / `⌘ ⇧ F` | `` Ctrl + ` `` / `Ctrl + Shift + A` / `Ctrl + Shift + F` |
| 在 GitHub 上查看 | `⌘ ⇧ G` | `Ctrl + Shift + G` |
| 打开设置 | `⌘ ,` | `Ctrl + ,` |

## 技术栈

- **开发语言**：纯 Go（`CGO_ENABLED=0`）
- **界面与打包**：[MyGo](https://github.com/egoist/mygo)（原生 GPU 渲染 UI、系统钥匙串密钥管理、原生菜单、文件选择框、自动更新插件）
- **Git 引擎**：直接调用系统 `git` CLI（完整兼容你已有的 SSH 密钥、GPG 签名、凭据助手与 Git Hooks）

## 本地开发与构建

### 环境要求

- **Go** `1.27+`（详见 `go.mod`）
- 系统已安装 **Git** 且位于 `PATH` 中

### 启动开发模式

```bash
go tool mygo dev
```

### 更新多语言文案代码

修改 `locales/en.json` 或 `locales/zh-Hans.json` 后执行：

```bash
go tool mygo generate
go tool mygo i18n check .
```

### 静态检查与测试

```bash
go vet ./...
go tool mygo vet .
CGO_ENABLED=0 go test ./...
```

### 打包各平台安装包

```bash
# macOS (.app 与 .dmg)
go tool mygo build -platform darwin/arm64

# Windows (.exe 与安装包)
go tool mygo build -platform windows/amd64

# Linux (.tar.gz、.deb、.rpm、PKGBUILD)
go tool mygo build -platform linux/amd64
```

### 可选：内置 GitHub OAuth Device Flow Client ID

用户可直接在 **设置 → GitHub** 中填写自己的 GitHub OAuth App Client ID，也可以在构建时通过 `-ldflags` 注入默认 Client ID：

```bash
go build -ldflags="-X main.githubClientID=Ov23..." .
```

### 可选：配置应用自动更新

Treen 已在 **设置 → 应用更新** 中集成 `mygo/plugins/updater` 自动与手动更新检查。如需为你自己发布的版本启用签名更新，可执行 `go tool mygo keygen` 生成密钥对，妥善保管私钥 `mygo-update.key`（仅放在 CI Secrets 中，切勿提交到仓库），并在 `mygo.json` 中补全 `"updates"` 配置。

## 目录结构

```text
.
├── main.go                 # 应用入口、窗口初始化与更新器注册
├── app.go                  # 核心响应式状态与基础 Git 流程
├── app_phase2.go           # Stash、变基/冲突解决、提交历史高级操作、标签
├── app_phase3.go           # OAuth Device Flow、PR 预览、后台 Fetch、更新与命令面板
├── view_*.go               # 原生 MyGo UI 视图（主框架、侧边栏、变更、Diff、历史、PR、弹窗等）
├── theme.go / styles.go    # 4 套原创主题 × 浅色/深色配色与通用样式
├── icons.go                # 预解析 SVG 图标集
├── menus.go / platform.go  # 原生菜单栏与外部工具启动器
├── internal/
│   ├── git/                # Git CLI 封装、Diff/Patch 解析、分支/变基/Stash/日志/标签
│   ├── github/             # GitHub REST API、OAuth Device Flow 与 gh CLI 集成
│   └── store/              # 仓库列表与用户偏好持久化存储
├── locales/                # 英文与简体中文多语言文案
├── resources/              # 跨平台应用图标（PNG）
└── icon/                   # 已编译的 macOS 液态玻璃图标资源目录（Assets.car）
```

## 致谢

- 基于 [MyGo](https://github.com/egoist/mygo)（MIT 协议）构建。
- `icons.go` 中的界面线性图标改自 [Lucide Icons](https://lucide.dev)（ISC 协议）与 [Feather Icons](https://feathericons.com)（MIT 协议）。

## 开源协议

本项目基于 [MIT 协议](./LICENSE) 开源。
