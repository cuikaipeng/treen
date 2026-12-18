package main

import (
	"path"
	"path/filepath"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/treen/internal/git"
	"github.com/cuikaipeng/treen/internal/github"
	"github.com/cuikaipeng/treen/locales"
)

func (a *app) dialogsView() {
	ui.Dialog(a.addDialogOpen, a.addRepoDialogView)
	ui.Dialog(a.newBranchOpen, a.newBranchDialogView)
	ui.Dialog(a.renameBranchOpen, a.renameBranchDialogView)
	ui.Dialog(a.createPROpen, a.createPRDialogView)
	ui.Dialog(a.settingsOpen, a.settingsDialogView)
	ui.Dialog(a.squashOpen, a.squashDialogView)
	ui.Dialog(a.newTagOpen, a.newTagDialogView)
	ui.Dialog(a.repoSettingsOpen, a.repoSettingsDialogView)
	ui.DialogFor(a.groupDialogPath, a.groupDialogView)
	ui.DialogFor(a.previewPR, a.prPreviewDialogView)

	// Confirm discard file / all changes.
	ui.DialogFor(a.discardAlert, func(target *discardTarget, panel ui.Element) {
		panel.Style(stDialogPanel, s.Width(400), s.Background(func() s.Color { return a.pal().sheet }))
		title := locales.DiscardTitle(path.Base(target.file.Path))
		msg := locales.DiscardMessage(target.file.Path)
		if target.all {
			title = locales.DiscardAllTitle(strconv.Itoa(target.count))
			msg = locales.DiscardAllMessage()
		}
		ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text(msg).Style(s.FontSize(13), s.LineHeight(1.45), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			ui.Button("").
				Style(stOutlineBtn).
				OnClick(func() { a.discardAlert.Set(nil) }).
				Children(func() { ui.Text(locales.Cancel) })
			ui.ButtonBase().
				Key("confirm-discard").
				Style(stDangerBtn).
				OnClick(func() {
					a.discardAlert.Set(nil)
					a.confirmDiscard(target)
				}).
				Children(func() { ui.Text(locales.Discard) })
		})
	})

	// Confirm delete local branch.
	ui.DialogFor(a.deleteBranchTarget, func(name string, panel ui.Element) {
		panel.Style(stDialogPanel, s.Width(380), s.Background(func() s.Color { return a.pal().sheet }))
		ui.Text(locales.DeleteBranchTitle(name)).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text(locales.DeleteBranchMessage(name)).Style(s.FontSize(13), s.LineHeight(1.45), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			ui.Button("").
				Style(stOutlineBtn).
				OnClick(func() { a.deleteBranchTarget.Set("") }).
				Children(func() { ui.Text(locales.Cancel) })
			ui.ButtonBase().
				Style(stDangerBtn).
				OnClick(func() {
					a.deleteBranchTarget.Set("")
					a.deleteBranch(name)
				}).
				Children(func() { ui.Text(locales.Delete) })
		})
	})

	// Confirm drop stash.
	ui.DialogFor(a.dropStashTarget, func(ref string, panel ui.Element) {
		panel.Style(stDialogPanel, s.Width(380), s.Background(func() s.Color { return a.pal().sheet }))
		ui.Text(locales.DropStashTitle(ref)).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text(locales.DropStashMessage).Style(s.FontSize(13), s.LineHeight(1.45), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			ui.Button("").
				Style(stOutlineBtn).
				OnClick(func() { a.dropStashTarget.Set("") }).
				Children(func() { ui.Text(locales.Cancel) })
			ui.ButtonBase().
				Key("confirm-drop-stash").
				Style(stDangerBtn).
				OnClick(func() {
					a.dropStashTarget.Set("")
					a.dropStashRef(ref)
				}).
				Children(func() { ui.Text(locales.DropStash) })
		})
	})

	// Confirm delete tag.
	ui.DialogFor(a.deleteTagTarget, func(name string, panel ui.Element) {
		panel.Style(stDialogPanel, s.Width(380), s.Background(func() s.Color { return a.pal().sheet }))
		ui.Text(locales.DeleteTagTitle(name)).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text(locales.DeleteTagMessage(name)).Style(s.FontSize(13), s.LineHeight(1.45), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			ui.Button("").
				Style(stOutlineBtn).
				OnClick(func() { a.deleteTagTarget.Set("") }).
				Children(func() { ui.Text(locales.Cancel) })
			ui.ButtonBase().
				Style(stDangerBtn).
				OnClick(func() {
					a.deleteTagTarget.Set("")
					a.deleteTag(name)
				}).
				Children(func() { ui.Text(locales.Delete) })
		})
	})
}

func (a *app) addRepoDialogView(panel ui.Element) {
	panel.Label(locales.AddRepository).Style(
		stDialogPanel,
		s.Width(480),
		s.Background(func() s.Color { return a.pal().sheet }),
	)

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Text(locales.AddRepository).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Spacer()
		ui.Button("").Label(locales.Close).Style(stIconBtn).OnClick(func() { a.addDialogOpen.Set(false) }).Children(func() {
			ui.Icon(icoClose).Style(stIcon14)
		})
	})

	// 3-tab switcher: Clone | Add local | Create new.
	a.pillTabs(a.addDialogTab, []func() string{
		locales.CloneRepository,
		locales.AddLocal,
		locales.CreateRepository,
	}, func(idx int) {
		a.addDialogErr.Set("")
		if idx == addTabClone && a.cloneSubTab.Peek() == 1 && a.ghUser.Peek() != nil && len(a.ghRepos.Peek()) == 0 {
			a.refreshGitHubRepos()
		}
	})

	ui.DynamicOn(a.addDialogTab.Get, func(tab int) {
		switch tab {
		case addTabClone:
			a.cloneTabBody()
		case addTabLocal:
			a.addLocalTabBody()
		case addTabCreate:
			a.createRepoTabBody()
		}
	})

	ui.Show(func() bool { return a.addDialogErr.Get() != "" }, func() {
		ui.Text(a.addDialogErr).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
	})
}

