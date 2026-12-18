package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/treen/internal/git"
	"github.com/cuikaipeng/treen/internal/github"
	"github.com/cuikaipeng/treen/locales"
)

func (a *app) branchPopoverView(panel ui.Element) {
	panel.Label(locales.Branches).Style(
		s.Width(392),
		s.MinHeight(240),
		s.MaxHeight(460),
		s.Padding(0),
		s.Radius(12),
		s.Overflow(s.Clip),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color { return a.pal().hair }),
		s.Background(func() s.Color { return a.pal().sheet }),
	)

	// Segmented header: Branches | Tags | Pull Requests.
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(10, 10, 8, 10),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(func() s.Color { return a.pal().hair2 }),
	).Children(func() {
		a.pillTabs(a.branchPopTab, []func() string{
			locales.Branches,
			locales.Tags,
			locales.PullRequests,
		}, func(idx int) {
			switch idx {
			case 0:
				a.refreshBranches()
			case 1:
				a.refreshTags()
			case 2:
				a.refreshPullRequests()
			}
		})
	})

	ui.DynamicOn(a.branchPopTab.Get, func(tab int) {
		switch tab {
		case 0:
			a.branchesTabView()
		case 1:
			a.tagsTabView()
		default:
			a.prsTabView()
		}
	})
}

func (a *app) branchesTabView() {
	filtered := ui.NewMemoFunc(func() []git.Branch {
		list := a.branches.Get()
		q := strings.ToLower(strings.TrimSpace(a.branchFilter.Get()))
		if q == "" {
			return list
		}
		out := make([]git.Branch, 0, len(list))
		for _, b := range list {
			if strings.Contains(strings.ToLower(b.Name), q) {
				out = append(out, b)
			}
		}
		return out
	}, nil)

	ui.Column().Style(stGrow, s.Width(s.Fill)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(8, 10),
			s.Gap(8),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(func() s.Color { return a.pal().hair2 }),
		).Children(func() {
			ui.SearchField(a.branchFilter).
				Placeholder(locales.FilterBranches).
				Label(locales.FilterBranches).
				Style(stGrowRow, s.Height(28), s.FontSize(12), s.Radius(7))
			ui.Button("").
				Style(stPrimaryBtn, s.Height(28), s.Padding(0, 10), s.FontSize(11.5), s.Shrink(0)).
				OnClick(func() { a.openNewBranchDialog("") }).
				Children(func() {
					ui.Icon(icoPlus).Style(stIcon12)
					ui.Text(locales.NewBranch)
				})
		})

		ui.Show(
			func() bool { return len(filtered.Get()) == 0 },
			func() {
				ui.Column().Style(stGrow, s.Width(s.Fill), stCenter, s.Padding(20)).Children(func() {
					ui.Text(func() string {
						if a.branchesLoading.Get() {
							return locales.Loading()
						}
						return locales.NoMatchingBranches()
					}).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
				})
			},
			func() {
				ui.List(filtered, func(b git.Branch) string { return b.Name }, func(b git.Branch, r ui.ListRow) {
					row := ui.Row().Style(
						s.Width(s.Fill),
						s.Height(40),
						s.Padding(0, 12),
						s.Gap(8),
						s.Align(s.Center),
						s.Cursor(s.CursorPointer),
						s.BorderWidth(0, 0, 1, 0),
						s.BorderColor(func() s.Color { return a.pal().hair2 }),
						s.Hover(s.Background(rowHoverColor)),
					).OnClick(func() { a.checkoutBranch(b) })

					row.ContextMenu(func(m *ui.Menu) {
						if !b.IsCurrent {
							m.Item(locales.Checkout()).OnClick(func() { a.checkoutBranch(b) })
							m.Item(locales.CompareBranch(b.Name)).OnClick(func() { a.startCompare(b.Name) })
							if cur := a.status.Peek().Branch; cur != "" {
								m.Separator()
								m.Item(locales.MergeIntoCurrent(cur)).OnClick(func() { a.mergeBranch(b.Name) })
								m.Item(locales.RebaseOnto(cur, b.Name)).OnClick(func() { a.rebaseBranch(b.Name) })
							}
						}
						if !b.IsRemote {
							m.Separator()
							m.Item(locales.RenameBranch()).OnClick(func() { a.openRenameBranchDialog(b.Name) })
							if !b.IsCurrent {
								m.Item(locales.DeleteBranch()).OnClick(func() { a.deleteBranchTarget.Set(b.Name) })
							}
						}
					})

					row.Children(func() {
						if b.IsCurrent {
							ui.Icon(icoCheck).Style(stIcon13, s.TextColor(func() s.Color { return a.pal().brand }), s.Shrink(0))
						} else {
							ui.Icon(icoBranch).Style(stIcon13, s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						}
						ui.Text(b.Name).Style(
							stGrowRow,
							s.FontSize(12.5),
							s.SingleLine(true),
							s.FontWeight(func() s.Weight {
								if b.IsCurrent {
									return s.Semibold
								}
								return s.Regular
							}),
							s.TextColor(s.Palette.Text),
						)
						if b.IsDefault {
							ui.Text(locales.DefaultBranch).Style(
								s.FontSize(10),
								s.FontWeight(s.Medium),
								s.Padding(1, 5),
								s.Radius(4),
								s.Background(func() s.Color { return a.pal().pillBg }),
								s.TextColor(s.Palette.TextMuted),
							)
						} else if b.IsRemote {
							ui.Text(locales.RemoteBranches).Style(
								s.FontSize(10),
								s.Padding(1, 5),
								s.Radius(4),
								s.Background(func() s.Color { return a.pal().pillBg }),
								s.TextColor(func() s.Color { return a.pal().faint }),
							)
						}
						if !b.LastCommit.IsZero() {
							ui.Text(func() string { return formatRelativeTime(b.LastCommit) }).Style(
								s.FontSize(10.5),
								s.TextColor(func() s.Color { return a.pal().faint }),
								s.Shrink(0),
							)
						}
					})
				}).RowHeight(40).RowLabel(func(b git.Branch) string { return b.Name }).Style(stGrow, s.Width(s.Fill))
			},
		)
	})
}

