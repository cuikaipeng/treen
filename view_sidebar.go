package main

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/treen/internal/github"
	"github.com/cuikaipeng/treen/locales"
)

func (a *app) sidebarView() {
	c := ui.Current()
	bar := c.TitleBar()
	vibrant := c.Vibrancy()

	sections := ui.NewMemoFunc(a.repoSections, nil)
	sectionKeys := ui.NewMemoFunc(func() []string {
		secs := sections.Get()
		keys := make([]string, len(secs))
		for i, sc := range secs {
			keys[i] = sc.key
		}
		return keys
	}, nil)
	sectionByKey := func(k string) repoSection {
		for _, sc := range sections.Get() {
			if sc.key == k {
				return sc
			}
		}
		return repoSection{key: k}
	}

	ui.Column().Style(
		stFill,
		s.Background(func() s.Color {
			p := a.pal()
			if vibrant.Get() && p.useVibrancy {
				return p.vibrantShell
			}
			return p.shell
		}),
		s.BorderWidth(0),
		s.When(func() bool {
			p := a.pal()
			return p.sharpStyle || p.commandTitlebar
		}, s.BorderWidth(0, 1, 0, 0)),
		s.BorderColor(func() s.Color { return a.pal().hair }),
	).Children(func() {
		// Theme A / B / D: single compact 42px traffic-light top row (no bloated 3-row header).
		ui.Show(func() bool { return !a.pal().commandTitlebar }, func() {
			ui.Row().DragWindow().Style(
				s.Width(s.Fill),
				s.Shrink(0),
				s.Align(s.Center),
				s.Gap(4),
				s.Height(func() s.Length { return s.Px(max(bar.Get().Bottom+8, 42)) }),
				s.BorderWidth(0),
				s.When(func() bool { return a.pal().sharpStyle }, s.BorderWidth(0, 0, 1, 0)),
				s.BorderColor(func() s.Color { return a.pal().hair }),
				s.Padding(func() s.Edges {
					b := bar.Get()
					left := float32(14)
					if b.Left > 0 {
						left = b.Left + 8
					}
					return s.Edges{Left: left, Right: 10}
				}),
			).Children(func() {
				// Ink: subtle tracked uppercase wordmark in the architectural header.
				ui.Show(func() bool { return a.pal().sharpStyle }, func() {
					ui.Text("TREEN").Style(
						s.FontSize(10.5),
						s.FontWeight(s.Semibold),
						s.LetterSpacing(1.2),
						s.TextColor(s.Palette.TextMuted),
					)
				})
				ui.Spacer()
				// Frost: quick ⌘K trigger right in the traffic-light bar.
				ui.Show(func() bool { return a.pal().floatingIsland }, func() {
					ui.Button("").
						Key("sidebar-cmdk").
						Label(locales.CommandPalette).
						Tooltip(locales.CommandPalette).
						Style(stIconBtn, s.Width(25), s.Height(25)).
						OnClick(a.openCommandPalette).
						Children(func() { ui.Icon(icoCommand).Style(stIcon13) })
				})
				ui.Button("").
					Key("sidebar-add").
					Label(locales.AddRepository).
					Tooltip(locales.AddRepository).
					Style(stIconBtn, s.Width(25), s.Height(25)).
					OnClick(func() { a.openAddDialog(addTabClone) }).
					Children(func() { ui.Icon(icoPlus).Style(stIcon14) })

				ui.Button("").
					Key("sidebar-collapse").
					Label(locales.ToggleSidebar).
					Tooltip(locales.ToggleSidebar).
					Style(stIconBtn, s.Width(25), s.Height(25)).
					OnClick(a.toggleSidebar).
					Children(func() { ui.Icon(icoSidebar).Style(stIcon14) })
			})

			// Sleek theme-adaptive filter input (underline in Ink, frosted pill in Frost/Grove).
			ui.Box().Style(
				s.Width(s.Fill),
				s.Shrink(0),
				s.Padding(func() s.Edges {
					if a.pal().sharpStyle {
						return s.Edges{Top: 2, Left: 12, Right: 12, Bottom: 2}
					}
					return s.Edges{Top: 2, Left: 10, Right: 10, Bottom: 8}
				}),
				s.BorderWidth(0),
				s.When(func() bool { return a.pal().sharpStyle }, s.BorderWidth(0, 0, 1, 0)),
				s.BorderColor(func() s.Color { return a.pal().hair2 }),
			).Children(func() {
				ui.SearchField(a.repoFilter).
					Placeholder(locales.FilterRepositories).
					Label(locales.FilterRepositories).
					Ref(&a.filterRepoEl).
					Style(
						s.Width(s.Fill),
						s.Height(29),
						s.FontSize(12),
						s.Radius(func() float32 {
							p := a.pal()
							switch {
							case p.sharpStyle:
								return 0
							case p.twinCards:
								return 10
							default:
								return 8
							}
						}),
						s.Background(func() s.Color {
							p := a.pal()
							switch {
							case p.sharpStyle:
								return s.Transparent
							case p.useVibrancy:
								return p.sheet
							case p.twinCards:
								if p.dark {
									return s.RGBA(255, 255, 255, 0.065)
								}
								return s.RGBA(255, 255, 255, 0.72)
							default:
								return p.sheet
							}
						}),
						s.BorderWidth(func() float32 {
							if a.pal().sharpStyle {
								return 0
							}
							return 1
						}),
						s.BorderColor(func() s.Color { return a.pal().hair }),
					)
			})
		})

		// Graphite: command bar already lives in the titlebar, so sidebar opens directly to repos.
		ui.Show(func() bool { return a.pal().commandTitlebar }, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Shrink(0),
				s.Padding(10, 10, 6, 12),
				s.Align(s.Center),
				s.Gap(6),
			).Children(func() {
				ui.Text(locales.Repositories).Style(
					s.FontSize(11),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.TextMuted),
				)
				ui.Show(func() bool { return len(a.repos.Get()) > 0 }, func() {
					ui.Textf("%d", ui.NewMemo(func() int { return len(a.repos.Get()) })).Style(
						stMonoSmall,
						s.FontSize(10.5),
						s.TextColor(func() s.Color { return a.pal().faint }),
					)
				})
				ui.Spacer()
				ui.Button("").
					Key("sidebar-add").
					Label(locales.AddRepository).
					Tooltip(locales.AddRepository).
					Style(stIconBtn, s.Width(22), s.Height(22)).
					OnClick(func() { a.openAddDialog(addTabClone) }).
					Children(func() { ui.Icon(icoPlus).Style(stIcon13) })
			})

			ui.Show(func() bool { return a.repoFilter.Get() != "" }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Padding(0, 8, 6, 8), s.Shrink(0)).Children(func() {
					ui.SearchField(a.repoFilter).
						Placeholder(locales.FilterRepositories).
						Label(locales.FilterRepositories).
						Style(s.Width(s.Fill), s.Height(26), s.FontSize(12), s.Radius(6), s.Background(func() s.Color { return a.pal().sheet }))
				})
			})
		})

		// Ink: subtle Swiss uppercase section eyebrow when ungrouped.
		ui.Show(func() bool {
			if !a.pal().sharpStyle || len(a.repos.Get()) == 0 {
				return false
			}
			secs := sections.Get()
			return len(secs) == 1 && secs[0].key == "flat"
		}, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(8, 14, 4, 14), s.Align(s.Center), s.Shrink(0)).Children(func() {
				ui.Text(func() string { return strings.ToUpper(locales.Repositories()) }).Style(
					s.FontSize(9.5),
					s.FontWeight(s.Semibold),
					s.LetterSpacing(0.9),
					s.TextColor(func() s.Color { return a.pal().faint }),
				)
				ui.Spacer()
				ui.Textf("%d", ui.NewMemo(func() int { return len(a.repos.Get()) })).Style(
					stMonoSmall,
					s.FontSize(10),
					s.TextColor(func() s.Color { return a.pal().faint }),
				)
			})
		})

		// Fixed repository list (flat when ungrouped; collapsible grouped sections otherwise).
		ui.ScrollView().Style(
			stGrow,
			s.Width(s.Fill),
			s.Padding(func() s.Edges {
				if a.pal().sharpStyle {
					return s.Edges{Top: 2, Bottom: 8}
				}
				return s.Edges{Top: 2, Left: 8, Right: 8, Bottom: 8}
			}),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Gap(func() float32 {
					if a.pal().sharpStyle {
						return 0
					}
					return 2
				}),
			).Children(func() {
				ui.Show(
					func() bool { return len(sections.Get()) == 0 },
					func() {
						ui.Box().Style(s.Width(s.Fill), s.Padding(24, 12), stCenter).Children(func() {
							ui.Text(func() string {
								if len(a.repos.Get()) == 0 {
									return locales.NoRepositories()
								}
								return locales.NoMatchingRepositories()
							}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
						})
					},
					func() {
						ui.For(sectionKeys, func(k string) string { return k }, func(k string) {
							a.repoSectionView(k, sectionByKey)
						})
					},
				)
			})
		})

		// Quiet theme-tailored sidebar footer.
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(38),
			s.Shrink(0),
			s.Padding(0, 10),
			s.Gap(6),
			s.Align(s.Center),
			s.BorderWidth(1, 0, 0, 0),
			s.When(func() bool { return a.pal().twinCards }, s.BorderWidth(0)),
			s.BorderColor(func() s.Color { return a.pal().hair2 }),
		).Children(func() {
			// Left slot: Frost brand mark, Ink ⌘K trigger, or Add button.
			ui.Show(
				func() bool { return a.pal().floatingIsland },
				func() {
					ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Padding(0, 4)).Children(func() {
						ui.Icon(icoLogo).Style(stIcon14, s.TextColor(func() s.Color { return a.pal().brand }))
						ui.Text(locales.AppName).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.LetterSpacing(-0.2), s.TextColor(s.Palette.Text))
					})
				},
				func() {
					ui.Show(
						func() bool { return a.pal().sharpStyle },
						func() {
							ui.Button("").
								Label(locales.CommandPalette).
								Style(stGhostBtn, s.Height(26), s.Padding(0, 7)).
								OnClick(a.openCommandPalette).
								Children(func() {
									ui.Text(a.cmdShortcut("K")).Style(stMonoSmall, s.FontSize(11), s.TextColor(s.Palette.TextMuted))
								})
						},
						func() {
							ui.Button("").
								Key("footer-add").
								Label(locales.Add).
								Style(stGhostBtn, s.Height(26), s.Padding(0, 7), s.Gap(4)).
								OnClick(func() { a.openAddDialog(addTabLocal) }).
								Children(func() {
									ui.Icon(icoPlus).Style(stIcon12, s.TextColor(s.Palette.TextMuted))
									ui.Text(locales.Add).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
								})
						},
					)
				},
			)

			ui.Spacer()

			ui.Button("").
				Key("footer-settings").
				Label(locales.Settings).
				Tooltip(func() string {
					if v := a.updateAvailable.Get(); v != "" {
						return locales.UpdateAvailableVersion(v)
					}
					if u := a.ghUser.Get(); u != nil {
						return locales.SignedInAs(u.Login)
					}
					return locales.Settings()
				}).
				Style(stGhostBtn, s.Height(26), s.Padding(0, 7), s.Gap(5)).
				OnClick(func() { a.settingsOpen.Set(true) }).
				Children(func() {
					ui.Show(func() bool { return a.updateAvailable.Get() != "" || a.ghUser.Get() != nil }, func() {
						ui.Box().Style(
							s.Width(5.5),
							s.Height(5.5),
							s.Radius(999),
							s.Background(func() s.Color {
								if a.updateAvailable.Get() != "" {
									return a.pal().brand
								}
								return s.Palette.Success
							}),
						)
					})
					ui.Icon(icoSettings).Style(stIcon13, s.TextColor(s.Palette.TextMuted))
					ui.Text(locales.Settings).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
				})
		})
	})
}

