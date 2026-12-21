# Changelog

All notable changes to Treen will be documented in this file.
`mygo build` reads each version's section when generating update release notes.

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