func (a *app) cloneTabBody() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		a.pillTabs(a.cloneSubTab, []func() string{
			locales.CloneURLTab,
			locales.CloneGitHubTab,
		}, func(idx int) {
			if idx == 1 && a.ghUser.Peek() != nil && len(a.ghRepos.Peek()) == 0 {
				a.refreshGitHubRepos()
			}
		})

		ui.Show(
			func() bool { return a.cloneSubTab.Get() == 0 },
			func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
					ui.Text(locales.RepoURL).Style(stFieldLabel)
					ui.TextInput(a.cloneURL).
						Placeholder(locales.RepoURLPlaceholder).
						OnChange(func() {
							base := a.cloneDir.Peek()
							if name := git.RepoNameFromURL(a.cloneURL.Peek()); name != "" && base != "" {
								a.cloneDest.Set(filepath.Join(base, name))
							}
						}).
						Label(locales.RepoURL).
						Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
				})
			},
			func() {
				ui.Show(
					func() bool { return a.ghUser.Get() == nil },
					func() {
						ui.Column().Style(
							s.Width(s.Fill),
							s.Padding(18),
							s.Gap(10),
							stCenter,
							s.Radius(8),
							s.BorderWidth(1),
							s.BorderColor(func() s.Color { return a.pal().hair2 }),
							s.Background(func() s.Color { return a.pal().list }),
						).Children(func() {
							ui.Icon(icoGitHub).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
							ui.Text(locales.ConnectGitHub).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
							ui.Button("").Style(stOutlineBtn, s.Height(28)).OnClick(func() {
								a.addDialogOpen.Set(false)
								a.settingsOpen.Set(true)
							}).Children(func() { ui.Text(locales.OpenSettings) })
						})
					},
					func() {
						filtered := ui.NewMemoFunc(func() []github.Repository {
							list := a.ghRepos.Get()
							q := strings.ToLower(strings.TrimSpace(a.ghRepoFilter.Get()))
							if q == "" {
								return list
							}
							out := make([]github.Repository, 0, len(list))
							for _, r := range list {
								if strings.Contains(strings.ToLower(r.FullName), q) || strings.Contains(strings.ToLower(r.Description), q) {
									out = append(out, r)
								}
							}
							return out
						}, nil)

						ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							ui.SearchField(a.ghRepoFilter).
								Placeholder(locales.FilterGitHubRepos).
								Label(locales.FilterGitHubRepos).
								Style(s.Width(s.Fill), s.Height(28), s.FontSize(12))

							ui.Box().Style(
								s.Width(s.Fill),
								s.Height(168),
								s.Radius(8),
								s.Overflow(s.Clip),
								s.BorderWidth(1),
								s.BorderColor(func() s.Color { return a.pal().hair }),
								s.Background(func() s.Color { return a.pal().list }),
							).Children(func() {
								ui.Show(a.ghReposLoading, func() {
									ui.Row().Style(stFill, stCenter, s.Gap(8)).Children(func() {
										ui.Spinner().Style(stIcon14)
										ui.Text(locales.Loading).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
									})
								}, func() {
									ui.List(filtered, func(r github.Repository) int64 { return r.ID }, func(r github.Repository, lr ui.ListRow) {
										chosen := func() bool { return a.cloneURL.Get() == r.CloneURL }
										ui.Row().Style(
											s.Width(s.Fill),
											s.Height(36),
											s.Padding(0, 10),
											s.Gap(8),
											s.Align(s.Center),
											s.Cursor(s.CursorPointer),
											s.BorderWidth(0, 0, 1, 0),
											s.BorderColor(func() s.Color { return a.pal().hair2 }),
											s.Background(func() s.Color {
												if chosen() {
													return a.pal().selRow
												}
												return s.Transparent
											}),
											s.Hover(s.Background(rowHoverColor)),
										).OnClick(func() {
											a.cloneURL.Set(r.CloneURL)
											if base := a.cloneDir.Peek(); base != "" {
												a.cloneDest.Set(filepath.Join(base, r.Name))
											}
										}).Children(func() {
											if r.Private {
												ui.Icon(icoLock).Style(stIcon12, s.TextColor(s.Palette.TextMuted), s.Shrink(0))
											} else {
												ui.Icon(icoRepo).Style(stIcon12, s.TextColor(s.Palette.TextMuted), s.Shrink(0))
											}
											ui.Text(r.FullName).Style(stGrowRow, s.FontSize(12.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
											if r.Private {
												ui.Text(locales.Private).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
											}
										})
									}).RowHeight(36).Style(stFill)
								})
							})
						})
					},
				)
			},
		)

		a.pathPickerField(locales.LocalPath, a.cloneDest, func(p string) {
			if name := git.RepoNameFromURL(a.cloneURL.Peek()); name != "" {
				a.cloneDest.Set(filepath.Join(p, name))
			} else {
				a.cloneDest.Set(p)
			}
		})

		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			ui.Button("").Style(stOutlineBtn).OnClick(func() { a.addDialogOpen.Set(false) }).Children(func() { ui.Text(locales.Cancel) })
			ui.Button("").
				Style(stPrimaryBtn).
				Disabled(func() bool {
					return a.cloneBusy.Get() || strings.TrimSpace(a.cloneURL.Get()) == "" || strings.TrimSpace(a.cloneDest.Get()) == ""
				}).
				OnClick(a.submitClone).
				Children(func() {
					ui.Show(a.cloneBusy, func() { ui.Spinner().Style(stIcon13) })
					ui.Text(func() string {
						if a.cloneBusy.Get() {
							return locales.Cloning()
						}
						return locales.Clone()
					})
				})
		})
	})
}