func (a *app) repoSectionView(key string, lookup func(string) repoSection) {
	itemsFn := func() []*repoItem { return lookup(key).items }
	if key == "flat" {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Gap(func() float32 {
				if a.pal().sharpStyle {
					return 0
				}
				return 2
			}),
		).Children(func() {
			ui.For(itemsFn, func(it *repoItem) string { return it.path }, func(it *repoItem) {
				a.repoRowView(it)
			})
		})
		return
	}
	dropOver := ui.NewSignal(false)
	collapsed := func() bool { return a.isGroupCollapsed(key) }

	ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.Margin(5, 0, 2, 0)).Children(func() {
		ui.Row().
			OnDragOver(func(_ *repoItem, in bool) { dropOver.Set(in) }).
			OnDrop(func(dragged *repoItem, _ ui.Point) {
				dropOver.Set(false)
				if dragged != nil {
					sc := lookup(key)
					a.moveRepoToGroup(dragged.path, sc.group, sc.pinned)
				}
			}).
			OnClick(func() { a.toggleGroupCollapsed(key) }).
			Style(
				s.Width(s.Fill),
				s.Padding(func() s.Edges {
					if a.pal().sharpStyle {
						return s.Edges{Top: 4, Right: 14, Bottom: 4, Left: 12}
					}
					return s.Edges{Top: 3, Right: 6, Bottom: 3, Left: 6}
				}),
				s.Gap(5),
				s.Radius(func() float32 {
					if a.pal().sharpStyle {
						return 0
					}
					return 6
				}),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color {
					if dropOver.Get() {
						return a.pal().brand
					}
					return s.Transparent
				}),
				s.Background(func() s.Color {
					if dropOver.Get() {
						return a.pal().selRow
					}
					return s.Transparent
				}),
				s.Hover(s.Background(rowHoverColor)),
			).Children(func() {
			ui.DynamicOn(collapsed, func(c bool) {
				if c {
					ui.Icon(icoChevronR).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted))
				} else {
					ui.Icon(icoChevronD).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted))
				}
			})
			ui.Text(func() string {
				title := lookup(key).title
				if a.pal().sharpStyle {
					return strings.ToUpper(title)
				}
				return title
			}).Style(
				stGrowRow,
				s.FontSize(func() float32 {
					if a.pal().sharpStyle {
						return 9.5
					}
					return 10.5
				}),
				s.FontWeight(s.Semibold),
				s.LetterSpacing(func() float32 {
					if a.pal().sharpStyle {
						return 0.9
					}
					return 0.3
				}),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			)
			ui.Text(func() string { return strconv.Itoa(len(itemsFn())) }).Style(
				stMonoSmall,
				s.FontSize(10),
				s.TextColor(func() s.Color { return a.pal().faint }),
			)
		})

		ui.Show(func() bool { return !collapsed() }, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Gap(func() float32 {
					if a.pal().sharpStyle {
						return 0
					}
					return 2
				}),
			).Children(func() {
				ui.For(itemsFn, func(it *repoItem) string { return it.path }, func(it *repoItem) {
					a.repoRowView(it)
				})
			})
		})
	})
}

