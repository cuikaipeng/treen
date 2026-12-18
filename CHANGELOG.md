# Changelog

All notable changes to Treen will be documented in this file.
`mygo build` reads each version's section when generating update release notes.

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