func (a *app) addLocalTabBody() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		a.pathPickerField(locales.LocalPath, a.localAddPath, func(p string) {
			a.localAddPath.Set(p)
			a.addDialogErr.Set("")
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			ui.Button("").Style(stOutlineBtn).OnClick(func() { a.addDialogOpen.Set(false) }).Children(func() { ui.Text(locales.Cancel) })
			ui.Button("").
				Key("submit-add-local").
				Style(stPrimaryBtn).
				Disabled(func() bool { return strings.TrimSpace(a.localAddPath.Get()) == "" }).
				OnClick(a.submitAddLocal).
				Children(func() { ui.Text(locales.AddRepository) })
		})
	})
}

func (a *app) createRepoTabBody() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
			ui.Text(locales.RepoName).Style(stFieldLabel)
			ui.TextInput(a.createName).
				Placeholder(locales.RepoNamePlaceholder).
				OnSubmit(a.submitCreateRepo).
				Label(locales.RepoName).
				Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
		})
		a.pathPickerField(locales.ParentFolder, a.createParent, func(p string) {
			a.createParent.Set(p)
		})
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			a.miniCheck(func() int {
				if a.createReadme.Get() {
					return 1
				}
				return 0
			}, locales.InitReadme, func() { a.createReadme.Set(!a.createReadme.Peek()) })
			ui.Text(locales.InitReadme).
				Style(s.FontSize(12.5), s.TextColor(s.Palette.Text), s.Cursor(s.CursorPointer)).
				OnClick(func() { a.createReadme.Set(!a.createReadme.Peek()) })
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			ui.Button("").Style(stOutlineBtn).OnClick(func() { a.addDialogOpen.Set(false) }).Children(func() { ui.Text(locales.Cancel) })
			ui.Button("").
				Key("submit-create-repo").
				Style(stPrimaryBtn).
				Disabled(func() bool {
					return a.cloneBusy.Get() || strings.TrimSpace(a.createName.Get()) == "" || strings.TrimSpace(a.createParent.Get()) == ""
				}).
				OnClick(a.submitCreateRepo).
				Children(func() { ui.Text(locales.Create) })
		})
	})
}

func (a *app) pathPickerField(label func() string, sig *ui.Signal[string], onPick func(string)) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(label).Style(stFieldLabel)
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.TextInput(sig).
				Placeholder(locales.LocalPathPlaceholder).
				Label(label).
				Style(stGrowRow, s.Height(32), s.FontSize(12.5))
			ui.Button("").
				Style(stOutlineBtn, s.Height(32), s.Shrink(0)).
				OnClick(func() { a.browseFolder(sig.Peek(), onPick) }).
				Children(func() { ui.Text(locales.Choose) })
		})
	})
}

func (a *app) newBranchDialogView(panel ui.Element) {
	panel.Label(locales.NewBranchTitle).Style(stDialogPanel, s.Width(390), s.Background(func() s.Color { return a.pal().sheet }))
	submit := func() { a.createBranch(a.newBranchName.Peek(), a.newBranchStart.Peek()) }

	ui.Text(locales.NewBranchTitle).Style(s.FontSize(15.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(locales.BranchName).Style(stFieldLabel)
		ui.TextInput(a.newBranchName).
			Placeholder(locales.BranchNamePlaceholder).
			OnSubmit(submit).
			Label(locales.BranchName).
			Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
	})
	ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
		ui.Button("").Style(stOutlineBtn).OnClick(func() { a.newBranchOpen.Set(false) }).Children(func() { ui.Text(locales.Cancel) })
		ui.Button("").
			Style(stPrimaryBtn).
			Disabled(func() bool { return strings.TrimSpace(a.newBranchName.Get()) == "" || a.busy.Get() }).
			OnClick(submit).
			Children(func() { ui.Text(locales.CreateBranch) })
	})
}

func (a *app) renameBranchDialogView(panel ui.Element) {
	panel.Label(locales.RenameBranchTitle).Style(stDialogPanel, s.Width(390), s.Background(func() s.Color { return a.pal().sheet }))
	submit := func() { a.renameBranch(a.renameBranchOld.Peek(), a.renameBranchNew.Peek()) }

	ui.Text(locales.RenameBranchTitle).Style(s.FontSize(15.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	ui.TextInput(a.renameBranchNew).
		OnSubmit(submit).
		Label(locales.BranchName).
		Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
	ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
		ui.Button("").Style(stOutlineBtn).OnClick(func() { a.renameBranchOpen.Set(false) }).Children(func() { ui.Text(locales.Cancel) })
		ui.Button("").
			Style(stPrimaryBtn).
			Disabled(func() bool { return strings.TrimSpace(a.renameBranchNew.Get()) == "" || a.busy.Get() }).
			OnClick(submit).
			Children(func() { ui.Text(locales.Rename) })
	})
}

func (a *app) createPRDialogView(panel ui.Element) {
	panel.Label(locales.CreatePRTitle).Style(stDialogPanel, s.Width(480), s.Background(func() s.Color { return a.pal().sheet }))

	ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text(locales.CreatePRTitle).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text(func() string {
			return locales.PrCompare(a.status.Get().DisplayBranch(), a.createPRBase.Get())
		}).Style(stMonoSmall, s.TextColor(s.Palette.TextMuted))
	})

	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(locales.PrBase).Style(stFieldLabel)
		ui.TextInput(a.createPRBase).Label(locales.PrBase).Style(s.Width(s.Fill), s.Height(30), s.FontSize(12.5))
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(locales.PrTitle).Style(stFieldLabel)
		ui.TextInput(a.createPRTitle).Placeholder(locales.PrTitlePlaceholder).Label(locales.PrTitle).Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(locales.PrBody).Style(stFieldLabel)
		ui.TextArea(a.createPRBody).Placeholder(locales.PrBodyPlaceholder).Lines(4, 8).Label(locales.PrBody).Style(s.Width(s.Fill), s.MinHeight(90), s.FontSize(12.5))
	})
	ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
		a.miniCheck(func() int {
			if a.createPRDraft.Get() {
				return 1
			}
			return 0
		}, locales.Draft, func() { a.createPRDraft.Set(!a.createPRDraft.Peek()) })
		ui.Text(locales.Draft).
			Style(s.FontSize(12.5), s.TextColor(s.Palette.Text), s.Cursor(s.CursorPointer)).
			OnClick(func() { a.createPRDraft.Set(!a.createPRDraft.Peek()) })
	})

	ui.Show(func() bool { return a.createPRErr.Get() != "" }, func() {
		ui.Text(a.createPRErr).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
	})

	ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
		ui.Button("").Style(stOutlineBtn).OnClick(func() { a.createPROpen.Set(false) }).Children(func() { ui.Text(locales.Cancel) })
		ui.Button("").
			Style(stPrimaryBtn).
			Disabled(func() bool { return a.createPRBusy.Get() || strings.TrimSpace(a.createPRTitle.Get()) == "" }).
			OnClick(a.submitCreatePR).
			Children(func() {
				ui.Show(a.createPRBusy, func() { ui.Spinner().Style(stIcon13) })
				ui.Text(locales.CreatePullRequest)
			})
	})
}

