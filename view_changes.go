package main

import (
	"fmt"
	"math"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/treen/internal/git"
	"github.com/cuikaipeng/treen/locales"
)

func (a *app) changesPaneView() {
	files := ui.NewMemoFunc(a.filteredFiles, nil)

	ui.Column().Style(stGrow, s.Width(s.Fill)).Children(func() {
		// Select-all header + count + quick stash button.
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(34),
			s.Shrink(0),
			s.Padding(0, 10, 0, 12),
			s.Gap(8),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(func() s.Color { return a.pal().hair2 }),
		).Children(func() {
			a.miniCheck(a.allFilesCheckState, func() string { return locales.Changes() }, a.toggleAllChecked)

			ui.Text(func() string {
				txt := locales.ChangedFiles(len(a.status.Get().Files))
				if a.pal().sharpStyle {
					return strings.ToUpper(txt)
				}
				return txt
			}).Style(
				stGrowRow,
				s.FontSize(func() float32 {
					if a.pal().sharpStyle {
						return 10
					}
					return 11.5
				}),
				s.FontWeight(func() s.Weight {
					if a.pal().sharpStyle {
						return s.Semibold
					}
					return s.Medium
				}),
				s.LetterSpacing(func() float32 {
					if a.pal().sharpStyle {
						return 0.8
					}
					return 0
				}),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			)

			ui.Show(func() bool { return len(a.status.Get().Files) > 0 }, func() {
				ui.Button("").
					Key("quick-stash").
					Label(locales.StashChanges).
					Tooltip(locales.StashChanges).
					Style(stIconBtn, s.Width(24), s.Height(24)).
					OnClick(a.stashAll).
					Children(func() { ui.Icon(icoArchive).Style(stIcon13) })
			})
		})

		// Collapsible Stashed Changes panel (GitHub Desktop-style).
		a.stashedChangesPanel()

		// Optional file filter when repository has more than 8 changes.
		ui.Show(func() bool { return len(a.status.Get().Files) > 8 || a.fileFilter.Get() != "" }, func() {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Padding(6, 10),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(func() s.Color { return a.pal().hair2 }),
			).Children(func() {
				ui.SearchField(a.fileFilter).
					Placeholder(locales.FilterFiles).
					Label(locales.FilterFiles).
					Style(
						s.Width(s.Fill),
						s.Height(26),
						s.FontSize(12),
						s.Radius(6),
						s.Background(func() s.Color { return a.pal().sheet }),
					)
			})
		})

		// Virtualized changed files list.
		ui.Show(
			func() bool { return len(a.status.Get().Files) == 0 },
			func() {
				ui.Column().Style(stGrow, s.Width(s.Fill), stCenter, s.Padding(20), s.Gap(6)).Children(func() {
					ui.Icon(icoCheck).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Success))
					ui.Text(locales.NoLocalChanges).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
				})
			},
			func() {
				scroll := ui.NewScrollState()
				list := ui.List(files, func(f git.ChangedFile) string { return f.Path }, func(f git.ChangedFile, r ui.ListRow) {
					a.changedFileRow(f, r)
				}).
					RowHeight(36).
					RowLabel(func(f git.ChangedFile) string { return f.Path }).
					KeepOffset(func() bool { return scroll.Y() <= 1 })
				list.
					Label(locales.Changes).
					Style(stGrow, s.Width(s.Fill)).
					TrackScroll(scroll)
			},
		)

		// Commit composer docked at the bottom.
		a.commitComposerView()
	})
}

