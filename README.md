<div align="center">

<img src="./resources/icon.png" alt="Treen icon" width="96" height="96" />

# Treen

**A simple, lightweight, native cross-platform Git client built in pure Go.**

No Electron · No WebView · No cgo · macOS, Windows & Linux

**English** | [简体中文](./README.zh-CN.md)

</div>

---

![Treen — Frost Light theme showing the fixed repository sidebar and unified Go diff](./docs/screenshots/frost-light.png)

## Overview

**Treen** is a focused desktop Git client designed around everyday Git workflows—inspired by the clarity of GitHub Desktop, paired with a **fixed left repository sidebar** for instant switching across projects.

Built with [MyGo](https://github.com/egoist/mygo), Treen renders natively on the GPU in pure Go with zero browser runtime overhead, fast startup, and low memory usage across **macOS**, **Windows**, and **Linux**.

## Installation

Download the latest release for macOS, Windows, or Linux from the [Releases](https://github.com/cuikaipeng/treen/releases) page.

### macOS Note (Unsigned / Ad-hoc Signed Build)

Because release builds are not currently signed with an Apple Developer ID certificate or notarized by Apple, macOS Gatekeeper may display *"Treen.app is damaged and can't be opened"* or warn about an unidentified developer after downloading.

After dragging `Treen.app` into `/Applications`, remove the quarantine attribute in Terminal and launch normally:

```bash
xattr -cr /Applications/Treen.app
```

Alternatively, if macOS only blocks it as an unidentified developer, open **System Settings → Privacy & Security** and click **Open Anyway**.

## Features

- **Fixed Repository Sidebar**
  - Always-visible, resizable, and collapsible repository list with instant switching
  - Search, pin favorites, organize into custom groups, drag to reorder, and drag-and-drop local folders to add repositories
  - Live dirty indicator and ahead/behind badges
- **Changes & Diff**
  - Unified and Split diff views (`Unified` with line wrap enabled by default)
  - Syntax highlighting, inline word diffs, and 2-up image diff preview
  - File-, hunk-, and line-level staging, unstaging, and discarding
  - Commit, Amend, Undo last commit, and collapsible **Stashed Changes** (preview diff, Restore, Apply, Discard)
- **History & Branch Management**
  - Virtualized commit history with search and branch comparison (Behind / Ahead)
  - Multi-select Squash, linear unpushed commit reordering, Revert, Cherry-pick, and Tags management
  - Branch switcher with **Branches**, **Tags**, and **Pull Requests** tabs; Merge, Rebase, Rename, Delete, and interactive conflict resolution banner
- **GitHub Integration**
  - Automatic `gh` CLI detection, OAuth Device Flow sign-in, or Personal Access Token stored securely in the OS keychain
  - Browse & clone your GitHub repositories, preview Pull Requests with Markdown & CI check status, check out PR branches, and create new PRs
- **Four Native Themes (Light & Dark)**
  - **Frost** *(default)* — Native macOS sidebar vibrancy with a floating workspace canvas
  - **Ink** — Zero-shadow architectural hairlines in warm Paper (Light) and Obsidian (Dark)
  - **Graphite** — Full-width command titlebar (`⌘K` / `Ctrl+K`), repo monograms, and bottom telemetry footer
  - **Grove** — Calm twin floating cards in Nordic Mist (Light) and Velvet Pine (Dark)
- **Productivity & Updates**
  - Command Palette (`⌘K` / `Ctrl+K`), Repository Settings (Remote URL, local Git identity, `.gitignore`), external editor / terminal / file manager launchers
  - Optional background auto-fetch (off by default) and built-in auto-update / manual update checker
  - Localized in **English** and **Simplified Chinese**

## Screenshots

| Frost (Dark) · Commit History | Ink (Dark) · Obsidian |
| :---: | :---: |
| ![Frost Dark — Commit History](./docs/screenshots/frost-dark-history.png) | ![Ink Dark — Obsidian theme](./docs/screenshots/ink-dark.png) |
| **Graphite (Dark) · Split Diff** | **Grove (Light) · Nordic Mist** |
| ![Graphite Dark — Split Diff](./docs/screenshots/graphite-dark-split.png) | ![Grove Light — Nordic Mist theme](./docs/screenshots/grove-light.png) |

## Keyboard Shortcuts

| Action | macOS | Windows / Linux |
| :--- | :--- | :--- |
| Command Palette | `⌘ K` | `Ctrl + K` |
| Toggle Repository Sidebar | `⌘ \` | `Ctrl + \` |
| Switch to Changes / History | `⌘ 1` / `⌘ 2` | `Ctrl + 1` / `Ctrl + 2` |
| Toggle Unified / Split Diff | `⌘ ⇧ D` | `Ctrl + Shift + D` |
| Branches / Compare | `⌘ B` / `⌘ ⇧ B` | `Ctrl + B` / `Ctrl + Shift + B` |
| New Branch | `⌘ ⇧ N` | `Ctrl + Shift + N` |
| Push / Pull / Fetch | `⌘ P` / `⌘ ⇧ P` / `⌘ ⇧ T` | `Ctrl + P` / `Ctrl + Shift + P` / `Ctrl + Shift + T` |
| Refresh Status & History | `⌘ R` | `Ctrl + R` |
| Add Local / Clone / Create Repo | `⌘ O` / `⌘ ⇧ O` / `⌘ N` | `Ctrl + O` / `Ctrl + Shift + O` / `Ctrl + N` |
| Open in Terminal / Editor / Folder | `` Ctrl + ` `` / `⌘ ⇧ A` / `⌘ ⇧ F` | `` Ctrl + ` `` / `Ctrl + Shift + A` / `Ctrl + Shift + F` |
| View on GitHub | `⌘ ⇧ G` | `Ctrl + Shift + G` |
| Settings | `⌘ ,` | `Ctrl + ,` |

## Tech Stack

- **Language**: Pure Go (`CGO_ENABLED=0`)
- **UI & Packaging**: [MyGo](https://github.com/egoist/mygo) (native GPU-rendered UI, OS Keychain secrets, native menus, file dialogs, auto-updater)
- **Git Engine**: System `git` CLI invoked cleanly with structured argument lists (respects your existing SSH keys, GPG signing, credential helpers, and hooks)

## Development

### Prerequisites

- **Go** `1.27+` (see `go.mod`)
- **Git** installed and available in `PATH`

### Run in Development Mode

```bash
go tool mygo dev
```

### Generate Localization Accessors

After editing `locales/en.json` or `locales/zh-Hans.json`:

```bash
go tool mygo generate
go tool mygo i18n check .
```

### Verify & Test

```bash
go vet ./...
go tool mygo vet .
CGO_ENABLED=0 go test ./...
```

### Build Release Packages

```bash
# macOS (.app & .dmg)
go tool mygo build -platform darwin/arm64

# Windows (.exe & installer)
go tool mygo build -platform windows/amd64

# Linux (.tar.gz, .deb, .rpm, PKGBUILD)
go tool mygo build -platform linux/amd64
```

### Optional: Built-in GitHub OAuth Device Flow Client ID

Users can enter their own GitHub OAuth App Client ID directly in **Settings → GitHub**, or you can inject a default Client ID at build time:

```bash
go build -ldflags="-X main.githubClientID=Ov23..." .
```

### Optional: Auto-Updates

Treen integrates `mygo/plugins/updater` with both manual and automatic update checks in **Settings → Updates**. To enable signed updates for your own release distribution, generate a signing key pair with `go tool mygo keygen`, keep `mygo-update.key` private (store it in CI secrets, never commit it), and add the `"updates"` block to `mygo.json`.

## Project Structure

```text
.
├── main.go                 # App entry point, window setup, updater init
├── app.go                  # Core reactive app state & Phase 1 workflows
├── app_phase2.go           # Stash, rebase/conflicts, history actions, tags
├── app_phase3.go           # OAuth Device Flow, PRs, auto-fetch, updater, palette actions
├── view_*.go               # Native MyGo UI views (shell, sidebar, changes, diff, history, PR, dialogs, palette)
├── theme.go / styles.go    # 4 themes × Light/Dark palettes & reusable styles
├── icons.go                # Parsed SVG icons
├── menus.go / platform.go  # Native menus & OS launchers
├── internal/
│   ├── git/                # Git CLI wrapper, diff/patch parser, branch/rebase/stash/log/tag
│   ├── github/             # GitHub REST API, OAuth Device Flow, gh CLI integration
│   └── store/              # Persistent repository list & user preferences
├── locales/                # English & Simplified Chinese localization catalogs
├── resources/              # Cross-platform app icons (PNG)
└── icon/                   # Compiled macOS Liquid Glass asset catalogs (Assets.car)
```

## Acknowledgments

- Built with [MyGo](https://github.com/egoist/mygo) (MIT License).
- UI stroke icons in `icons.go` are adapted from [Lucide Icons](https://lucide.dev) (ISC License) and [Feather Icons](https://feathericons.com) (MIT License).

## License

Licensed under the [MIT License](./LICENSE).