const (
	settingsTabAppearance   = 0
	settingsTabDiffSync     = 1
	settingsTabGitHub       = 2
	settingsTabIntegrations = 3
	settingsTabUpdates      = 4
)

func (a *app) settingsDialogView(panel ui.Element) {
	// Derive active tab so an in-progress OAuth Device Flow automatically shows the GitHub pane.
	activeTab := func() int {
		if a.deviceCode.Get() != nil {
			return settingsTabGitHub
		}
		return a.settingsTab.Get()
	}

	panel.Label(locales.Settings).Style(
		s.Width(740),
		s.MaxWidth(740),
		s.Height(520),
		s.Padding(0),
		s.Radius(14),
		s.Overflow(s.Clip),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color { return a.pal().hair }),
		s.Background(func() s.Color { return a.pal().sheet }),
	)

	navItem := func(idx int, icon *ui.SVG, label func() string, badgeDot func() s.Color) {
		active := func() bool { return activeTab() == idx }
		ui.ButtonBase().
			Key("settings-tab-" + strconv.Itoa(idx)).
			Label(label).
			Style(
				s.Width(s.Fill),
				s.Height(34),
				s.Padding(0, 10),
				s.Radius(8),
				s.Gap(9),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Cursor(s.CursorPointer),
				s.Background(func() s.Color {
					if active() {
						return a.pal().brandSoft
					}
					return s.Transparent
				}),
				s.TextColor(func() s.Color {
					if active() {
						return s.Palette.Text
					}
					return s.Palette.TextMuted
				}),
				s.Hover(s.Background(rowHoverColor)),
				s.Pressed(s.Background(rowPressColor)),
			).
			OnClick(func() { a.settingsTab.Set(idx) }).
			Children(func() {
				ui.Icon(icon).Style(
					stIcon15,
					s.Shrink(0),
					s.TextColor(func() s.Color {
						if active() {
							return a.pal().brand
						}
						return s.Palette.TextMuted
					}),
				)
				ui.Text(label).Style(
					stGrowRow,
					s.FontSize(13),
					s.FontWeight(func() s.Weight {
						if active() {
							return s.Semibold
						}
						return s.Medium
					}),
					s.SingleLine(true),
					s.TextAlign(s.Start),
				)
				if badgeDot != nil {
					ui.Show(func() bool { return badgeDot() != s.Transparent }, func() {
						ui.Box().Style(
							s.Width(6),
							s.Height(6),
							s.Radius(999),
							s.Shrink(0),
							s.Background(badgeDot),
						)
					})
				}
			})
	}

	ui.Row().Style(stFill).Children(func() {
		// Left category rail for Settings navigation.
		ui.Column().Style(
			s.Width(168),
			s.Height(s.Fill),
			s.Shrink(0),
			s.Padding(18, 10, 14, 10),
			s.Gap(4),
			s.Background(func() s.Color { return a.pal().list }),
			s.BorderWidth(0, 1, 0, 0),
			s.BorderColor(func() s.Color { return a.pal().hair }),
		).Children(func() {
			ui.Text(locales.Settings).Style(
				s.FontSize(16),
				s.FontWeight(s.Bold),
				s.LetterSpacing(-0.2),
				s.TextColor(s.Palette.Text),
				s.Padding(0, 10, 12, 10),
			)

			navItem(settingsTabAppearance, icoPalette, locales.Appearance, nil)
			navItem(settingsTabDiffSync, icoSliders, locales.SettingsDiffSync, nil)
			navItem(settingsTabGitHub, icoGitHub, locales.GithubAccount, func() s.Color {
				if a.ghUser.Get() != nil {
					return s.Palette.Success
				}
				return s.Transparent
			})
			navItem(settingsTabIntegrations, icoCode, locales.Integrations, nil)
			navItem(settingsTabUpdates, icoDownload, locales.Updates, func() s.Color {
				if a.updateAvailable.Get() != "" {
					return a.pal().brand
				}
				return s.Transparent
			})

			ui.Spacer()

			ui.Text("Treen " + currentAppVersion()).Style(
				stMonoSmall,
				s.FontSize(11),
				s.TextColor(func() s.Color { return a.pal().faint }),
				s.Padding(0, 10),
			)
		})

		// Right content pane.
		ui.Column().Style(stGrow, s.Height(s.Fill)).Children(func() {
			// Crisp section header + Close button.
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(54),
				s.Shrink(0),
				s.Padding(0, 20, 0, 24),
				s.Align(s.Center),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(func() s.Color { return a.pal().hair2 }),
			).Children(func() {
				ui.Text(func() string {
					switch activeTab() {
					case settingsTabDiffSync:
						return locales.SettingsDiffSync()
					case settingsTabGitHub:
						return locales.GithubAccount()
					case settingsTabIntegrations:
						return locales.Integrations()
					case settingsTabUpdates:
						return locales.Updates()
					default:
						return locales.Appearance()
					}
				}).Style(
					s.FontSize(16),
					s.FontWeight(s.Semibold),
					s.LetterSpacing(-0.2),
					s.TextColor(s.Palette.Text),
				)
				ui.Spacer()
				ui.Button("").
					Key("settings-close").
					Label(locales.Close).
					Tooltip(locales.Close).
					Style(stIconBtn, s.Width(28), s.Height(28)).
					OnClick(func() { a.settingsOpen.Set(false) }).
					Children(func() { ui.Icon(icoClose).Style(stIcon14) })
			})

			// Scrollable body per category.
			ui.ScrollView().Style(stGrow, s.Width(s.Fill), s.Padding(18, 24, 20, 24)).Children(func() {
				ui.DynamicOn(activeTab, func(tab int) {
					switch tab {
					case settingsTabDiffSync:
						a.settingsDiffSyncTab()
					case settingsTabGitHub:
						a.settingsGitHubTab()
					case settingsTabIntegrations:
						a.settingsIntegrationsTab()
					case settingsTabUpdates:
						a.settingsUpdatesTab()
					default:
						a.settingsAppearanceTab()
					}
				})
			})
		})
	})
}