func (a *app) stashedChangesPanel() {
	ui.Show(func() bool { return len(a.status.Get().Stashes) > 0 }, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Shrink(0),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(func() s.Color { return a.pal().hair }),
		).Children(func() {
			// Collapsible header row.
			ui.Row().
				Key("stash-toggle").
				Style(
					s.Width(s.Fill),
					s.Height(33),
					s.Padding(0, 12),
					s.Gap(7),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.Background(func() s.Color { return a.pal().well }),
					s.Hover(s.Background(rowHoverColor)),
				).
				OnClick(func() {
					next := !a.stashExpanded.Peek()
					a.stashExpanded.Set(next)
					if next && a.selectedStash.Peek() == "" {
						if list := a.status.Peek().Stashes; len(list) > 0 {
							a.selectStash(list[0].Ref)
						}
					}
				}).
				Children(func() {
					ui.DynamicOn(a.stashExpanded.Get, func(open bool) {
						if open {
							ui.Icon(icoChevronD).Style(stIcon12, s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						} else {
							ui.Icon(icoChevronR).Style(stIcon12, s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						}
					})
					ui.Icon(icoArchive).Style(stIcon13, s.TextColor(s.Palette.Warning), s.Shrink(0))
					ui.Text(locales.StashedChanges).Style(
						stGrowRow,
						s.FontSize(12),
						s.FontWeight(s.Medium),
						s.TextColor(s.Palette.Text),
						s.SingleLine(true),
					)
					ui.Text(func() string {
						return strconv.Itoa(len(a.status.Get().Stashes))
					}).Style(
						stMonoSmall,
						s.FontSize(10.5),
						s.FontWeight(s.Semibold),
						s.Padding(1, 5.5),
						s.Radius(999),
						s.Background(func() s.Color { return a.pal().pillBg }),
						s.TextColor(s.Palette.TextMuted),
					)
				})

			// Expanded list of stash entries.
			ui.Show(a.stashExpanded, func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxHeight(168), s.Overflow(s.Scroll)).Children(func() {
					ui.For(func() []git.StashEntry { return a.status.Get().Stashes }, func(e git.StashEntry) string { return e.Ref }, func(e git.StashEntry) {
						selected := func() bool { return a.selectedStash.Get() == e.Ref }
						row := ui.Row().
							Key("stash:" + e.Ref).
							Style(
								s.Width(s.Fill),
								s.Height(36),
								s.Padding(0, 12, 0, 0),
								s.Gap(6),
								s.Align(s.Center),
								s.Cursor(s.CursorPointer),
								s.BorderWidth(1, 0, 0, 0),
								s.BorderColor(func() s.Color { return a.pal().hair2 }),
								s.Background(func() s.Color {
									if selected() {
										return a.pal().selRow
									}
									return s.Transparent
								}),
								s.Hover(s.Background(rowHoverColor)),
							).
							OnClick(func() { a.selectStash(e.Ref) })

						row.ContextMenu(func(m *ui.Menu) {
							m.Item(locales.RestoreStash()).OnClick(func() { a.popStashRef(e.Ref) })
							m.Item(locales.ApplyStash()).OnClick(func() { a.applyStashRef(e.Ref) })
							m.Separator()
							m.Item(locales.DropStash()).OnClick(func() { a.dropStashTarget.Set(e.Ref) })
						})

						row.Children(func() {
							ui.Box().Style(
								s.Width(2.5),
								s.Height(s.Fill),
								s.Shrink(0),
								s.Margin(0, 12, 0, 0),
								s.Background(func() s.Color {
									if selected() {
										return s.Palette.Warning
									}
									return s.Transparent
								}),
							)
							ui.Column().Style(stGrowRow, s.Gap(0)).Children(func() {
								ui.Text(e.Message).Style(s.FontSize(12), s.TextColor(s.Palette.Text), s.SingleLine(true))
								ui.Text(func() string { return formatRelativeTime(e.Date) }).Style(s.FontSize(10), s.TextColor(func() s.Color { return a.pal().faint }), s.SingleLine(true))
							})
						})
					})
				})
			})
		})
	})
}