func (a *app) tagsTabView() {
	filtered := ui.NewMemoFunc(func() []git.Tag {
		list := a.tags.Get()
		q := strings.ToLower(strings.TrimSpace(a.tagFilter.Get()))
		if q == "" {
			return list
		}
		out := make([]git.Tag, 0, len(list))
		for _, t := range list {
			if strings.Contains(strings.ToLower(t.Name), q) || strings.Contains(strings.ToLower(t.Message), q) {
				out = append(out, t)
			}
		}
		return out
	}, nil)

	ui.Column().Style(stGrow, s.Width(s.Fill)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(8, 10),
			s.Gap(8),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(func() s.Color { return a.pal().hair2 }),
		).Children(func() {
			ui.SearchField(a.tagFilter).
				Placeholder(locales.FilterTags).
				Label(locales.FilterTags).
				Style(stGrowRow, s.Height(28), s.FontSize(12), s.Radius(7))
			ui.Button("").
				Key("new-tag-btn").
				Style(stPrimaryBtn, s.Height(28), s.Padding(0, 10), s.FontSize(11.5), s.Shrink(0)).
				OnClick(func() { a.openNewTagDialog("HEAD") }).
				Children(func() {
					ui.Icon(icoPlus).Style(stIcon12)
					ui.Text(locales.NewTag)
				})
		})

		ui.Show(
			func() bool { return len(filtered.Get()) == 0 },
			func() {
				ui.Column().Style(stGrow, s.Width(s.Fill), stCenter, s.Padding(24), s.Gap(6)).Children(func() {
					ui.Icon(icoTag).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
					ui.Text(func() string {
						if a.tagsLoading.Get() {
							return locales.Loading()
						}
						return locales.NoTags()
					}).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
				})
			},
			func() {
				ui.List(filtered, func(t git.Tag) string { return t.Name }, func(t git.Tag, r ui.ListRow) {
					row := ui.Row().Style(
						s.Width(s.Fill),
						s.Height(40),
						s.Padding(0, 12),
						s.Gap(8),
						s.Align(s.Center),
						s.Cursor(s.CursorPointer),
						s.BorderWidth(0, 0, 1, 0),
						s.BorderColor(func() s.Color { return a.pal().hair2 }),
						s.Hover(s.Background(rowHoverColor)),
					).OnClick(func() { a.checkoutRef(t.Name) })

					row.ContextMenu(func(m *ui.Menu) {
						m.Item(locales.Checkout()).OnClick(func() { a.checkoutRef(t.Name) })
						if a.status.Peek().HasRemote {
							m.Item(locales.PushTag()).OnClick(func() { a.pushTag(t.Name) })
						}
						m.Item(locales.CopyTagName()).OnClick(func() { a.copyText(t.Name) })
						m.Separator()
						m.Item(locales.DeleteTag()).OnClick(func() { a.deleteTagTarget.Set(t.Name) })
					})

					row.Children(func() {
						ui.Icon(icoTag).Style(stIcon13, s.TextColor(s.Palette.Success), s.Shrink(0))
						ui.Text(t.Name).Style(stGrowRow, s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true))
						ui.Text(t.ShortHash).Style(stMonoSmall, s.FontSize(10.5), s.TextColor(func() s.Color { return a.pal().faint }), s.Shrink(0))
						if !t.Date.IsZero() {
							ui.Text(func() string { return formatRelativeTime(t.Date) }).Style(
								s.FontSize(10.5),
								s.TextColor(func() s.Color { return a.pal().faint }),
								s.Shrink(0),
							)
						}
					})
				}).RowHeight(40).RowLabel(func(t git.Tag) string { return t.Name }).Style(stGrow, s.Width(s.Fill))
			},
		)
	})
}

