package main

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/treen/internal/git"
	"github.com/cuikaipeng/treen/internal/github"
	"github.com/cuikaipeng/treen/locales"
)

var stHoverActions = s.Of(
	s.Opacity(0),
	s.GroupHover(s.Opacity(1)),
	s.GroupFocusWithin(s.Opacity(1)),
)

func (a *app) historyPaneView() {
	visible := ui.NewMemoFunc(a.visibleCommits, nil)
	comparing := func() bool { return a.compareBranch.Get() != "" }

	ui.Column().Style(stGrow, s.Width(s.Fill)).Children(func() {
		// Search commits + Compare trigger.
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(8, 10),
			s.Gap(6),
			s.Shrink(0),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(func() s.Color { return a.pal().hair2 }),
		).Children(func() {
			ui.SearchField(a.commitFilter).
				Placeholder(locales.FilterCommits).
				OnChange(func() {
					if a.compareBranch.Peek() != "" {
						a.compareBranch.Set("")
					}
					a.selectedCommits.Set(map[string]bool{})
					a.refreshHistory()
				}).
				OnSubmit(a.refreshHistory).
				Label(locales.FilterCommits).
				Style(
					stGrowRow,
					s.Height(28),
					s.FontSize(12),
					s.Radius(7),
					s.Background(func() s.Color { return a.pal().sheet }),
				)

			var cmpBtn ui.Element
			ui.Button("").
				Ref(&cmpBtn).
				Key("compare-button").
				Label(locales.Compare).
				Tooltip(locales.SelectBranchToCompare).
				Style(
					stOutlineBtn,
					s.Height(28),
					s.Padding(0, 8),
					s.Gap(4),
					s.Shrink(0),
					s.When(comparing, s.Background(ghostHoverColor), s.BorderColor(s.Palette.BorderStrong)),
				).
				OnClick(func() {
					open := !a.comparePopOpen.Peek()
					a.comparePopOpen.Set(open)
					if open {
						a.compareFilter.Set("")
						a.refreshBranches()
					}
				}).
				Children(func() {
					ui.Icon(icoCompare).Style(stIcon12, s.TextColor(s.Palette.TextMuted))
					ui.Text(locales.Compare).Style(s.FontSize(11.5), s.FontWeight(s.Medium))
				})

			ui.Popover(cmpBtn, a.comparePopOpen, a.comparePopoverView, ui.Placement{
				Side:   ui.SideBottom,
				Align:  s.End,
				Offset: 6,
			})
		})

		// Active branch compare bar (Behind / Ahead toggle).
		ui.Show(comparing, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Shrink(0),
				s.Padding(8, 10),
				s.Gap(7),
				s.Background(func() s.Color { return a.pal().card }),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(func() s.Color { return a.pal().hair }),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(icoCompare).Style(stIcon12, s.TextColor(s.Palette.Focus), s.Shrink(0))
					ui.Text(func() string {
						return locales.CompareWith(a.compareBranch.Get())
					}).Style(stGrowRow, s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
					ui.Button("").
						Key("clear-compare").
						Label(locales.ClearCompare).
						Tooltip(locales.ClearCompare).
						Style(stIconBtn, s.Width(20), s.Height(20)).
						OnClick(a.clearCompare).
						Children(func() { ui.Icon(icoClose).Style(stIcon12) })
				})

				a.pillTabs(a.compareTab, []func() string{
					func() string { return fmt.Sprintf("%s (%d)", locales.BehindTab(), len(a.compareBehind.Get())) },
					func() string { return fmt.Sprintf("%s (%d)", locales.AheadTab(), len(a.compareAhead.Get())) },
				}, func(idx int) {
					list := a.compareBehind.Peek()
					if idx == 1 {
						list = a.compareAhead.Peek()
					}
					if len(list) > 0 {
						a.selectCommit(list[0].Hash)
					} else {
						a.selectedCommit.Set("")
						a.commitFiles.Set(nil)
						a.histDiff.Set(nil)
						a.histDiffKey.Set("")
					}
				})

				ui.Show(func() bool { return a.compareTab.Get() == 0 && len(a.compareBehind.Get()) > 0 }, func() {
					ui.Button("").
						Disabled(a.busy).
						Style(stOutlineBtn, s.Width(s.Fill), s.Height(26), s.FontSize(11.5)).
						OnClick(func() { a.mergeBranch(a.compareBranch.Peek()) }).
						Children(func() {
							ui.Text(func() string {
								return locales.MergeIntoCurrent(a.status.Get().DisplayBranch())
							}).Style(s.SingleLine(true))
						})
				})
			})
		})

		ui.Show(
			func() bool { return len(visible.Get()) == 0 },
			func() {
				ui.Column().Style(stGrow, s.Width(s.Fill), stCenter, s.Padding(24), s.Gap(6)).Children(func() {
					ui.Icon(icoCommit).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
					ui.Text(func() string {
						switch {
						case a.compareLoading.Get():
							return locales.Loading()
						case comparing():
							return locales.NoCompareCommits()
						case a.commitFilter.Get() != "":
							return locales.NoMatchingCommits()
						default:
							return locales.NoCommitsYet()
						}
					}).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
					ui.Show(func() bool { return !comparing() && a.commitFilter.Get() == "" }, func() {
						ui.Text(locales.NoCommitsYetHint).Style(s.FontSize(11.5), s.TextColor(func() s.Color { return a.pal().faint }), s.TextAlign(s.Center))
					})
				})
			},
			func() {
				scroll := ui.NewScrollState()
				list := ui.List(visible, func(c git.Commit) string { return c.Hash }, func(c git.Commit, r ui.ListRow) {
					a.commitRowView(c, r)
				}).
					RowHeight(58).
					RowLabel(func(c git.Commit) string { return c.Subject }).
					KeepOffset(func() bool { return scroll.Y() <= 1 })
				list.
					Label(locales.History).
					Style(stGrow, s.Width(s.Fill)).
					TrackScroll(scroll)
			},
		)

		// Docked multi-select Squash action bar.
		ui.Show(func() bool { return a.selectedCommitCount() >= 2 }, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Shrink(0),
				s.Padding(9, 12),
				s.Gap(6),
				s.Background(func() s.Color { return a.pal().card }),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(func() s.Color { return a.pal().hair }),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Icon(icoLayers).Style(stIcon13, s.TextColor(s.Palette.TextMuted))
					ui.Text(func() string {
						return locales.CommitsSelected(strconv.Itoa(a.selectedCommitCount()))
					}).Style(stGrowRow, s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
					ui.Button("").
						Style(stGhostBtn, s.Height(24), s.Padding(0, 7), s.FontSize(11.5), s.TextColor(s.Palette.TextMuted)).
						OnClick(a.clearCommitSelection).
						Children(func() { ui.Text(locales.ClearSelection) })
					ui.Button("").
						Key("squash-button").
						Disabled(func() bool {
							if a.busy.Get() {
								return true
							}
							_, _, _, ok := a.squashRange()
							return !ok
						}).
						Style(stPrimaryBtn, s.Height(26), s.Padding(0, 10), s.FontSize(11.5)).
						OnClick(a.openSquashDialog).
						Children(func() { ui.Text(locales.Squash) })
				})
				ui.Show(func() bool {
					_, _, _, ok := a.squashRange()
					return !ok
				}, func() {
					ui.Text(locales.SquashContiguousHint).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}

func (a *app) comparePopoverView(panel ui.Element) {
	panel.Style(
		s.Width(280),
		s.MinHeight(180),
		s.MaxHeight(360),
		s.Padding(0),
		s.Radius(10),
		s.Overflow(s.Clip),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color { return a.pal().hair }),
		s.Background(func() s.Color { return a.pal().sheet }),
	)
	filtered := ui.NewMemoFunc(func() []git.Branch {
		q := strings.ToLower(strings.TrimSpace(a.compareFilter.Get()))
		cur := a.status.Get().Branch
		var out []git.Branch
		for _, b := range a.branches.Get() {
			if b.IsCurrent || (!b.IsRemote && b.Name == cur) {
				continue
			}
			if q == "" || strings.Contains(strings.ToLower(b.Name), q) {
				out = append(out, b)
			}
		}
		return out
	}, nil)

	ui.Box().Style(
		s.Width(s.Fill),
		s.Padding(8),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(func() s.Color { return a.pal().hair2 }),
	).Children(func() {
		ui.SearchField(a.compareFilter).
			Placeholder(locales.FilterBranches).
			Label(locales.FilterBranches).
			Style(s.Width(s.Fill), s.Height(26), s.FontSize(12), s.Radius(6))
	})

	ui.Show(
		func() bool { return len(filtered.Get()) == 0 },
		func() {
			ui.Column().Style(stGrow, s.Width(s.Fill), stCenter, s.Padding(18)).Children(func() {
				ui.Text(locales.NoMatchingBranches).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		},
		func() {
			ui.List(filtered, func(b git.Branch) string { return b.Name }, func(b git.Branch, r ui.ListRow) {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Height(34),
					s.Padding(0, 10),
					s.Gap(7),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(rowHoverColor)),
				).OnClick(func() { a.startCompare(b.Name) }).Children(func() {
					ui.Icon(icoBranch).Style(stIcon12, s.TextColor(s.Palette.TextMuted), s.Shrink(0))
					ui.Text(b.Name).Style(stGrowRow, s.FontSize(12), s.TextColor(s.Palette.Text), s.SingleLine(true))
				})
			}).RowHeight(34).Style(stGrow, s.Width(s.Fill))
		},
	)
}