func (a *app) changedFileRow(f git.ChangedFile, r ui.ListRow) {
	selected := func() bool { return a.selectedStash.Get() == "" && a.selectedFile.Get() == f.Path }
	base := path.Base(f.Path)
	dir := path.Dir(f.Path)
	if dir == "." {
		dir = ""
	} else {
		dir += "/"
	}

	// Inset rounded pill wrapper for Frost & Grove; flush hairline rows with 2.5px accent bar for Ink & Graphite.
	ui.Box().Style(
		s.Width(s.Fill),
		s.Height(36),
		s.Padding(func() s.Edges {
			p := a.pal()
			if p.dotFileBadges {
				return s.Edges{Top: 1.5, Right: 7, Bottom: 1.5, Left: 7}
			}
			return s.Edges{}
		}),
	).Children(func() {
		row := ui.Row().
			Tooltip(f.Path).
			Style(
				stFill,
				s.Overflow(s.Clip),
				s.Padding(func() s.Edges {
					if a.pal().dotFileBadges {
						return s.Edges{Left: 9, Right: 10}
					}
					return s.Edges{Left: 0, Right: 12}
				}),
				s.Gap(8),
				s.Radius(func() float32 {
					p := a.pal()
					switch {
					case p.twinCards:
						return 9
					case p.floatingIsland:
						return 8
					default:
						return 0
					}
				}),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.BorderWidth(0),
				s.When(func() bool { return a.pal().sharpStyle }, s.BorderWidth(0, 0, 1, 0)),
				s.BorderColor(func() s.Color { return a.pal().hair2 }),
				s.Background(func() s.Color {
					if selected() {
						return a.pal().selRow
					}
					return s.Transparent
				}),
				s.Hover(s.Background(rowHoverColor)),
			).
			OnClick(func() { a.selectWorkingFile(f) })

		row.ContextMenu(func(m *ui.Menu) {
			full := filepath.Join(a.activePath.Peek(), filepath.FromSlash(f.Path))
			if !f.Conflicted {
				if f.Unstaged || f.Status == git.StatusUntracked {
					m.Item(locales.StageFile()).OnClick(func() { a.stageWholeFile(f) })
				}
				if f.Staged {
					m.Item(locales.UnstageFile()).OnClick(func() { a.unstageWholeFile(f) })
				}
				m.Separator()
			}
			m.Item(locales.DiscardChanges()).OnClick(func() {
				a.discardAlert.Set(&discardTarget{file: f})
			})
			m.Separator()
			m.Item(locales.IgnoreFile()).OnClick(func() { a.ignorePattern(f.Path) })
			if ext := path.Ext(base); ext != "" {
				m.Item(locales.IgnoreExtension(ext)).OnClick(func() { a.ignorePattern("*" + ext) })
			}
			m.Separator()
			m.Item(locales.OpenInEditor()).OnClick(func() { a.openEditorFor(full) })
			m.Item(locales.RevealInFolder()).OnClick(func() { a.revealPath(full) })
			m.Item(locales.CopyPath()).OnClick(func() { a.copyText(f.Path) })
		})

		row.Children(func() {
			ui.Show(func() bool { return !a.pal().dotFileBadges }, func() {
				ui.Box().Style(
					s.Width(2.5),
					s.Height(s.Fill),
					s.Shrink(0),
					s.Margin(0, 1.5, 0, 0),
					s.Background(func() s.Color {
						if selected() {
							return a.pal().brand
						}
						return s.Transparent
					}),
				)
			})
			a.miniCheck(func() int {
				return a.fileCheckState(f.Path)
			}, func() string { return locales.StageFile() + " " + f.Path }, func() { a.toggleFileChecked(f.Path) })

			ui.Row().Style(stGrowRow, s.Gap(4), s.Align(s.Center), s.Overflow(s.Clip)).Children(func() {
				baseLayout := s.Of(s.MinWidth(0), s.Shrink(1))
				if dir == "" {
					baseLayout = stGrowRow
				}
				ui.Text(base).Style(
					baseLayout,
					s.FontSize(12.5),
					s.FontWeight(func() s.Weight {
						if selected() {
							return s.Semibold
						}
						return s.Medium
					}),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				)
				if dir != "" {
					ui.Text(dir).Style(
						s.Basis(0),
						s.Grow(1),
						s.MinWidth(0),
						stMonoSmall,
						s.FontSize(10.5),
						s.TextColor(func() s.Color { return a.pal().faint }),
						s.SingleLine(true),
					)
				}
			})

			a.statusBadge(f.Status)
		})
	})
}

type commitPrefixSpec struct {
	key  string
	desc func() string
}

