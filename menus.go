package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"github.com/cuikaipeng/treen/internal/github"
	"github.com/cuikaipeng/treen/locales"
)

func (a *app) installMenu() {
	items := []*mygo.MenuItem{
		{
			Label: locales.AppName(),
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleAbout},
				updater.MenuItem(),
				mygo.Separator(),
				{Label: locales.SettingsShortcut(), Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.settingsOpen.Set(true)
				}},
				mygo.Separator(),
				{Role: mygo.RoleHide},
				{Role: mygo.RoleHideOthers},
				{Role: mygo.RoleUnhide},
				mygo.Separator(),
				{Role: mygo.RoleQuit},
			},
		},
		{
			Label: locales.MenuFile(),
			Submenu: []*mygo.MenuItem{
				{Label: locales.CreateRepository(), Accelerator: "CmdOrCtrl+N", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.openAddDialog(addTabCreate)
				}},
				{Label: locales.AddLocal(), Accelerator: "CmdOrCtrl+O", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.openAddDialog(addTabLocal)
				}},
				{Label: locales.CloneRepository(), Accelerator: "CmdOrCtrl+Shift+O", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.openAddDialog(addTabClone)
				}},
				mygo.Separator(),
				{Role: mygo.RoleClose},
			},
		},
		{Role: mygo.RoleEditMenu},
		{
			Label: locales.MenuView(),
			Submenu: []*mygo.MenuItem{
				{Label: locales.CommandPalette(), Accelerator: "CmdOrCtrl+K", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.openCommandPalette()
				}},
				{Label: locales.ToggleSidebar(), Accelerator: "CmdOrCtrl+\\", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.toggleSidebar()
				}},
				mygo.Separator(),
				{Label: locales.ShowChanges(), Accelerator: "CmdOrCtrl+1", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.activeTab.Set(tabChanges)
				}},
				{Label: locales.ShowHistory(), Accelerator: "CmdOrCtrl+2", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.activeTab.Set(tabHistory)
				}},
				{Label: locales.ToggleDiffLayout(), Accelerator: "CmdOrCtrl+Shift+D", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.toggleDiffLayout()
				}},
				mygo.Separator(),
				{Role: mygo.RoleToggleFullScreen},
			},
		},
		{
			Label: locales.MenuRepository(),
			Submenu: []*mygo.MenuItem{
				{Label: locales.PushOrigin("origin"), Accelerator: "CmdOrCtrl+P", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.push(false)
				}},
				{Label: locales.PullOrigin("origin"), Accelerator: "CmdOrCtrl+Shift+P", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.pull()
				}},
				{Label: locales.FetchOrigin("origin"), Accelerator: "CmdOrCtrl+Shift+T", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.fetch(a.activePath.Peek())
				}},
				{Label: locales.Refresh(), Accelerator: "CmdOrCtrl+R", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.refreshStatus(true)
					a.refreshHistory()
				}},
				mygo.Separator(),
				{Label: locales.StashChanges(), Click: func(*mygo.MenuItem, *mygo.Window) {
					a.stashAll()
				}},
				{Label: locales.RepoSettings(), Click: func(*mygo.MenuItem, *mygo.Window) {
					a.openRepoSettings()
				}},
				{Label: locales.OpenInTerminal(), Accelerator: "Ctrl+`", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.openTerminalFor(a.activePath.Peek())
				}},
				{Label: locales.OpenInEditor(), Accelerator: "CmdOrCtrl+Shift+A", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.openEditorFor(a.activePath.Peek())
				}},
				{Label: locales.RevealInFolder(), Accelerator: "CmdOrCtrl+Shift+F", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.revealPath(a.activePath.Peek())
				}},
				{Label: locales.ViewOnGitHub(), Accelerator: "CmdOrCtrl+Shift+G", Click: func(*mygo.MenuItem, *mygo.Window) {
					st := a.status.Peek()
					if st.GitHubOwner != "" && st.GitHubRepo != "" {
						a.openURL(github.RepoURL(st.GitHubOwner, st.GitHubRepo))
					}
				}},
			},
		},
		{
			Label: locales.MenuBranch(),
			Submenu: []*mygo.MenuItem{
				{Label: locales.NewBranch(), Accelerator: "CmdOrCtrl+Shift+N", Click: func(*mygo.MenuItem, *mygo.Window) {
					if a.activePath.Peek() != "" {
						a.openNewBranchDialog("")
					}
				}},
				{Label: locales.Branches(), Accelerator: "CmdOrCtrl+B", Click: func(*mygo.MenuItem, *mygo.Window) {
					a.openBranchPopover()
				}},
				{Label: locales.Compare(), Accelerator: "CmdOrCtrl+Shift+B", Click: func(*mygo.MenuItem, *mygo.Window) {
					if a.activePath.Peek() != "" {
						a.activeTab.Set(tabHistory)
						a.comparePopOpen.Set(true)
						a.refreshBranches()
					}
				}},
				{Label: locales.NewTag(), Click: func(*mygo.MenuItem, *mygo.Window) {
					if a.activePath.Peek() != "" {
						a.openNewTagDialog("HEAD")
					}
				}},
				mygo.Separator(),
				{Label: locales.CreatePullRequest(), Click: func(*mygo.MenuItem, *mygo.Window) {
					a.openCreatePR()
				}},
			},
		},
		{Role: mygo.RoleWindowMenu},
	}

	if !isMac() {
		// On Windows and Linux, drop the macOS application menu and put Settings under File.
		file := items[1]
		file.Submenu = append(file.Submenu[:len(file.Submenu)-1],
			updater.MenuItem(),
			&mygo.MenuItem{Label: locales.SettingsShortcut(), Accelerator: "Ctrl+,", Click: func(*mygo.MenuItem, *mygo.Window) {
				a.settingsOpen.Set(true)
			}},
			mygo.Separator(),
			file.Submenu[len(file.Submenu)-1],
		)
		items = items[1:]
	}
	mygo.App.SetMenu(mygo.NewMenu(items))
}