func (a *app) commitRowView(c git.Commit, r ui.ListRow) {
	selected := func() bool {
		if a.selectedCommit.Get() == c.Hash {
			return true
		}
		return a.selectedCommits.Get()[c.Hash]
	}
	canUp := func() bool { return a.canMoveCommit(c.Hash, -1) }
	canDown := func() bool { return a.canMoveCommit(c.Hash, +1) }

	row := ui.Row().
		Group().
		Style(
			s.Width(s.Fill),
			s.Height(58),
			s.Padding(0, 10, 0, 0),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(func() s.Color { return a.pal().hair2 }),
			s.Background(func() s.Color {
				if selected() {
					return a.pal().selRow
				}
				return s.Transparent
			}),
			s.Hover(s.Background(rowHoverColor)),
		).
		OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress && ev.Button == 0 {
				a.clickCommit(c, ev.Mods)
			}
		})

	row.ContextMenu(func(m *ui.Menu) {
		m.Item(locales.CopySHA()).OnClick(func() { a.copyText(c.Hash) })
		m.Item(locales.CopyMessage()).OnClick(func() {
			msg := c.Subject
			if c.Body != "" {
				msg += "\n\n" + c.Body
			}
			a.copyText(msg)
		})
		m.Separator()
		m.Item(locales.NewTag()).OnClick(func() { a.openNewTagDialog(c.Hash) })
		m.Item(locales.CreateBranchFromCommit()).OnClick(func() { a.openNewBranchDialog(c.Hash) })
		if a.canMoveCommit(c.Hash, -1) || a.canMoveCommit(c.Hash, +1) {
			m.Separator()
			if a.canMoveCommit(c.Hash, -1) {
				m.Item(locales.MoveCommitUp()).OnClick(func() { a.moveCommit(c.Hash, -1) })
			}
			if a.canMoveCommit(c.Hash, +1) {
				m.Item(locales.MoveCommitDown()).OnClick(func() { a.moveCommit(c.Hash, +1) })
			}
		}
		if _, _, _, ok := a.squashRange(); ok {
			m.Item(locales.Squash()).OnClick(a.openSquashDialog)
		}
		m.Separator()
		m.Item(locales.CherryPickCommit()).OnClick(func() { a.cherryPickCommit(c) })
		m.Item(locales.RevertCommit()).OnClick(func() { a.revertCommit(c) })
		if st := a.status.Peek(); st.GitHubOwner != "" {
			m.Separator()
			m.Item(locales.ViewOnGitHub()).OnClick(func() {
				a.openURL(github.CommitURL(st.GitHubOwner, st.GitHubRepo, c.Hash))
			})
		}
	})

	row.Children(func() {
		ui.Box().Style(
			s.Width(2.5),
			s.Height(s.Fill),
			s.Shrink(0),
			s.Margin(0, 9.5, 0, 0),
			s.Background(func() s.Color {
				if selected() {
					return a.pal().brand
				}
				return s.Transparent
			}),
		)
		ui.Column().Style(stGrowRow, s.Gap(4), s.Justify(s.Center)).Children(func() {
			// Subject + hover reorder micro-buttons + unpushed dot.
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Text(c.Subject).Style(
					stGrowRow,
					s.FontSize(12.5),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				)
				ui.Show(func() bool { return canUp() || canDown() }, func() {
					ui.Row().Style(stHoverActions, s.Gap(1), s.Shrink(0), s.Align(s.Center)).OnPointer(func(ui.PointerEvent) {}).Children(func() {
						ui.Button("").
							Label(locales.MoveCommitUp).
							Tooltip(locales.MoveCommitUp).
							Disabled(func() bool { return !canUp() || a.busy.Get() }).
							Style(stIconBtn, s.Width(18), s.Height(18), s.Radius(4)).
							OnClick(func() { a.moveCommit(c.Hash, -1) }).
							Children(func() { ui.Icon(icoArrowUp).Style(s.Width(10), s.Height(10)) })
						ui.Button("").
							Label(locales.MoveCommitDown).
							Tooltip(locales.MoveCommitDown).
							Disabled(func() bool { return !canDown() || a.busy.Get() }).
							Style(stIconBtn, s.Width(18), s.Height(18), s.Radius(4)).
							OnClick(func() { a.moveCommit(c.Hash, +1) }).
							Children(func() { ui.Icon(icoArrowDn).Style(s.Width(10), s.Height(10)) })
					})
				})
				if c.Unpushed {
					ui.Icon(icoArrowUp).
						Tooltip(locales.Unpushed).
						Style(s.Width(11), s.Height(11), s.TextColor(func() s.Color { return a.pal().brand }), s.Shrink(0))
				}
			})

			// Author, relative time, tag/branch badge, short SHA.
			ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Text(c.Author).Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
					s.MaxWidth(96),
				)
				ui.Text("·").Style(s.FontSize(11), s.TextColor(func() s.Color { return a.pal().faint }))
				ui.Text(func() string { return formatRelativeTime(c.Date) }).Style(
					s.FontSize(11),
					s.TextColor(func() s.Color { return a.pal().faint }),
					s.NoWrap(true),
				)
				ui.Spacer()
				if len(c.Tags) > 0 {
					a.tagPill(c.Tags[0])
				} else if len(c.Refs) > 0 {
					ui.Text(c.Refs[0]).Style(
						s.FontSize(10),
						s.FontWeight(s.Medium),
						s.Padding(1, 5),
						s.Radius(4),
						s.MaxWidth(76),
						s.SingleLine(true),
						s.Background(func() s.Color { return a.pal().pillBg }),
						s.TextColor(s.Palette.TextMuted),
					)
				}
				ui.Text(c.ShortHash).Style(
					stMonoSmall,
					s.FontSize(10.5),
					s.TextColor(func() s.Color { return a.pal().faint }),
					s.Shrink(0),
				)
			})
		})
	})
}