var conventionalCommitPrefixes = []commitPrefixSpec{
	{key: "fix", desc: locales.CommitTypeFix},
	{key: "feat", desc: locales.CommitTypeFeat},
	{key: "chore", desc: locales.CommitTypeChore},
	{key: "refactor", desc: locales.CommitTypeRefactor},
	{key: "docs", desc: locales.CommitTypeDocs},
	{key: "style", desc: locales.CommitTypeStyle},
	{key: "test", desc: locales.CommitTypeTest},
	{key: "perf", desc: locales.CommitTypePerf},
	{key: "build", desc: locales.CommitTypeBuild},
	{key: "ci", desc: locales.CommitTypeCI},
	{key: "revert", desc: locales.CommitTypeRevert},
}

// commitPrefixMatches returns Conventional Commit type candidates when summary
// is a pure lowercase ASCII prefix (e.g. "f" -> fix, feat; "ch" -> chore).
// Empty input, spaces, colons, uppercase, or non-ASCII text produce no hints.
func commitPrefixMatches(summary string) []commitPrefixSpec {
	if summary == "" || len(summary) > 8 {
		return nil
	}
	for i := 0; i < len(summary); i++ {
		if summary[i] < 'a' || summary[i] > 'z' {
			return nil
		}
	}
	var out []commitPrefixSpec
	for _, spec := range conventionalCommitPrefixes {
		if strings.HasPrefix(spec.key, summary) {
			out = append(out, spec)
		}
	}
	return out
}

func (a *app) activeCommitHintsFor(summary string) []commitPrefixSpec {
	if summary == "" || a.commitHintDismissed.Peek() == summary {
		return nil
	}
	return commitPrefixMatches(summary)
}

func (a *app) activeCommitHints() []commitPrefixSpec {
	summary := a.commitSummary.Get()
	if summary == "" || a.commitHintDismissed.Get() == summary {
		return nil
	}
	return commitPrefixMatches(summary)
}

func (a *app) applyCommitPrefix(prefix string) {
	completed := prefix + ": "
	a.commitHintDismissed.Set("")
	a.commitHintIdx.Set(0)
	if a.summaryInput != nil {
		a.summaryInput.ReplaceText(0, math.MaxInt, completed)
		a.summaryInput.Focus()
		return
	}
	a.commitSummary.Set(completed)
}

func (a *app) commitPrefixHintsView() {
	ui.Show(func() bool { return len(a.activeCommitHints()) > 0 }, func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Padding(func() s.Edges {
				if a.pal().commitCard {
					return s.Edges{Top: 6, Right: 10, Bottom: 0, Left: 10}
				}
				return s.Edges{Top: 6, Right: 10, Bottom: 4, Left: 10}
			}),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(3),
				s.Gap(1),
				s.Overflow(s.Clip),
				s.Radius(func() float32 {
					if a.pal().sharpStyle {
						return 4
					}
					return 8
				}),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color { return a.pal().hair }),
				s.Background(func() s.Color {
					if a.pal().commitCard {
						return a.pal().sheet
					}
					return a.pal().card
				}),
			).Children(func() {
				ui.For(
					a.activeCommitHints,
					func(m commitPrefixSpec) string { return m.key },
					func(m commitPrefixSpec) {
						isActive := func() bool {
							list := a.activeCommitHints()
							if len(list) == 0 {
								return false
							}
							idx := a.commitHintIdx.Get()
							if idx < 0 || idx >= len(list) {
								idx = 0
							}
							return list[idx].key == m.key
						}
						ui.ButtonBase().
							Key("commit-hint:" + m.key).
							Style(
								s.Width(s.Fill),
								s.Height(26),
								s.Padding(0, 7),
								s.Gap(8),
								s.Align(s.Center),
								s.Cursor(s.CursorPointer),
								s.Radius(func() float32 {
									if a.pal().sharpStyle {
										return 3
									}
									return 5
								}),
								s.Background(func() s.Color {
									if isActive() {
										return a.pal().selRow
									}
									return s.Transparent
								}),
								s.Hover(s.Background(rowHoverColor)),
							).
							OnClick(func() { a.applyCommitPrefix(m.key) }).
							Children(func() {
								ui.Text(m.key + ":").Style(
									stMonoSmall,
									s.FontSize(11.5),
									s.FontWeight(s.Semibold),
									s.TextColor(func() s.Color { return a.pal().brand }),
									s.Shrink(0),
								)
								ui.Text(m.desc).Style(
									stGrowRow,
									s.FontSize(11.5),
									s.TextColor(s.Palette.TextMuted),
									s.SingleLine(true),
								)
								ui.Show(isActive, func() {
									ui.Text("Tab").Style(
										stMonoSmall,
										s.FontSize(9.5),
										s.Padding(1, 5),
										s.Radius(4),
										s.BorderWidth(1),
										s.BorderColor(func() s.Color { return a.pal().hair }),
										s.Background(func() s.Color { return a.pal().pillBg }),
										s.TextColor(func() s.Color { return a.pal().faint }),
										s.Shrink(0),
									)
								})
							})
					},
				)
			})
		})
	})
}

