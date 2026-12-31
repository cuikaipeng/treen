# Changelog

All notable changes to Treen will be documented in this file.
`mygo build` reads each version's section when generating update release notes.

## 0.1.11

- Fix the macOS Liquid Glass app icon (`icon/Assets.car`) appearing inset as a smaller square tile inside the icon squircle in `v0.1.10`; rebuild with a full-bleed native `1024×1024` layer compiled with `actool --optimization space` so the icon matches the crisp full-bleed Crystal Light look while keeping the installer size savings.

## 0.1.10

- **Smaller installers and app footprint**: remove the redundant bundled `Contents/Resources/icon.png` by moving the source icon to `icon/icon.png` and optimizing both the cross-platform PNG and compiled macOS Liquid Glass `Assets.car` (shrinking the macOS Apple Silicon `.dmg` from 12.8 MB to 10.2 MB and installed `Treen.app` from 28.9 MB to 26.6 MB with identical visual quality).
- **Lower steady-state & background memory usage**: tune default `GOGC` to `50` (unless `GOGC` is explicitly set), release raw image diff bytes (`OldBytes`/`NewBytes`, up to 20 MB) immediately after GPU decoding while comparing edits via SHA-256 hashes, lazily load commit diffs only when viewing **History**, release off-screen tab diff/editor state when switching tabs, and trim transient GitHub/PR/off-screen caches + return freed Go heap pages (`debug.FreeOSMemory`) on window minimize/hide and OS memory warnings.
- **Zero-wakeup background idle & faster file watching**: defer file-watcher Git refreshes while minimized or hidden and flush once when returning to Treen, expand ignored build/cache directories (`.nuxt`, `.turbo`, `.cache`, `.parcel-cache`, `.vite`, `venv`, `.pytest_cache`, `.mypy_cache`, `.gradle`, `Pods`, `DerivedData`, `coverage`, `.git/fsmonitor--daemon`), and fast-path skip redundant working diff reloads when the selected file and `.git/index` timestamps/sizes are unchanged.

## 0.1.9

- Preserve the user's chosen or typed local path in the **Add Repository → Clone** dialog when selecting a GitHub repository or entering a URL (replacing only the trailing repository folder name when switching repositories, instead of resetting back to the default clone directory).
- Remember and persist the last chosen clone / create parent directory across dialog sessions and app restarts, and automatically open the OS folder picker at the nearest existing parent directory when the target repository folder has not been created yet.

## 0.1.8

- Live-refresh the currently selected file's working diff whenever the file watcher triggers, Treen regains focus, the user switches back to **Changes**, or the selected file is clicked again — without needing to switch repositories or manually refresh (`⌘R` / `Ctrl+R`).
- Compare freshly loaded diffs against the current snapshot before rebuilding the diff viewer so unchanged files skip redundant re-renders and preserve scroll position and line selection with zero flicker.

## 0.1.7

- Fix newly committed changes failing to appear in the **History** tab: automatically refresh History (and active branch comparisons) whenever `HEAD`, branch, unborn status, or ahead/behind counts change during status refreshes (file watcher, window focus, or background auto-fetch), or whenever switching to **History** via tabs, keyboard shortcuts (`⌘2` / `Ctrl+2`), menus, or the Command Palette.
- Keep the **History** (and **Changes**) virtualized list anchored at the top when scrolled to the top (`KeepOffset`), preventing newly prepended commits on repositories with long histories from being scrolled above the viewport; automatically advance commit selection to the new `HEAD`.
- Harden `git log` invocations with `--no-show-signature`, `--decorate=short`, `--encoding=UTF-8`, and a bounded 3s timeout on unpushed commit detection, plus cross-platform path normalization in the `.git` file watcher ignore filter.

## 0.1.6

- Prevent accidental commits when pressing `Enter` in the commit summary input (for example when confirming English text inside Chinese IME); committing from either the summary or description field now consistently uses `⌘↵` (macOS) / `Ctrl+↵` (Windows & Linux), matching the Commit button shortcut hint.

## 0.1.5

- Reuse Treen's signed-in GitHub token automatically for `https://github.com` Git network operations (`fetch`, `pull`, `push`, `clone`, `checkout PR`, `push tag`) via a URL-scoped `GIT_CONFIG_COUNT` credential helper (with automatic fallback for multi-account/SSO repos), eliminating repeated Windows Git Credential Manager `127.0.0.1` browser OAuth hangs.
- Improve Windows Git subprocess handling: switch to `CREATE_NO_WINDOW` instead of `SW_HIDE`, ensure `NO_PROXY` always bypasses `localhost` and `127.0.0.1` when proxy env vars are active, raise interactive sync timeouts to 5 minutes, and disable interactive GCM prompts (`GCM_INTERACTIVE=never`) during quiet background auto-fetch.
- Replace Windows' oversized 46×44 caption button overlay with compact, theme-matched rounded Minimize, Maximize/Restore, and Close controls across all four themes and the welcome screen while preserving native Windows 11 Snap Layouts via `MaximizeButton()`.
- Fix live `gh` CLI detection without restarting Treen on Windows: read live Windows Registry `PATH` / environment variables (including WinGet, Scoop, and Chocolatey locations), query `gh auth token --hostname github.com`, respect live Windows System Proxy settings for GitHub API requests, and automatically re-check `gh` authentication when refocusing Treen.