func (a *app) settingsAppearanceTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(18)).Children(func() {
		// Grouped card: Mode + Language.
		a.settingsGroupCard(func() {
			a.settingsCardRow(locales.ColorMode, true, func() {
				a.stringChoice(a.appearance, []choiceOpt{
					{"system", locales.AppearanceSystem},
					{"light", locales.AppearanceLight},
					{"dark", locales.AppearanceDark},
				}, a.setAppearance)
			})
			a.settingsCardRow(locales.Language, false, func() {
				a.stringChoice(a.locale, []choiceOpt{
					{"", locales.LanguageSystem},
					{"zh-Hans", locales.LanguageChinese},
					{"en", locales.LanguageEnglish},
				}, a.setLocale)
			})
		})

		// Theme 2x2 visual picker with crisp 13.5px heading.
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Text(locales.Theme).Style(
				s.FontSize(13.5),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			)
			a.themePickerGrid()
		})
	})
}

func (a *app) settingsDiffSyncTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(18)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Text(locales.Diff).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			a.settingsGroupCard(func() {
				a.settingsCardRow(locales.DefaultLayout, true, func() {
					a.stringChoice(a.diffLayout, []choiceOpt{
						{"unified", locales.Unified},
						{"split", locales.Split},
					}, a.setDiffLayout)
				})
				a.settingsCardRow(locales.WrapLines, false, func() {
					a.toggleSwitch(a.diffWrap.Get, locales.WrapLines, a.toggleDiffWrap)
				})
			})
		})

		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Text(locales.BackgroundSync).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			a.settingsGroupCard(func() {
				a.settingsCardRow(locales.AutoFetchInterval, false, func() {
					a.intChoice(a.autoFetchMinutes, []intChoiceOpt{
						{0, locales.AutoFetchOff},
						{5, locales.AutoFetch5},
						{15, locales.AutoFetch15},
						{30, locales.AutoFetch30},
					}, a.setAutoFetchMinutes)
				})
			})
		})
	})
}