func (a *app) prsTabView() {
	filtered := ui.NewMemoFunc(func() []github.PullRequest {
		list := a.prs.Get()
		q := strings.ToLower(strings.TrimSpace(a.prFilter.Get()))
		if q == "" {
			return list
		}
		out := make([]github.PullRequest, 0, len(list))
		for _, pr := range list {
			if strings.Contains(strings.ToLower(pr.Title), q) ||
				strings.Contains(strings.ToLower(pr.User.Login), q) ||
				strings.Contains(fmt.Sprintf("#%d", pr.Number), q) {
				out = append(out, pr)
			}
		}
		return out
	}, nil)

	ui.Column().Style(stGrow, s.Width(s.Fill)).Children(func() {
		ui.Show(
			func() bool { return a.status.Get().GitHubOwner == "" },
			func() {
				ui.Column().Style(stGrow, s.Width(s.Fill), stCenter, s.Padding(24), s.Gap(6)).Children(func() {
					ui.Icon(icoGitHub).Style(s.Width(24), s.Height(24), s.TextColor(s.Palette.TextMuted))
					ui.Text(locales.NoGitHubRemote).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
					ui.Text(locales.NoGitHubRemoteHint).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
				})
			},
			func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(8, 10),
					s.Gap(8),
					s.Align(s.Center),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(func() s.Color { return a.pal().hair2 }),
				).Children(func() {
					ui.SearchField(a.prFilter).
						Placeholder(locales.FilterPRs).
						Label(locales.FilterPRs).
						Style(stGrowRow, s.Height(28), s.FontSize(12), s.Radius(7))
					ui.Button("").
						Label(locales.Refresh).
						Tooltip(locales.Refresh).
						Style(stIconBtn, s.Width(28), s.Height(28)).
						OnClick(a.refreshPullRequests).
						Children(func() { ui.Icon(icoRefresh).Style(stIcon13) })
				})

				ui.Show(
					func() bool { return a.prsLoading.Get() },
					func() {
						ui.Row().Style(stGrow, s.Width(s.Fill), stCenter, s.Gap(8)).Children(func() {
							ui.Spinner().Style(stIcon15)
							ui.Text(locales.Loading).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
						})
					},
					func() {
						ui.Show(
							func() bool { return a.prsErr.Get() != "" },
							func() {
								ui.Column().Style(stGrow, s.Width(s.Fill), stCenter, s.Padding(20), s.Gap(10)).Children(func() {
									ui.Text(a.prsErr).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.TextAlign(s.Center))
									ui.Button("").
										Style(stOutlineBtn, s.Height(28)).
										OnClick(func() {
											a.branchPopOpen.Set(false)
											a.settingsOpen.Set(true)
										}).
										Children(func() { ui.Text(locales.OpenSettings) })
								})
							},
							func() {
								ui.Show(
									func() bool { return len(filtered.Get()) == 0 },
									func() {
										ui.Column().Style(stGrow, s.Width(s.Fill), stCenter, s.Padding(24), s.Gap(6)).Children(func() {
											ui.Icon(icoPR).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.TextMuted))
											ui.Text(locales.NoOpenPRs).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
											ui.Text(locales.NoOpenPRsHint).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
										})
									},
									func() {
										ui.List(filtered, func(pr github.PullRequest) int { return pr.Number }, func(pr github.PullRequest, r ui.ListRow) {
											row := ui.Column().Style(
												s.Width(s.Fill),
												s.Height(56),
												s.Padding(8, 12),
												s.Gap(3),
												s.Justify(s.Center),
												s.Cursor(s.CursorPointer),
												s.BorderWidth(0, 0, 1, 0),
												s.BorderColor(func() s.Color { return a.pal().hair2 }),
												s.Hover(s.Background(rowHoverColor)),
											).OnClick(func() { a.openPRPreview(pr) })

											row.ContextMenu(func(m *ui.Menu) {
												m.Item(locales.PrPreview()).OnClick(func() { a.openPRPreview(pr) })
												m.Item(locales.Checkout()).OnClick(func() { a.checkoutPR(pr) })
												if pr.HTMLURL != "" {
													m.Item(locales.OpenInBrowser()).OnClick(func() { a.openURL(pr.HTMLURL) })
												}
											})

											prNum := pr.Number
											row.Children(func() {
												ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
													col := s.Palette.Success
													if pr.Draft {
														col = s.Palette.TextMuted
													}
													ui.Icon(icoPR).Style(stIcon13, s.TextColor(col), s.Shrink(0))
													ui.Text(pr.Title).Style(stGrowRow, s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true))
													a.checkDotView(func() *github.CheckSummary { return a.prChecks.Get()[prNum] })
													if pr.Draft {
														ui.Text(locales.Draft).Style(
															s.FontSize(10),
															s.Padding(1, 5),
															s.Radius(4),
															s.Background(func() s.Color { return a.pal().pillBg }),
															s.TextColor(s.Palette.TextMuted),
														)
													}
												})
												ui.Row().Style(s.Width(s.Fill), s.Padding(0, 0, 0, 19), s.Gap(5), s.Align(s.Center)).Children(func() {
													ui.Text(fmt.Sprintf("#%d · %s · %s", pr.Number, pr.User.Login, formatRelativeTime(pr.UpdatedAt))).Style(
														stGrowRow,
														s.FontSize(11),
														s.TextColor(s.Palette.TextMuted),
														s.SingleLine(true),
													)
												})
											})
										}).RowHeight(56).RowLabel(func(pr github.PullRequest) string { return pr.Title }).Style(stGrow, s.Width(s.Fill))
									},
								)
							},
						)
					},
				)

				// Footer button to open Create PR dialog.
				ui.Box().Style(
					s.Width(s.Fill),
					s.Padding(8, 10),
					s.BorderWidth(1, 0, 0, 0),
					s.BorderColor(func() s.Color { return a.pal().hair2 }),
				).Children(func() {
					ui.Button("").
						Style(stOutlineBtn, s.Width(s.Fill), s.Height(30)).
						OnClick(a.openCreatePR).
						Children(func() {
							ui.Icon(icoPR).Style(stIcon13)
							ui.Text(locales.CreatePullRequest)
						})
				})
			},
		)
	})
}