func (a *app) commitComposerView() {
	mod := primaryMod()
	commitLabel := func() string {
		if a.commitAmend.Get() {
			return locales.AmendCommit()
		}
		st := a.status.Get()
		if st.Detached || st.Branch == "" {
			return locales.CommitToDetached()
		}
		return locales.CommitTo(st.Branch)
	}
	cmdEnterHint := "⌘↵"
	if !isMac() {
		cmdEnterHint = "Ctrl↵"
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Shrink(0),
		s.Background(func() s.Color {
			p := a.pal()
			switch {
			case p.commitCard:
				return p.list
			case p.recessedCommit:
				return p.well
			default:
				return p.card
			}
		}),
		s.BorderWidth(0),
		s.When(func() bool { return !a.pal().commitCard }, s.BorderWidth(1, 0, 0, 0)),
		s.BorderColor(func() s.Color {
			if a.pal().recessedCommit {
				return a.pal().hair2
			}
			return a.pal().hair
		}),
	).Children(func() {
		a.commitPrefixHintsView()

		// Unified outer spacing: Frost & Graphite float an elevated composer card; Ink & Grove stay flush/recessed.
		ui.Box().Style(
			s.Width(s.Fill),
			s.Padding(func() s.Edges {
				if a.pal().commitCard {
					return s.Edges{Top: 6, Right: 10, Bottom: 10, Left: 10}
				}
				return s.Edges{}
			}),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Overflow(s.Clip),
				s.Radius(func() float32 {
					p := a.pal()
					switch {
					case p.floatingIsland:
						return 11
					case p.commitCard:
						return 9
					default:
						return 0
					}
				}),
				s.Background(func() s.Color {
					p := a.pal()
					switch {
					case p.commitCard:
						return p.sheet
					case p.recessedCommit:
						return p.well
					default:
						return p.card
					}
				}),
				s.BorderWidth(func() float32 {
					if a.pal().commitCard {
						return 1
					}
					return 0
				}),
				s.BorderColor(func() s.Color { return a.pal().hair }),
				s.Shadow(func() []s.BoxShadow {
					if a.pal().commitCard {
						return a.pal().composerShadow()
					}
					return nil
				}),
			).Children(func() {
				// Ink: Swiss uppercase COMMIT eyebrow + inline [x] Amend toggle.
				ui.Show(func() bool { return a.pal().sharpStyle }, func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(10, 12, 2, 12),
						s.Align(s.Center),
					).Children(func() {
						ui.Text(locales.CommitSection).Style(
							s.FontSize(9.5),
							s.FontWeight(s.Semibold),
							s.LetterSpacing(0.9),
							s.TextColor(func() s.Color { return a.pal().faint }),
						)
						ui.Spacer()
						ui.Show(func() bool { return !a.status.Get().Unborn }, func() {
							ui.Button("").
								Label(locales.Amend).
								Style(stGhostBtn, s.Height(20), s.Padding(0, 4)).
								OnClick(a.toggleAmend).
								Children(func() {
									ui.Text(func() string {
										mark := " "
										if a.commitAmend.Get() {
											mark = "×"
										}
										return fmt.Sprintf("[%s] %s", mark, locales.Amend())
									}).Style(
										stMonoSmall,
										s.FontSize(10.5),
										s.TextColor(func() s.Color {
											if a.commitAmend.Get() {
												return a.pal().brand
											}
											return s.Palette.TextMuted
										}),
									)
								})
						})
					})
				})

				// Borderless summary input + character counter.
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(func() s.Edges {
						if a.pal().sharpStyle {
							return s.Edges{Top: 2, Right: 10, Bottom: 4, Left: 10}
						}
						return s.Edges{Top: 6, Right: 10, Bottom: 2, Left: 10}
					}),
					s.Gap(6),
					s.Align(s.Center),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(func() s.Color { return a.pal().hair2 }),
				).Children(func() {
					summaryInput := ui.TextInput(a.commitSummary)
					a.summaryInput = summaryInput
					summaryInput.
						Placeholder(locales.SummaryPlaceholder).
						OnChange(func() { a.commitHintIdx.Set(0) }).
						OnTextKey(func(k ui.TextKey) bool {
							if k.Key == ui.KeyEnter && (k.Mods&mod) != 0 {
								a.commit()
								return true
							}
							cur := k.Text()
							matches := a.activeCommitHintsFor(cur)
							if len(matches) == 0 {
								return false
							}
							idx := a.commitHintIdx.Peek()
							if idx < 0 || idx >= len(matches) {
								idx = 0
							}
							switch {
							case k.Key == ui.KeyTab && k.Mods == 0:
								a.applyCommitPrefix(matches[idx].key)
								return true
							case k.Key == ui.KeyDown && k.Mods == 0:
								a.commitHintIdx.Set((idx + 1) % len(matches))
								return true
							case k.Key == ui.KeyUp && k.Mods == 0:
								a.commitHintIdx.Set((idx - 1 + len(matches)) % len(matches))
								return true
							case k.Key == ui.KeyEscape && k.Mods == 0:
								a.commitHintDismissed.Set(cur)
								return true
							default:
								return false
							}
						}).
						Label(locales.SummaryPlaceholder).
						Key("commit-summary").
						Ref(&a.summaryEl).
						Style(
							stGrowRow,
							s.Height(28),
							s.FontSize(12.5),
							s.FontWeight(s.Medium),
							s.BorderWidth(0),
							s.Background(s.Transparent),
							s.Padding(0, 2),
						)
					ui.Show(func() bool {
						n := len([]rune(a.commitSummary.Get()))
						return n > 50 || (a.pal().commandTitlebar && n > 0)
					}, func() {
						ui.Text(func() string {
							n := len([]rune(a.commitSummary.Get()))
							if a.pal().commandTitlebar {
								return fmt.Sprintf("%d/50", n)
							}
							return strconv.Itoa(n)
						}).Style(
							stMonoSmall,
							s.FontSize(10),
							s.TextColor(func() s.Color {
								if len([]rune(a.commitSummary.Get())) > 50 {
									return s.Palette.Warning
								}
								return a.pal().faint
							}),
							s.Shrink(0),
						)
					})
				})

				// Quiet borderless description area (Cmd/Ctrl+Enter commits).
				ui.Box().Style(s.Width(s.Fill), s.Padding(4, 10, 6, 10)).Children(func() {
					ui.TextArea(a.commitDesc).
						Placeholder(locales.DescriptionPlaceholder).
						Lines(2, 4).
						Label(locales.DescriptionPlaceholder).
						OnKey(func(ev ui.KeyEvent) bool {
							if ev.Key == ui.KeyEnter && (ev.Mods&mod) != 0 {
								a.commit()
								return true
							}
							return false
						}).
						Style(
							s.Width(s.Fill),
							s.MinHeight(46),
							s.MaxHeight(104),
							s.FontSize(12),
							s.BorderWidth(0),
							s.Background(s.Transparent),
							s.Padding(2),
						)
				})

				// Footer action bar: Ink uses full-width sharp CTA; Frost/Graphite/Grove embed Amend + compact CTA.
				ui.Show(
					func() bool { return a.pal().sharpStyle },
					func() {
						ui.Box().Style(s.Width(s.Fill), s.Padding(4, 12, 12, 12)).Children(func() {
							ui.Button("").
								Key("commit-button").
								Label(commitLabel).
								Disabled(func() bool { return !a.canCommit() }).
								Style(stPrimaryBtn, s.Width(s.Fill), s.Height(30), s.Radius(4), s.Padding(0, 11)).
								OnClick(a.commit).
								Children(func() {
									ui.Show(a.busy, func() { ui.Spinner().Style(s.Width(12), s.Height(12)) })
									ui.Text(commitLabel).Style(stGrowRow, s.FontSize(12), s.FontWeight(s.Medium), s.SingleLine(true), s.TextAlign(s.Start))
									ui.Text(cmdEnterHint).Style(stMonoSmall, s.FontSize(10.5), s.Opacity(0.75), s.Shrink(0))
								})
						})
					},
					func() {
						ui.Row().Style(
							s.Width(s.Fill),
							s.Padding(7, 10),
							s.Gap(8),
							s.Align(s.Center),
							s.Background(func() s.Color {
								if a.pal().commitCard {
									return a.pal().well
								}
								return s.Transparent
							}),
							s.BorderWidth(1, 0, 0, 0),
							s.When(func() bool { return a.pal().recessedCommit }, s.BorderWidth(0)),
							s.BorderColor(func() s.Color { return a.pal().hair2 }),
						).Children(func() {
							ui.Show(func() bool { return !a.status.Get().Unborn }, func() {
								ui.ButtonBase().
									Label(locales.Amend).
									Style(
										s.Height(24),
										s.Padding(0, 8),
										s.Radius(func() float32 {
											if a.pal().recessedCommit {
												return 999
											}
											return 6
										}),
										stCenter,
										s.Cursor(s.CursorPointer),
										s.BorderWidth(1),
										s.BorderColor(func() s.Color {
											if a.commitAmend.Get() {
												return s.Transparent
											}
											return a.pal().hair
										}),
										s.Background(func() s.Color {
											if a.commitAmend.Get() {
												return a.pal().brandSoft
											}
											return s.Transparent
										}),
										s.TextColor(func() s.Color {
											if a.commitAmend.Get() {
												return a.pal().brand
											}
											return s.Palette.TextMuted
										}),
										s.Hover(s.Opacity(0.84)),
										s.Pressed(s.Opacity(0.72)),
									).
									OnClick(a.toggleAmend).
									Children(func() {
										ui.Text(locales.Amend).Style(s.FontSize(11), s.FontWeight(s.Medium), s.NoWrap(true))
									})
							})

							ui.Spacer()

							ui.Button("").
								Key("commit-button").
								Label(commitLabel).
								Disabled(func() bool { return !a.canCommit() }).
								Style(
									stPrimaryBtn,
									s.Height(27),
									s.Padding(0, 11),
									s.Radius(func() float32 {
										if a.pal().recessedCommit {
											return 999
										}
										return 7
									}),
								).
								OnClick(a.commit).
								Children(func() {
									ui.Show(a.busy, func() { ui.Spinner().Style(s.Width(12), s.Height(12)) })
									ui.Text(func() string {
										if a.commitAmend.Get() {
											return locales.AmendCommit()
										}
										return locales.CommitShort()
									}).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.NoWrap(true))
									ui.Text(cmdEnterHint).Style(stMonoSmall, s.FontSize(10.5), s.Opacity(0.72), s.NoWrap(true))
								})
						})
					},
				)
			})
		})

		// Undo last commit bar (matching GitHub Desktop).
		ui.Show(func() bool {
			u := a.undoInfo.Get()
			return u != nil && u.repoPath == a.activePath.Get()
		}, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(8, 12),
				s.Gap(8),
				s.Align(s.Center),
				s.Background(func() s.Color { return a.pal().list }),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(func() s.Color { return a.pal().hair2 }),
			).Children(func() {
				ui.Column().Style(stGrowRow, s.Gap(1)).Children(func() {
					ui.Text(locales.Committed).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
					ui.Text(func() string {
						if u := a.undoInfo.Get(); u != nil {
							return u.summary
						}
						return ""
					}).Style(s.FontSize(12), s.TextColor(s.Palette.Text), s.SingleLine(true))
				})
				ui.Button("").
					Key("undo-commit").
					Label(locales.Undo).
					Disabled(a.busy).
					Style(stOutlineBtn, s.Height(25), s.Padding(0, 10), s.FontSize(11.5)).
					OnClick(a.undoLastCommit).
					Children(func() { ui.Text(locales.Undo) })
			})
		})
	})
}