func (a *app) settingsGitHubTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		// Account status card.
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(12, 14),
			s.Gap(8),
			s.Radius(11),
			s.BorderWidth(1),
			s.BorderColor(func() s.Color { return a.pal().hair }),
			s.Background(func() s.Color { return a.pal().list }),
		).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Gap(12),
				s.Align(s.Center),
			).Children(func() {
				ui.Box().Style(
					s.Width(32),
					s.Height(32),
					s.Radius(8),
					stCenter,
					s.Shrink(0),
					s.Background(func() s.Color { return a.pal().pillBg }),
				).Children(func() {
					ui.Icon(icoGitHub).Style(stIcon16, s.TextColor(s.Palette.Text))
				})
				ui.Column().Style(stGrowRow, s.Gap(2)).Children(func() {
					ui.Text(func() string {
						if u := a.ghUser.Get(); u != nil {
							return locales.SignedInAs(u.Login)
						}
						return locales.NotSignedIn()
					}).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
					ui.Show(func() bool { return a.ghUser.Get() != nil }, func() {
						ui.Text(func() string {
							switch a.ghSource.Get() {
							case github.AuthGHCLI:
								return locales.AuthViaGH()
							case github.AuthDevice:
								return locales.AuthViaDevice()
							default:
								return locales.AuthViaToken()
							}
						}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
					})
				})
				ui.Show(
					func() bool { return a.ghUser.Get() != nil },
					func() {
						ui.Button("").Style(stOutlineBtn, s.Height(28)).OnClick(a.signOutGitHub).Children(func() {
							ui.Text(locales.SignOut)
						})
					},
					func() {
						ui.Button("").
							Key("settings-detect-gh").
							Style(stOutlineBtn, s.Height(28)).
							Disabled(func() bool { return a.ghDetectBusy.Get() }).
							OnClick(a.detectGitHubCLI).
							Children(func() {
								ui.Text(func() string {
									if a.ghDetectBusy.Get() {
										return locales.CheckingGH()
									}
									return locales.RecheckGH()
								})
							})
					},
				)
			})
			ui.Show(func() bool { return a.ghDetectErr.Get() != "" }, func() {
				ui.Text(func() string { return a.ghDetectErr.Get() }).Style(
					s.FontSize(12),
					s.LineHeight(1.45),
					s.TextColor(s.Palette.Danger),
				)
			})
		})

		// OAuth Device Flow + PAT grouped card.
		a.settingsGroupCard(func() {
			// OAuth Device Flow.
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(12, 14),
				s.Gap(8),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(func() s.Color { return a.pal().hair2 }),
			).Children(func() {
				ui.Text(locales.OauthClientID).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.TextInput(a.ghClientID).
						Placeholder(locales.OauthClientIDPlaceholder).
						OnChange(a.saveState).
						OnSubmit(a.startDeviceFlow).
						Label(locales.OauthClientID).
						Style(stGrowRow, s.Height(30), s.FontSize(12))
					ui.Button("").
						Key("start-device-flow").
						Style(stOutlineBtn, s.Height(30), s.Shrink(0)).
						Disabled(func() bool { return a.deviceBusy.Get() || strings.TrimSpace(a.ghClientID.Get()) == "" }).
						OnClick(a.startDeviceFlow).
						Children(func() {
							ui.Icon(icoExternal).Style(stIcon12)
							ui.Text(locales.SignInWithBrowser)
						})
				})
				ui.Show(func() bool { return a.deviceCode.Get() != nil }, func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.Padding(12, 14),
						s.Gap(8),
						s.Radius(8),
						s.BorderWidth(1),
						s.BorderColor(func() s.Color { return a.pal().hair }),
						s.Background(func() s.Color { return a.pal().sheet }),
					).Children(func() {
						ui.Text(locales.DeviceCodePrompt).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
							ui.Text(func() string {
								if dc := a.deviceCode.Get(); dc != nil {
									return dc.UserCode
								}
								return ""
							}).Style(
								s.Font(monoFont),
								s.FontSize(18),
								s.FontWeight(s.Bold),
								s.LetterSpacing(1.5),
								s.TextColor(s.Palette.Text),
							)
							ui.Spacer()
							ui.Button("").Style(stOutlineBtn, s.Height(26), s.FontSize(11.5)).OnClick(func() {
								if dc := a.deviceCode.Peek(); dc != nil {
									a.copyText(dc.UserCode)
								}
							}).Children(func() {
								ui.Icon(icoCopy).Style(stIcon12)
								ui.Text(locales.CopyCode)
							})
							ui.Button("").Style(stPrimaryBtn, s.Height(26), s.FontSize(11.5)).OnClick(func() {
								if dc := a.deviceCode.Peek(); dc != nil {
									a.openURL(dc.VerificationURI)
								}
							}).Children(func() {
								ui.Text(locales.OpenGitHubDevice)
							})
						})
						ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Spinner().Style(s.Width(12), s.Height(12))
							ui.Text(locales.WaitingForAuth).Style(stGrowRow, s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
							ui.Button("").Style(stGhostBtn, s.Height(22), s.FontSize(11)).OnClick(a.cancelDeviceFlow).Children(func() {
								ui.Text(locales.Cancel)
							})
						})
					})
				})
				ui.Show(func() bool { return a.deviceErr.Get() != "" }, func() {
					ui.Text(a.deviceErr).Style(s.FontSize(11.5), s.TextColor(s.Palette.Danger))
				})
			})

			// Personal Access Token.
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(8)).Children(func() {
				ui.Text(locales.PersonalAccessToken).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.TextInput(a.patDraft).
						Password(true).
						Placeholder(locales.PatPlaceholder).
						OnSubmit(a.saveGitHubToken).
						Label(locales.PersonalAccessToken).
						Style(stGrowRow, s.Height(30), s.FontSize(12))
					ui.Button("").
						Style(stPrimaryBtn, s.Height(30), s.Shrink(0)).
						Disabled(func() bool { return a.patBusy.Get() || strings.TrimSpace(a.patDraft.Get()) == "" }).
						OnClick(a.saveGitHubToken).
						Children(func() {
							ui.Show(a.patBusy, func() { ui.Spinner().Style(stIcon12) })
							ui.Text(locales.SaveToken)
						})
				})
				ui.Show(func() bool { return a.patErr.Get() != "" }, func() {
					ui.Text(a.patErr).Style(s.FontSize(11.5), s.TextColor(s.Palette.Danger))
				})
			})
		})
	})
}

func (a *app) settingsIntegrationsTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		a.settingsGroupCard(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(12, 14),
				s.Gap(6),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(func() s.Color { return a.pal().hair2 }),
			).Children(func() {
				ui.Text(locales.ExternalEditor).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
				ui.TextInput(a.editorCmd).
					Placeholder(locales.ExternalEditorPlaceholder).
					Label(locales.ExternalEditor).
					OnChange(a.saveState).
					Style(s.Width(s.Fill), s.Height(31), s.FontSize(12.5))
			})
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(12, 14),
				s.Gap(6),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(func() s.Color { return a.pal().hair2 }),
			).Children(func() {
				ui.Text(locales.ExternalTerminal).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
				ui.TextInput(a.terminalCmd).
					Placeholder(locales.ExternalTerminalPlaceholder).
					Label(locales.ExternalTerminal).
					OnChange(a.saveState).
					Style(s.Width(s.Fill), s.Height(31), s.FontSize(12.5))
			})
			ui.Box().Style(s.Width(s.Fill), s.Padding(12, 14)).Children(func() {
				a.pathPickerField(locales.DefaultCloneDir, a.cloneDir, func(p string) {
					a.cloneDir.Set(p)
					a.saveState()
				})
			})
		})
	})
}

