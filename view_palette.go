package main

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/cuikaipeng/treen/internal/git"
	"github.com/cuikaipeng/treen/locales"
)

func (a *app) commandPaletteView() {
	items := ui.NewMemoFunc(func() []command.Item {
		// Ensure palette text refreshes when locale changes.
		_ = locales.CommandPalette()

		hasRepo := a.activePath.Get() != ""
		st := a.status.Get()
		remote := st.RemoteName
		if remote == "" {
			remote = "origin"
		}
		hasFiles := len(st.Files) > 0
		hasGH := st.GitHubOwner != ""
		hasState := st.State != git.StateNormal

		pushTitle := locales.PushOrigin(remote)
		if st.NeedsPublish() {
			pushTitle = locales.PublishBranch()
		}
		canBranchSync := hasRepo && st.HasRemote && !st.Missing && !st.Detached && !st.Unborn

		out := []command.Item{
			{ID: "cmd:changes", Title: locales.ShowChanges(), Keywords: "changes diff 变更 差异", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.Key1}, Disabled: !hasRepo},
			{ID: "cmd:history", Title: locales.ShowHistory(), Keywords: "history log commits 历史 提交", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.Key2}, Disabled: !hasRepo},
			{ID: "cmd:fetch", Title: locales.FetchOrigin(remote), Keywords: "fetch sync 获取 同步", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyT}, Disabled: !hasRepo || !st.HasRemote || st.Missing},
			{ID: "cmd:pull", Title: locales.PullOrigin(remote), Keywords: "pull sync 拉取", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP}, Disabled: !canBranchSync || st.Upstream == "" || st.UpstreamGone},
			{ID: "cmd:push", Title: pushTitle, Keywords: "push publish 推送 发布", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyP}, Disabled: !canBranchSync},
			{ID: "cmd:refresh", Title: locales.Refresh(), Keywords: "refresh reload status 刷新 状态", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyR}, Disabled: !hasRepo},
			{ID: "cmd:new-branch", Title: locales.NewBranch(), Keywords: "branch create new 分支 新建", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyN}, Disabled: !hasRepo},
			{ID: "cmd:compare", Title: locales.Compare(), Keywords: "compare branch diff 对比 分支", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyB}, Disabled: !hasRepo},
			{ID: "cmd:new-tag", Title: locales.NewTag(), Keywords: "tag release 标签", Disabled: !hasRepo || st.Unborn},
			{ID: "cmd:stash", Title: locales.StashChanges(), Keywords: "stash save wip 储藏 暂存", Disabled: !hasRepo || !hasFiles},
			{ID: "cmd:pop-stash", Title: locales.PopStash(strconv.Itoa(st.StashCount)), Keywords: "stash pop restore 恢复 储藏", Disabled: !hasRepo || st.StashCount == 0},
			{ID: "cmd:diff-layout", Title: locales.ToggleDiffLayout(), Keywords: "unified split diff 单栏 双栏", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyD}, Disabled: !hasRepo},
			{ID: "cmd:diff-wrap", Title: locales.ToggleWrap(), Keywords: "wrap line diff 换行", Disabled: !hasRepo},
			{ID: "cmd:sidebar", Title: locales.ToggleSidebar(), Keywords: "sidebar toggle 侧边栏", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyBackslash}},
			{ID: "cmd:editor", Title: locales.OpenInEditor(), Keywords: "editor code vscode cursor zed 编辑器", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyA}, Disabled: !hasRepo},
			{ID: "cmd:terminal", Title: locales.OpenInTerminal(), Keywords: "terminal shell console 终端", Shortcut: command.Shortcut{Mods: ui.Ctrl, Key: ui.KeyBackquote}, Disabled: !hasRepo},
			{ID: "cmd:reveal", Title: locales.RevealInFolder(), Keywords: "finder explorer folder reveal 文件夹", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyF}, Disabled: !hasRepo},
			{ID: "cmd:add-local", Title: locales.AddLocal(), Keywords: "add local repository folder 添加 本地 仓库", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyO}},
			{ID: "cmd:clone", Title: locales.CloneRepository(), Keywords: "clone url github 克隆 仓库", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyO}},
			{ID: "cmd:create-repo", Title: locales.CreateRepository(), Keywords: "create new init repository 新建 仓库", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyN}},
			{ID: "cmd:repo-settings", Title: locales.RepoSettings(), Keywords: "repository settings remote gitignore 仓库 设置", Disabled: !hasRepo},
			{ID: "cmd:settings", Title: locales.Settings(), Keywords: "settings preferences theme language 设置 偏好", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyComma}},
			{ID: "cmd:check-updates", Title: locales.CheckForUpdates(), Keywords: "update upgrade version check release 更新 检查 版本 升级"},
			{ID: "cmd:theme-frost", Title: locales.Theme() + ": " + locales.ThemeFrost(), Keywords: "theme frost glass vibrancy frosted 主题 轻霜 毛玻璃 浮岛"},
			{ID: "cmd:theme-ink", Title: locales.Theme() + ": " + locales.ThemeInk(), Keywords: "theme ink paper obsidian swiss hairline 主题 纸墨 黑曜 极简"},
			{ID: "cmd:theme-graphite", Title: locales.Theme() + ": " + locales.ThemeGraphite(), Keywords: "theme graphite dark precision instrument 主题 石墨 暗夜 精密 仪表"},
			{ID: "cmd:theme-grove", Title: locales.Theme() + ": " + locales.ThemeGrove(), Keywords: "theme grove pine mist twin cards 主题 松林 双浮卡 画廊"},
			{ID: "cmd:mode-system", Title: locales.Appearance() + ": " + locales.AppearanceSystem(), Keywords: "appearance system auto 外观 系统"},
			{ID: "cmd:mode-light", Title: locales.Appearance() + ": " + locales.AppearanceLight(), Keywords: "appearance light 外观 浅色"},
			{ID: "cmd:mode-dark", Title: locales.Appearance() + ": " + locales.AppearanceDark(), Keywords: "appearance dark 外观 深色"},
		}
		if hasGH {
			out = append(out,
				command.Item{ID: "cmd:create-pr", Title: locales.CreatePullRequest(), Keywords: "pr pull request github 创建"},
				command.Item{ID: "cmd:github", Title: locales.ViewOnGitHub(), Keywords: "github browser web 打开", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyG}},
			)
		}
		if hasState {
			out = append(out,
				command.Item{ID: "cmd:continue", Title: locales.ContinueOp(), Keywords: "continue merge rebase 继续", Disabled: st.HasConflicts()},
				command.Item{ID: "cmd:abort", Title: locales.AbortOp(), Keywords: "abort merge rebase 中止"},
			)
		}

		// Repositories.
		active := a.activePath.Get()
		for _, it := range a.repos.Get() {
			if it.path == active {
				continue
			}
			name := it.name.Get()
			detail := it.branch.Get()
			if g := it.group.Get(); g != "" {
				if detail != "" {
					detail = g + " · " + detail
				} else {
					detail = g
				}
			}
			out = append(out, command.Item{
				ID:       "repo:" + it.path,
				Title:    locales.SwitchToRepo(name),
				Detail:   detail,
				Keywords: "repo repository switch 仓库 切换 " + name + " " + it.group.Get(),
			})
		}

		// Branches.
		seenBranch := make(map[string]bool)
		for _, b := range a.branches.Get() {
			if b.IsCurrent || b.Name == "" || seenBranch[b.Name] {
				continue
			}
			seenBranch[b.Name] = true
			out = append(out, command.Item{
				ID:       "branch:" + b.Name,
				Title:    locales.CheckoutBranchCmd(b.Name),
				Detail:   locales.Branches(),
				Keywords: "branch checkout switch 分支 切换 " + b.Name,
			})
		}

		return out
	}, nil)

	command.Palette(a.palette, items, a.runCommand)
}