func (a *app) repoRowView(it *repoItem) {
	selected := func() bool { return a.activePath.Get() == it.path }
	dragging := ui.NewSignal(false)
	dragOver := ui.NewSignal(false)

	row := ui.Row().
		Key("repo:" + it.path).
		Label(it.name).
		Drag(it).
		OnDragging(dragging.Set).
		OnDragOver(func(src *repoItem, in bool) {
			if src != nil && src.path != it.path {
				dragOver.Set(in)
			}
		}).
		OnDrop(func(src *repoItem, _ ui.Point) {
			dragOver.Set(false)
			if src != nil && src.path != it.path {
				a.moveRepoBefore(src.path, it.path)
			}
		}).
		Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Padding(func() s.Edges {
				p := a.pal()
				switch {
				case p.sharpStyle:
					return s.Edges{Top: 7, Right: 14, Bottom: 7, Left: 0}
				case p.repoMonograms:
					return s.Edges{Top: 6, Right: 8, Bottom: 6, Left: 8}
				default:
					return s.Edges{Top: 7, Right: 10, Bottom: 7, Left: 10}
				}
			}),
			s.Gap(8),
			s.Radius(func() float32 { return a.pal().rowRadius }),
			s.Cursor(s.CursorPointer),
			s.Opacity(func() float32 {
				if dragging.Get() {
					return 0.45
				}
				return 1
			}),
			s.BorderWidth(1),
			s.When(func() bool { return a.pal().sharpStyle }, s.BorderWidth(1, 0, 1, 0)),
			s.When(dragOver, s.BorderWidth(2, 1, 1, 1)),
			s.BorderColor(func() s.Color {
				if dragOver.Get() {
					return a.pal().brand
				}
				if selected() {
					return a.pal().activeRepoBorder
				}
				return s.Transparent
			}),
			s.Background(func() s.Color {
				if selected() {
					return a.pal().activeRepoBg
				}
				return s.Transparent
			}),
			s.Shadow(func() []s.BoxShadow {
				if !selected() {
					return nil
				}
				return a.pal().pillShadow()
			}),
			s.Hover(s.Background(rowHoverColor)),
			s.Pressed(s.Background(rowPressColor)),
		).
		OnClick(func() { a.selectRepo(it.path) })

	row.ContextMenu(func(m *ui.Menu) {
		pinLabel := locales.Pin()
		if it.pinned.Peek() {
			pinLabel = locales.Unpin()
		}
		m.Item(pinLabel).OnClick(func() { a.togglePinRepo(it.path) })
		m.Item(locales.SetGroup()).OnClick(func() { a.openGroupDialog(it.path) })
		m.Item(locales.MoveUp()).OnClick(func() { a.nudgeRepo(it.path, -1) })
		m.Item(locales.MoveDown()).OnClick(func() { a.nudgeRepo(it.path, +1) })
		m.Item(locales.FetchOrigin("origin")).OnClick(func() { a.fetch(it.path) })
		m.Separator()
		m.Item(locales.OpenInEditor()).OnClick(func() { a.openEditorFor(it.path) })
		m.Item(locales.OpenInTerminal()).OnClick(func() { a.openTerminalFor(it.path) })
		m.Item(locales.RevealInFolder()).OnClick(func() { a.revealPath(it.path) })
		if it.path == a.activePath.Peek() {
			st := a.status.Peek()
			if st.GitHubOwner != "" {
				m.Item(locales.ViewOnGitHub()).OnClick(func() {
					a.openURL(github.RepoURL(st.GitHubOwner, st.GitHubRepo))
				})
			}
		}
		m.Item(locales.CopyPath()).OnClick(func() { a.copyText(it.path) })
		m.Item(locales.RepoSettings()).OnClick(func() {
			a.selectRepo(it.path)
			a.openRepoSettings()
		})
		m.Separator()
		m.Item(locales.RemoveFromTreen()).OnClick(func() { a.removeRepo(it.path) })
	})

	row.Children(func() {
		// Ink: razor 2.5px left accent bar on selected repo.
		ui.Show(func() bool { return a.pal().sharpStyle }, func() {
			ui.Box().Style(
				s.Width(2.5),
				s.Height(28),
				s.Shrink(0),
				s.Margin(0, 4, 0, 0),
				s.Background(func() s.Color {
					if selected() {
						return a.pal().brand
					}
					return s.Transparent
				}),
			)
		})

		// Graphite: 22x22 deterministic tinted squircle monogram badge.
		ui.Show(func() bool { return a.pal().repoMonograms }, func() {
			ui.Box().Style(
				s.Width(22),
				s.Height(22),
				s.Radius(6),
				s.Shrink(0),
				stCenter,
				s.Background(func() s.Color {
					_, bg, _ := repoMonogram(it.name.Get(), a.isDark())
					return bg
				}),
			).Children(func() {
				ui.Text(func() string {
					txt, _, _ := repoMonogram(it.name.Get(), a.isDark())
					return txt
				}).Style(
					stMonoSmall,
					s.FontSize(9.5),
					s.FontWeight(s.Bold),
					s.TextColor(func() s.Color {
						_, _, fg := repoMonogram(it.name.Get(), a.isDark())
						return fg
					}),
				)
			})
		})

		// Frost: quiet 6px live status dot (or pin icon if pinned).
		ui.Show(func() bool { return a.pal().floatingIsland }, func() {
			ui.Show(it.pinned, func() {
				ui.Icon(icoPin).Style(s.Width(10.5), s.Height(10.5), s.TextColor(func() s.Color { return a.pal().brand }), s.Shrink(0))
			}, func() {
				ui.Box().Style(
					s.Width(6),
					s.Height(6),
					s.Radius(999),
					s.Shrink(0),
					s.Background(func() s.Color {
						switch {
						case it.missing.Get():
							return s.Palette.Danger
						case selected():
							return a.pal().brand
						case it.dirty.Get() > 0:
							return s.Palette.Warning
						default:
							return a.pal().faint
						}
					}),
				)
			})
		})

		// Center text stack: repo name + branch subtitle.
		ui.Column().Style(stGrowRow, s.Gap(2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Text(it.name).Style(
					stGrowRow,
					s.FontSize(12.5),
					s.SingleLine(true),
					s.FontWeight(func() s.Weight {
						if selected() {
							return s.Semibold
						}
						return s.Medium
					}),
					s.TextColor(func() s.Color {
						if it.missing.Get() {
							return s.Palette.TextMuted
						}
						return s.Palette.Text
					}),
				)
			})

			ui.Text(func() string {
				if it.missing.Get() {
					return locales.MissingRepository()
				}
				if b := it.branch.Get(); b != "" {
					if it.detached.Get() {
						return b + " · " + locales.Detached()
					}
					return b
				}
				return ""
			}).Style(
				s.Width(s.Fill),
				stMonoSmall,
				s.FontSize(10.5),
				s.SingleLine(true),
				s.TextColor(func() s.Color {
					if it.missing.Get() {
						return s.Palette.Danger
					}
					if selected() && a.pal().twinCards {
						return a.pal().brand
					}
					return s.Palette.TextMuted
				}),
			)
		})

		// Right metadata cluster: ahead/behind + dirty count (+ Ink live status light).
		ui.Row().Style(s.Gap(5), s.Align(s.Center), s.Shrink(0)).Children(func() {
			ui.Show(func() bool { return it.ahead.Get() > 0 || it.behind.Get() > 0 }, func() {
				ui.Text(func() string {
					ah, bh := it.ahead.Get(), it.behind.Get()
					switch {
					case ah > 0 && bh > 0:
						return fmt.Sprintf("↓%d↑%d", bh, ah)
					case bh > 0:
						return fmt.Sprintf("↓%d", bh)
					default:
						return fmt.Sprintf("↑%d", ah)
					}
				}).Style(
					stMonoSmall,
					s.FontSize(10.5),
					s.TextColor(func() s.Color {
						if it.behind.Get() > 0 {
							return s.Palette.Danger
						}
						return a.pal().brand
					}),
				)
			})

			ui.Show(func() bool { return it.dirty.Get() > 0 }, func() {
				ui.Show(
					func() bool { return a.pal().sharpStyle },
					func() {
						ui.Textf("%d", it.dirty).Style(stMonoSmall, s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
					},
					func() {
						ui.Textf("%d", it.dirty).Style(
							stMonoSmall,
							s.FontSize(10),
							s.FontWeight(s.Semibold),
							s.Padding(1, 5.5),
							s.Radius(func() float32 {
								if a.pal().repoMonograms {
									return 4
								}
								return 999
							}),
							s.Background(func() s.Color {
								if selected() && a.pal().twinCards {
									return a.pal().brandSoft
								}
								return a.pal().pillBg
							}),
							s.TextColor(func() s.Color {
								if selected() && a.pal().twinCards {
									return a.pal().brand
								}
								return s.Palette.Text
							}),
						)
					},
				)
			})

			// Ink: 6px live status light on the far right.
			ui.Show(func() bool { return a.pal().sharpStyle }, func() {
				ui.Box().Style(
					s.Width(6),
					s.Height(6),
					s.Radius(999),
					s.Shrink(0),
					s.Background(func() s.Color {
						switch {
						case it.missing.Get():
							return s.Palette.Danger
						case it.ahead.Get() > 0 || it.behind.Get() > 0:
							return a.pal().brand
						case it.dirty.Get() > 0:
							return s.Palette.Warning
						default:
							return s.Palette.Success
						}
					}),
				)
			})
		})
	})
}