func (a *app) settingsUpdatesTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		// Version status + manual Check for Updates card.
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(14, 16),
			s.Gap(12),
			s.Align(s.Center),
			s.Radius(11),
			s.BorderWidth(1),
			s.BorderColor(func() s.Color { return a.pal().hair }),
			s.Background(func() s.Color { return a.pal().list }),
		).Children(func() {
			ui.Box().Style(
				s.Width(34),
				s.Height(34),
				s.Radius(9),
				stCenter,
				s.Shrink(0),
				s.Background(func() s.Color {
					if a.updateAvailable.Get() != "" {
						return a.pal().brandSoft
					}
					return a.pal().pillBg
				}),
			).Children(func() {
				ui.Icon(icoDownload).Style(stIcon16, s.TextColor(func() s.Color {
					if a.updateAvailable.Get() != "" {
						return a.pal().brand
					}
					return s.Palette.Text
				}))
			})

			ui.Column().Style(stGrowRow, s.Gap(2)).Children(func() {
				ui.Text(func() string {
					if v := a.updateAvailable.Get(); v != "" {
						return locales.UpdateAvailableVersion(v)
					}
					v := currentAppVersion()
					if !strings.HasPrefix(v, "v") && v != "dev" {
						v = "v" + v
					}
					return locales.CurrentVersion(v)
				}).Style(
					s.FontSize(13.5),
					s.FontWeight(s.Semibold),
					s.TextColor(func() s.Color {
						if a.updateAvailable.Get() != "" {
							return a.pal().brand
						}
						return s.Palette.Text
					}),
				)
				ui.Text(func() string {
					if ts := a.updateLastCheck.Get(); !ts.IsZero() {
						return locales.LastCheckedAt(formatRelativeTime(ts))
					}
					return locales.NeverChecked()
				}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
			})

			ui.Button("").
				Key("check-updates-button").
				Label(locales.CheckForUpdatesNow).
				Style(stPrimaryBtn, s.Height(30), s.Padding(0, 12), s.Shrink(0)).
				OnClick(a.checkForUpdates).
				Children(func() {
					ui.Icon(icoRefresh).Style(stIcon12)
					ui.Text(locales.CheckForUpdatesNow).Style(s.FontSize(12), s.FontWeight(s.Medium))
				})
		})

		// Automatic check & automatic download toggles.
		a.settingsGroupCard(func() {
			a.settingsCardRow(locales.AutoCheckUpdates, true, func() {
				a.toggleSwitch(a.updateAutoCheck.Get, locales.AutoCheckUpdates, func() {
					a.setUpdateAutoCheck(!a.updateAutoCheck.Peek())
				})
			})
			a.settingsCardRow(locales.AutoDownloadUpdates, false, func() {
				a.toggleSwitch(a.updateAutoDownload.Get, locales.AutoDownloadUpdates, func() {
					a.setUpdateAutoDownload(!a.updateAutoDownload.Peek())
				})
			})
		})

		ui.Text(locales.UpdatesNote).Style(
			s.FontSize(11.5),
			s.LineHeight(1.5),
			s.TextColor(s.Palette.TextMuted),
			s.Padding(0, 2),
		)
	})
}

func (a *app) settingsGroupCard(body func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(11),
		s.Overflow(s.Clip),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color { return a.pal().hair }),
		s.Background(func() s.Color { return a.pal().list }),
	).Children(body)
}

func (a *app) settingsCardRow(label func() string, divider bool, control func()) {
	borderAttr := s.BorderWidth(0)
	if divider {
		borderAttr = s.BorderWidth(0, 0, 1, 0)
	}
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinHeight(46),
		s.Padding(10, 14),
		s.Gap(12),
		s.Align(s.Center),
		borderAttr,
		s.BorderColor(func() s.Color { return a.pal().hair2 }),
	).Children(func() {
		ui.Text(label).Style(stGrowRow, s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
		control()
	})
}

func (a *app) toggleSwitch(on func() bool, label func() string, onToggle func()) {
	ui.ButtonBase().
		Role(ui.RoleSwitch).
		Checked(on).
		Label(label).
		Style(
			s.Width(36),
			s.Height(20),
			s.Padding(3),
			s.Radius(999),
			s.Shrink(0),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Justify(func() s.Alignment {
				if on() {
					return s.End
				}
				return s.Start
			}),
			s.BorderWidth(func() float32 {
				if on() {
					return 0
				}
				return 1
			}),
			s.BorderColor(func() s.Color { return a.pal().hair }),
			s.Background(func() s.Color {
				if on() {
					return a.pal().brand
				}
				return a.pal().pillBg
			}),
			s.Hover(s.Opacity(0.88)),
			s.Pressed(s.Opacity(0.76)),
		).
		OnClick(onToggle).
		Children(func() {
			ui.Box().Style(
				s.Width(14),
				s.Height(14),
				s.Radius(999),
				s.Background(func() s.Color {
					if on() {
						return a.pal().brandText
					}
					return s.Palette.Surface
				}),
				s.Shadow(func() []s.BoxShadow { return a.pal().pillShadow() }),
			)
		})
}

type themeOption struct {
	id    string
	title func() string
	desc  func() string
}