## 0.1.4

- Add a smooth, critically damped spring animation when expanding and collapsing the left repository sidebar, with paint-time sliding and subtle fade so sidebar rows never reflow or jitter mid-transition, full support for mid-flight reversal and system Reduce Motion, and synchronized macOS traffic-light clearance across all four themes.
- Preserve drag-to-resize, hover highlight, keyboard resizing, and double-click width reset on the animated sidebar divider.
- Refine Simplified Chinese sync wording from "发布分支" to "推送分支" for clearer Git push terminology.

## 0.1.3

- Fix missing Publish/Push button when cloning an empty remote repository (or when a branch's tracked remote ref is gone): detect missing upstream refs from `git status --porcelain=v2` and surface **Publish branch** (`git push -u`) instead of falling back to **Fetch**.
- Add explicit **Pull** and **Push / Publish branch** actions to the toolbar `···` overflow menu and align Command Palette (`⌘K` / `Ctrl+K`) sync commands with unpublished branch state.
- Show a primary **Publish branch** / **Push** button in the clean working tree view whenever the current branch is unpublished or has unpushed commits.

## 0.1.2

- Fix long filenames in the Changes and History/Stash file lists overflowing over status badges; keep filenames readable while collapsing directory paths first, cleanly truncate very long names with an ellipsis, and show the full path in a hover tooltip.
- Automatically refresh sidebar dirty counts, branches, and ahead/behind badges for all inactive repositories when restoring from minimized, refocusing the window, or triggering Refresh (`⌘R` / `Ctrl+R`), with 1.5s throttling and bounded concurrency (zero background usage while minimized).
- Add lightweight, non-intrusive Conventional Commit prefix suggestions (`fix:`, `feat:`, `chore:`, `refactor:`, `docs:`, `style:`, `test:`, `perf:`, `build:`, `ci:`, `revert:`) in the commit summary input with `Tab` / `↑` / `↓` / `Esc` and click completion.

## 0.1.1

- Fix `gh` CLI detection in packaged macOS/Linux/Windows GUI builds by enriching `PATH` at startup (including `/opt/homebrew/bin` and `/usr/local/bin`) and checking standard GitHub CLI install locations.
- Show live checking state (`Checking…`) and clear inline error messages when clicking **Detect gh** in **Settings → GitHub** (distinguishing missing `gh`, unauthenticated `gh`, and API errors).
- Automatically enrich desktop `PATH` for external CLI tools (`git-lfs`, `code`, `cursor`, `zed`) when launched from Finder, Dock, or Spotlight.
- Add platform-explicit installer filenames (`macos`, `windows`, `linux`) and a direct Downloads table to release notes.

## 0.1.0

- Initial release of Treen, built with pure-Go MyGo native GPU UI (no Electron, no WebView, no cgo).
- Fixed, resizable, collapsible left repository sidebar with search, pinning, custom groups, drag-to-reorder, and drag-and-drop folder import.
- Changes & Diff view powered by `editor.DiffView`: Unified/Split layouts, syntax highlighting, word diffs, line wrap, hunk- and line-level staging/unstaging/discarding, and 2-up image diff preview.
- Commit, Amend, Undo last commit, and collapsible Stashed changes panel with diff preview, Restore, Apply, and Discard.
- History view with commit search, virtualized list, branch comparison (Behind/Ahead), multi-select Squash, linear unpushed commit reordering, Revert, Cherry-pick, and Tags management.
- Branch switcher with Branches, Tags, and Pull Requests tabs; Merge, Rebase, Rename, Delete, and interactive conflict resolution banner (Merge/Rebase/Cherry-pick/Revert).
- GitHub integration via automatic `gh` CLI detection, OAuth Device Flow browser sign-in, or Personal Access Token stored in the system keychain; repository clone list, PR preview with Markdown & CI check status dots, PR checkout, and PR creation.
- Command palette (`⌘K` / `Ctrl+K`), Repository settings dialog (Remote URL, local Git identity, `.gitignore`), and optional background auto-fetch.
- Four original themes — Frost (native macOS sidebar vibrancy), Ink, Graphite, and Grove — each with calibrated Light and Dark presets, plus English and Simplified Chinese localization.
- Built-in automatic and manual update checking via `mygo/plugins/updater`, and native macOS Liquid Glass app icon (`Assets.car`).