func (a *app) themePickerGrid() {
	opts := []themeOption{
		{themeFrost, locales.ThemeFrost, locales.ThemeFrostDesc},
		{themeInk, locales.ThemeInk, locales.ThemeInkDesc},
		{themeGraphite, locales.ThemeGraphite, locales.ThemeGraphiteDesc},
		{themeGrove, locales.ThemeGrove, locales.ThemeGroveDesc},
	}

	renderCard := func(o themeOption) {
		active := func() bool { return a.themeName.Get() == o.id }
		previewPal := func() palette { return paletteFor(o.id, a.isDark()) }

		ui.ButtonBase().
			Key("theme-" + o.id).
			Label(o.title).
			Style(
				stGrowRow,
				s.Padding(9, 10),
				s.Radius(9),
				s.Gap(10),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Cursor(s.CursorPointer),
				s.BorderWidth(func() float32 {
					if active() {
						return 1.5
					}
					return 1
				}),
				s.BorderColor(func() s.Color {
					if active() {
						return a.pal().brand
					}
					return a.pal().hair
				}),
				s.Background(func() s.Color {
					if active() {
						return a.pal().brandSoft
					}
					return a.pal().list
				}),
				s.Hover(s.Opacity(0.90)),
				s.Pressed(s.Opacity(0.80)),
			).
			OnClick(func() { a.setThemeName(o.id) }).
			Children(func() {
				// Live miniature window swatch (adapts to Light / Dark in real time).
				ui.Row().Style(
					s.Width(38),
					s.Height(26),
					s.Radius(5),
					s.Overflow(s.Clip),
					s.Shrink(0),
					s.BorderWidth(1),
					s.BorderColor(func() s.Color { return previewPal().hair }),
					s.Background(func() s.Color { return previewPal().swatch1 }),
					s.Padding(func() s.Edges {
						if previewPal().floatingIsland || previewPal().twinCards {
							return s.Edges{Top: 2.5, Right: 2.5, Bottom: 2.5, Left: 0}
						}
						return s.Edges{}
					}),
				).Children(func() {
					// Left mini sidebar rail
					ui.Column().Style(
						s.Width(11),
						s.Height(s.Fill),
						s.Padding(4, 2.5),
						s.Gap(2),
						s.Align(s.Center),
					).Children(func() {
						ui.Box().Style(s.Width(6), s.Height(2), s.Radius(1), s.Background(func() s.Color { return previewPal().swatch3 }))
						ui.Box().Style(s.Width(6), s.Height(1.5), s.Radius(1), s.Background(func() s.Color { return previewPal().faint }))
					})
					// Right mini workspace card (or twin cards for Grove)
					ui.Row().Style(stGrow, s.Height(s.Fill), s.Gap(func() float32 {
						if previewPal().twinCards {
							return 2
						}
						return 0
					})).Children(func() {
						if o.id == themeGrove {
							ui.Box().Style(
								s.Width(9),
								s.Height(s.Fill),
								s.Radius(2.5),
								s.Background(func() s.Color { return previewPal().swatch2 }),
							)
							ui.Box().Style(
								stGrow,
								s.Height(s.Fill),
								s.Radius(2.5),
								s.Background(func() s.Color { return previewPal().swatch2 }),
							)
						} else {
							ui.Column().Style(
								stFill,
								s.Radius(func() float32 {
									if previewPal().floatingIsland {
										return 3
									}
									return 0
								}),
								s.Background(func() s.Color { return previewPal().swatch2 }),
								s.Padding(4, 4),
								s.Gap(2.5),
							).Children(func() {
								ui.Box().Style(s.Width(12), s.Height(2), s.Radius(1), s.Background(func() s.Color { return previewPal().swatch3 }))
								ui.Box().Style(s.Width(16), s.Height(1.5), s.Radius(1), s.Background(func() s.Color { return previewPal().faint }))
							})
						}
					})
				})

				// Theme title & 1-line subtitle.
				ui.Column().Style(stGrowRow, s.Gap(1.5), s.Align(s.Start)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Text(o.title).Style(
							stGrowRow,
							s.FontSize(12.5),
							s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Text),
							s.SingleLine(true),
							s.TextAlign(s.Start),
						)
						ui.Show(active, func() {
							ui.Box().Style(
								s.Width(14),
								s.Height(14),
								s.Radius(999),
								stCenter,
								s.Shrink(0),
								s.Background(func() s.Color { return a.pal().brand }),
								s.TextColor(func() s.Color { return a.pal().brandText }),
							).Children(func() {
								ui.Icon(icoCheck).Style(s.Width(8.5), s.Height(8.5))
							})
						})
					})
					ui.Text(o.desc).Style(
						s.Width(s.Fill),
						s.FontSize(11),
						s.TextColor(s.Palette.TextMuted),
						s.SingleLine(true),
						s.TextAlign(s.Start),
					)
				})
			})
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			renderCard(opts[0])
			renderCard(opts[1])
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			renderCard(opts[2])
			renderCard(opts[3])
		})
	})
}

type choiceOpt struct {
	value string
	label func() string
}

func (a *app) stringChoice(sig *ui.Signal[string], opts []choiceOpt, onPick func(string)) {
	ui.Row().Style(
		s.Padding(2),
		s.Radius(8),
		s.Gap(2),
		s.Background(func() s.Color { return a.pal().pillBg }),
	).Children(func() {
		for _, opt := range opts {
			o := opt
			active := func() bool { return sig.Get() == o.value }
			ui.ButtonBase().
				Key("choice-" + o.value).
				Label(o.label).
				Style(
					s.Height(25),
					s.Padding(0, 10),
					s.Radius(6),
					s.BorderWidth(0),
					stCenter,
					s.Cursor(s.CursorPointer),
					s.Background(func() s.Color {
						if active() {
							return a.pal().pillActive
						}
						return s.Transparent
					}),
					s.Shadow(func() []s.BoxShadow {
						if !active() {
							return nil
						}
						return a.pal().pillShadow()
					}),
					s.TextColor(func() s.Color {
						if active() {
							return s.Palette.Text
						}
						return s.Palette.TextMuted
					}),
					s.Hover(s.Opacity(0.86)),
					s.Pressed(s.Opacity(0.74)),
				).
				OnClick(func() { onPick(o.value) }).
				Children(func() {
					ui.Text(o.label).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.NoWrap(true))
				})
		}
	})
}

func (a *app) pillTabs(sig *ui.Signal[int], labels []func() string, onPick func(int)) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(3),
		s.Radius(8),
		s.Gap(2),
		s.Background(func() s.Color { return a.pal().pillBg }),
	).Children(func() {
		for i, lbl := range labels {
			idx := i
			l := lbl
			active := func() bool { return sig.Get() == idx }
			ui.ButtonBase().
				Label(l).
				Style(
					stGrowRow,
					s.Height(27),
					s.Radius(6),
					s.BorderWidth(0),
					stCenter,
					s.Cursor(s.CursorPointer),
					s.Background(func() s.Color {
						if active() {
							return a.pal().pillActive
						}
						return s.Transparent
					}),
					s.Shadow(func() []s.BoxShadow {
						if !active() {
							return nil
						}
						return a.pal().pillShadow()
					}),
					s.TextColor(func() s.Color {
						if active() {
							return s.Palette.Text
						}
						return s.Palette.TextMuted
					}),
					s.Hover(s.Opacity(0.86)),
					s.Pressed(s.Opacity(0.74)),
				).
				OnClick(func() {
					sig.Set(idx)
					if onPick != nil {
						onPick(idx)
					}
				}).
				Children(func() {
					ui.Text(l).Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
				})
		}
	})
}
