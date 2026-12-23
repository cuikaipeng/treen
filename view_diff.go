package main

import (
	"fmt"
	"path"
	"path/filepath"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/cuikaipeng/treen/internal/git"
	"github.com/cuikaipeng/treen/internal/github"
	"github.com/cuikaipeng/treen/locales"
)

func (a *app) workingDiffView() {
	ui.Show(
		func() bool { return a.selectedStash.Get() != "" },
		a.stashDetailView,
		func() {
			ui.Show(
				func() bool { return len(a.status.Get().Files) == 0 },
				a.cleanRepoView,
				func() {
					ui.Show(
						func() bool { return a.selectedFile.Get() == "" },
						func() {
							ui.Column().Style(stFill, stCenter).Children(func() {
								ui.Text(locales.SelectFileHint).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
							})
						},
						func() {
							a.workingDiffHeader()
							a.lineSelectionBar()
							a.diffBodyView(a.workDiff, a.workDiffErr, a.workDiffKey, a.workImgOld, a.workImgNew, func() *editor.DiffState { return a.workDiffState })
						},
					)
				},
			)
		},
	)
}

func (a *app) cleanRepoView() {
	ui.Column().Style(stFill, stCenter, s.Padding(32)).Children(func() {
		ui.Column().Style(s.MaxWidth(420), s.Gap(14), s.Align(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(42),
				s.Height(42),
				s.Radius(12),
				stCenter,
				s.Background(func() s.Color { return a.pal().addedBg }),
				s.TextColor(s.Palette.Success),
			).Children(func() {
				ui.Icon(icoCheck).Style(s.Width(20), s.Height(20))
			})

			ui.Column().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Text(locales.NoLocalChanges).Style(
					s.FontSize(20),
					s.FontWeight(s.Bold),
					s.LetterSpacing(-0.3),
					s.TextColor(s.Palette.Text),
				)
				ui.Text(func() string {
					return locales.NoLocalChangesHint(a.status.Get().DisplayBranch())
				}).Style(
					s.FontSize(13),
					s.TextColor(s.Palette.TextMuted),
					s.TextAlign(s.Center),
				)
			})

			ui.Show(func() bool {
				st := a.status.Get()
				return st.HasRemote && !st.Missing && (st.NeedsPublish() || st.Ahead > 0)
			}, func() {
				pushLabel := func() string {
					if a.syncBusy.Get() == "push" {
						return locales.Pushing()
					}
					st := a.status.Get()
					if st.NeedsPublish() {
						return locales.PublishBranch()
					}
					remote := st.RemoteName
					if remote == "" {
						remote = "origin"
					}
					return fmt.Sprintf("%s ↑%d", locales.PushOrigin(remote), st.Ahead)
				}
				ui.Button("").
					Key("clean-push-button").
					Label(pushLabel).
					Disabled(func() bool { return a.syncBusy.Get() != "" }).
					Style(stPillPrimary, s.Margin(4, 0, 0, 0)).
					OnClick(func() { a.push(a.status.Peek().NeedsPublish()) }).
					Children(func() {
						ui.Show(
							func() bool { return a.syncBusy.Get() == "push" },
							func() { ui.Spinner().Style(s.Width(13), s.Height(13)) },
							func() { ui.Icon(icoArrowUp).Style(stIcon14) },
						)
						ui.Text(pushLabel).Style(stTabular, s.NoWrap(true))
					})
			})

			ui.Row().Style(s.Gap(8), s.Margin(6, 0, 0, 0), s.Align(s.Center)).Children(func() {
				ui.Button("").
					Style(stPillBtn).
					OnClick(func() { a.openEditorFor(a.activePath.Peek()) }).
					Children(func() {
						ui.Icon(icoCode).Style(stIcon14)
						ui.Text(locales.OpenInEditor)
					})
				ui.Button("").
					Style(stPillBtn).
					OnClick(func() { a.openTerminalFor(a.activePath.Peek()) }).
					Children(func() {
						ui.Icon(icoTerminal).Style(stIcon14)
						ui.Text(locales.OpenInTerminal)
					})
				ui.Show(func() bool { return a.status.Get().GitHubOwner != "" }, func() {
					ui.Button("").
						Style(stPillBtn).
						OnClick(func() {
							st := a.status.Peek()
							if st.GitHubOwner != "" {
								a.openURL(github.RepoURL(st.GitHubOwner, st.GitHubRepo))
							}
						}).
						Children(func() {
							ui.Icon(icoExternal).Style(stIcon14)
							ui.Text(locales.ViewOnGitHub)
						})
				})
			})
		})
	})
}

func (a *app) workingDiffHeader() {
	isConflicted := func() bool {
		f, ok := a.currentWorkingFile()
		return ok && f.Conflicted
	}
	isPartial := func() bool {
		f, ok := a.currentWorkingFile()
		return ok && f.PartiallyStaged()
	}
	isStagedOnly := func() bool {
		f, ok := a.currentWorkingFile()
		return ok && f.Staged && !f.Unstaged && !f.Conflicted
	}
	isImage := func() bool {
		d := a.workDiff.Get()
		return d != nil && d.Image
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(40),
		s.Shrink(0),
		s.Padding(0, 14),
		s.Gap(8),
		s.Align(s.Center),
		s.Background(func() s.Color { return a.pal().card }),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(func() s.Color { return a.pal().hair2 }),
	).Children(func() {
		ui.DynamicOn(func() git.FileStatus {
			if f, ok := a.currentWorkingFile(); ok {
				return f.Status
			}
			if d := a.workDiff.Get(); d != nil {
				return d.Status
			}
			return git.StatusModified
		}, func(st git.FileStatus) {
			a.statusBadge(st)
		})

		ui.Text(func() string {
			if d := a.workDiff.Get(); d != nil && d.OldPath != "" && d.OldPath != d.Path {
				return d.OldPath + " → " + d.Path
			}
			return a.selectedFile.Get()
		}).Style(
			stGrowRow,
			s.Font(monoFont),
			s.FontSize(12),
			s.FontWeight(s.Medium),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		)

		// Conflict resolution controls replace normal diff toolbar for unmerged files.
		ui.Show(isConflicted, func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Shrink(0)).Children(func() {
				ui.Show(func() bool {
					d := a.workDiff.Get()
					return d != nil && d.Conflicts > 0
				}, func() {
					ui.Text(func() string {
						if d := a.workDiff.Get(); d != nil {
							return locales.ConflictsCount(strconv.Itoa(d.Conflicts))
						}
						return ""
					}).Style(
						s.FontSize(11),
						s.FontWeight(s.Semibold),
						s.Padding(2, 7),
						s.Radius(999),
						s.Background(func() s.Color { return a.pal().delBg }),
						s.TextColor(s.Palette.Danger),
					)
				})
				ui.Button("").
					Key("resolve-ours").
					Disabled(a.busy).
					Style(stOutlineBtn, s.Height(25), s.Padding(0, 9), s.FontSize(11.5)).
					OnClick(func() { a.resolveConflict(a.selectedFile.Peek(), "ours") }).
					Children(func() { ui.Text(locales.UseOurs) })
				ui.Button("").
					Key("resolve-theirs").
					Disabled(a.busy).
					Style(stOutlineBtn, s.Height(25), s.Padding(0, 9), s.FontSize(11.5)).
					OnClick(func() { a.resolveConflict(a.selectedFile.Peek(), "theirs") }).
					Children(func() { ui.Text(locales.UseTheirs) })
				ui.Button("").
					Style(stPrimaryBtn, s.Height(25), s.Padding(0, 10), s.FontSize(11.5)).
					OnClick(func() {
						a.openEditorFor(filepath.Join(a.activePath.Peek(), filepath.FromSlash(a.selectedFile.Peek())))
					}).
					Children(func() {
						ui.Icon(icoCode).Style(stIcon12)
						ui.Text(locales.OpenInEditor)
					})
			})
		}, func() {
			// Partially staged scope switcher: Unstaged | Staged | All.
			ui.Show(isPartial, func() {
				ui.Row().Style(
					s.Padding(2),
					s.Radius(6),
					s.Gap(1),
					s.Shrink(0),
					s.Background(func() s.Color { return a.pal().pillBg }),
				).Children(func() {
					scopeBtn := func(sc git.DiffScope, label func() string) {
						active := func() bool { return a.diffScope.Get() == sc }
						ui.ButtonBase().
							Key("scope-" + string(sc)).
							Style(
								s.Height(22),
								s.Padding(0, 7),
								s.Radius(4),
								s.BorderWidth(0),
								stCenter,
								s.Cursor(s.CursorPointer),
								s.Background(func() s.Color {
									if active() {
										return a.pal().pillActive
									}
									return s.Transparent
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
							OnClick(func() { a.setDiffScope(sc) }).
							Children(func() { ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium), s.NoWrap(true)) })
					}
					scopeBtn(git.ScopeUnstaged, locales.DiffScopeUnstaged)
					scopeBtn(git.ScopeStaged, locales.DiffScopeStaged)
					scopeBtn(git.ScopeAll, locales.DiffScopeAll)
				})
			})

			ui.Show(isStagedOnly, func() {
				ui.Text(locales.StagedChange).Style(
					s.FontSize(10.5),
					s.FontWeight(s.Semibold),
					s.Padding(2, 6),
					s.Radius(999),
					s.Shrink(0),
					s.Background(func() s.Color { return a.pal().addedBg }),
					s.TextColor(s.Palette.Success),
				)
			})

			a.diffStatsView(a.workDiff)

			ui.Show(isImage, a.imageControlsView, a.diffControlsView)

			ui.Button("").
				Label(locales.Discard).
				Tooltip(locales.DiscardChanges).
				Style(stDangerGhost, s.Height(26), s.Shrink(0)).
				OnClick(func() {
					if f, ok := a.currentWorkingFilePeek(); ok {
						a.discardAlert.Set(&discardTarget{file: f})
					}
				}).
				Children(func() {
					ui.Icon(icoTrash).Style(stIcon12)
					ui.Text(locales.Discard).Style(s.FontSize(11.5))
				})
		})
	})
}

func (a *app) lineSelectionBar() {
	ui.Show(a.hasLineSelection, func() {
		countStr := func() string {
			r := a.selectedLineRange.Get()
			n := r.End - r.Start + 1
			if n < 0 {
				n = -n + 2
			}
			return strconv.Itoa(max(n, 1))
		}
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(34),
			s.Shrink(0),
			s.Padding(0, 14),
			s.Gap(8),
			s.Align(s.Center),
			s.Background(func() s.Color { return a.pal().list }),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(func() s.Color { return a.pal().hair2 }),
		).Children(func() {
			ui.Text(func() string { return locales.LinesSelected(countStr()) }).Style(
				s.FontSize(12),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
			)
			ui.Spacer()
			ui.Show(func() bool { return a.diffScope.Get() == git.ScopeUnstaged }, func() {
				ui.Button("").
					Key("stage-selected-lines").
					Style(stPrimaryBtn, s.Height(24), s.Padding(0, 10), s.FontSize(11.5)).
					OnClick(func() { a.applySelectedLines("stage") }).
					Children(func() { ui.Text(func() string { return locales.StageLines(countStr()) }) })
			})
			ui.Show(func() bool { return a.diffScope.Get() == git.ScopeStaged }, func() {
				ui.Button("").
					Key("unstage-selected-lines").
					Style(stPrimaryBtn, s.Height(24), s.Padding(0, 10), s.FontSize(11.5)).
					OnClick(func() { a.applySelectedLines("unstage") }).
					Children(func() { ui.Text(func() string { return locales.UnstageLines(countStr()) }) })
			})
			ui.Show(func() bool {
				sc := a.diffScope.Get()
				return sc == git.ScopeUnstaged || sc == git.ScopeAll
			}, func() {
				ui.Button("").
					Key("discard-selected-lines").
					Style(stDangerGhost, s.Height(24), s.Padding(0, 9), s.FontSize(11.5)).
					OnClick(func() { a.applySelectedLines("discard") }).
					Children(func() { ui.Text(func() string { return locales.DiscardLines(countStr()) }) })
			})
			ui.Button("").
				Style(stGhostBtn, s.Height(24), s.Padding(0, 8), s.FontSize(11.5), s.TextColor(s.Palette.TextMuted)).
				OnClick(a.clearLineSelection).
				Children(func() { ui.Text(locales.ClearSelection) })
		})
	})
}

func (a *app) diffStatsView(sig *ui.Signal[*git.FileDiff]) {
	showStats := func() bool {
		d := sig.Get()
		return d != nil && !d.Binary && !d.TooLarge && !d.Image && (d.Additions > 0 || d.Deletions > 0)
	}
	ui.Show(showStats, func() {
		ui.Row().Style(s.Gap(5), s.Align(s.Center), s.Shrink(0), s.Margin(0, 4, 0, 0)).Children(func() {
			ui.Show(func() bool {
				d := sig.Get()
				return d != nil && d.Additions > 0
			}, func() {
				ui.Text(func() string {
					if d := sig.Get(); d != nil {
						return fmt.Sprintf("+%d", d.Additions)
					}
					return ""
				}).Style(stMonoSmall, s.FontWeight(s.Semibold), s.TextColor(s.Palette.Success))
			})
			ui.Show(func() bool {
				d := sig.Get()
				return d != nil && d.Deletions > 0
			}, func() {
				ui.Text(func() string {
					if d := sig.Get(); d != nil {
						return fmt.Sprintf("−%d", d.Deletions)
					}
					return ""
				}).Style(stMonoSmall, s.FontWeight(s.Semibold), s.TextColor(s.Palette.Danger))
			})
			// 5-pip GitHub-style proportional diffstat blocks.
			ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Margin(0, 0, 0, 2)).Children(func() {
				for idx := range 5 {
					i := idx
					ui.Box().Style(
						s.Width(6),
						s.Height(6),
						s.Radius(1.5),
						s.Background(func() s.Color {
							d := sig.Get()
							if d == nil {
								return a.pal().pillBg
							}
							addPips, delPips := diffStatPips(d.Additions, d.Deletions)
							switch {
							case i < addPips:
								return s.Palette.Success
							case i < addPips+delPips:
								return s.Palette.Danger
							default:
								return a.pal().pillBg
							}
						}),
					)
				}
			})
		})
	})
}

func diffStatPips(add, del int) (int, int) {
	total := add + del
	if total <= 0 {
		return 0, 0
	}
	addN := (add*5 + total/2) / total
	if add > 0 && addN == 0 {
		addN = 1
	}
	if del > 0 && addN == 5 {
		addN = 4
	}
	delN := 0
	if del > 0 {
		delN = min(5-addN, max(1, (del*5+total/2)/total))
	}
	return addN, delN
}

func (a *app) diffControlsView() {
	ui.Row().Style(
		s.Gap(4),
		s.Align(s.Center),
		s.Shrink(0),
	).Children(func() {
		ui.Row().Style(
			s.Padding(2),
			s.Radius(func() float32 {
				p := a.pal()
				switch {
				case p.twinCards:
					return 999
				case p.sharpStyle:
					return 4
				default:
					return 7
				}
			}),
			s.Gap(1),
			s.Background(func() s.Color { return a.pal().pillBg }),
		).Children(func() {
			layoutBtn := func(mode string, icon *ui.SVG, label func() string) {
				active := func() bool { return a.diffLayout.Get() == mode }
				ui.ButtonBase().
					Key("diff-layout-" + mode).
					Label(label).
					Tooltip(label).
					Style(
						s.Height(22),
						s.Padding(0, 7),
						s.Radius(func() float32 {
							p := a.pal()
							switch {
							case p.twinCards:
								return 999
							case p.sharpStyle:
								return 3
							default:
								return 5
							}
						}),
						s.BorderWidth(0),
						s.Gap(4),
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
					OnClick(func() { a.setDiffLayout(mode) }).
					Children(func() {
						ui.Icon(icon).Style(stIcon12)
						ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium))
					})
			}
			layoutBtn("unified", icoUnified, locales.Unified)
			layoutBtn("split", icoSplit, locales.Split)
		})

		ui.Button("").
			Key("diff-wrap").
			Label(locales.Wrap).
			Tooltip(locales.Wrap).
			Style(
				stIconBtn,
				s.Width(26),
				s.Height(26),
				s.When(a.diffWrap, s.Background(ghostHoverColor), s.TextColor(s.Palette.Text)),
			).
			OnClick(a.toggleDiffWrap).
			Children(func() { ui.Icon(icoWrap).Style(stIcon13) })
	})
}

func (a *app) imageControlsView() {
	ui.Row().Style(
		s.Padding(2),
		s.Radius(6),
		s.Gap(1),
		s.Shrink(0),
		s.Background(func() s.Color { return a.pal().pillBg }),
	).Children(func() {
		modeBtn := func(mode string, label func() string) {
			active := func() bool { return a.imageMode.Get() == mode }
			ui.ButtonBase().
				Key("img-mode-" + mode).
				Style(
					s.Height(22),
					s.Padding(0, 8),
					s.Radius(4),
					s.BorderWidth(0),
					stCenter,
					s.Cursor(s.CursorPointer),
					s.Background(func() s.Color {
						if active() {
							return a.pal().pillActive
						}
						return s.Transparent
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
				OnClick(func() { a.imageMode.Set(mode) }).
				Children(func() { ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium)) })
		}
		modeBtn("2up", locales.ImageTwoUp)
		modeBtn("single", locales.ImageSingle)
	})
}

func (a *app) diffBodyView(
	diffSig *ui.Signal[*git.FileDiff],
	errSig *ui.Signal[string],
	keySig *ui.Signal[string],
	imgOldSig, imgNewSig *ui.Signal[*decodedImage],
	getState func() *editor.DiffState,
) {
	ui.Column().Style(stGrow, s.Width(s.Fill)).Children(func() {
		ui.Show(
			func() bool { return errSig.Get() != "" },
			func() {
				ui.Column().Style(stFill, stCenter, s.Padding(24)).Children(func() {
					ui.Text(errSig).Style(s.FontSize(12.5), s.TextColor(s.Palette.Danger), s.TextAlign(s.Center), s.MaxWidth(420))
				})
			},
			func() {
				ui.Show(
					func() bool {
						d := diffSig.Get()
						return d != nil && d.Image
					},
					func() { a.imageDiffView(imgOldSig, imgNewSig) },
					func() {
						ui.Show(
							func() bool {
								d := diffSig.Get()
								return d != nil && (d.Binary || d.TooLarge)
							},
							func() {
								ui.Column().Style(stFill, stCenter, s.Padding(24), s.Gap(8)).Children(func() {
									ui.Text(func() string {
										if d := diffSig.Get(); d != nil && d.TooLarge {
											return locales.LargeFile()
										}
										return locales.BinaryFile()
									}).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
									ui.Text(func() string {
										d := diffSig.Get()
										if d == nil {
											return ""
										}
										if d.TooLarge {
											return locales.LargeFileHint(formatBytes(d.Size))
										}
										return locales.BinaryFileHint(formatBytes(d.Size))
									}).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
									ui.Button("").
										Style(stOutlineBtn, s.Margin(6, 0, 0, 0)).
										OnClick(func() {
											if d := diffSig.Peek(); d != nil {
												a.revealPath(filepath.Join(a.activePath.Peek(), filepath.FromSlash(d.Path)))
											}
										}).
										Children(func() { ui.Text(locales.RevealInFolder) })
								})
							},
							func() {
								ui.Show(
									func() bool {
										d := diffSig.Get()
										return d != nil && d.OldText == "" && d.NewText == ""
									},
									func() {
										ui.Column().Style(stFill, stCenter).Children(func() {
											ui.Text(locales.EmptyFile).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
										})
									},
									func() {
										ui.Box().Style(
											stGrow,
											s.Width(s.Fill),
											s.Padding(func() s.Edges {
												if a.pal().framedDiff {
													return s.Edges{Top: 10, Right: 10, Bottom: 10, Left: 10}
												}
												return s.Edges{}
											}),
										).Children(func() {
											ui.Column().Style(
												stFill,
												s.Overflow(s.Clip),
												s.Radius(func() float32 {
													if a.pal().framedDiff {
														return 9
													}
													return 0
												}),
												s.BorderWidth(func() float32 {
													if a.pal().framedDiff {
														return 1
													}
													return 0
												}),
												s.BorderColor(func() s.Color { return a.pal().hair }),
											).Children(func() {
												ui.DynamicOn(keySig.Get, func(k string) {
													st := getState()
													if k == "" || st == nil {
														return
													}
													editor.DiffView(st).Style(stGrow, s.Width(s.Fill), s.Height(s.Fill))
												})
											})
										})
									},
								)
							},
						)
					},
				)
			},
		)
	})
}

func (a *app) imageDiffView(oldSig, newSig *ui.Signal[*decodedImage]) {
	imgCard := func(label func() string, accent s.Color, bg func() s.Color, sig *ui.Signal[*decodedImage]) {
		ui.Column().Style(
			stGrowRow,
			s.Gap(8),
			s.Align(s.Stretch),
			s.MaxWidth(520),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(label).Style(
					s.FontSize(11),
					s.FontWeight(s.Semibold),
					s.Padding(2, 7),
					s.Radius(999),
					s.Background(bg),
					s.TextColor(accent),
				)
				ui.Spacer()
				ui.Text(func() string {
					im := sig.Get()
					if im == nil {
						return ""
					}
					if im.valid && im.width > 0 {
						return fmt.Sprintf("%d × %d · %s", im.width, im.height, formatBytes(im.size))
					}
					return formatBytes(im.size)
				}).Style(stMonoSmall, s.TextColor(s.Palette.TextMuted))
			})
			ui.Box().Style(
				s.Width(s.Fill),
				s.MinHeight(240),
				s.MaxHeight(460),
				s.Padding(16),
				s.Radius(10),
				stCenter,
				s.BorderWidth(1),
				s.BorderColor(func() s.Color { return a.pal().hair }),
				s.Background(func() s.Color { return a.pal().list }),
			).Children(func() {
				ui.Show(
					func() bool {
						im := sig.Get()
						return im != nil && im.valid
					},
					func() {
						ui.Image(func() ui.ImageSource {
							if im := sig.Get(); im != nil && im.valid {
								return im.src
							}
							return nil
						}).Fit(ui.Contain).Style(s.MaxWidth(s.Fill), s.MaxHeight(420), s.Radius(4))
					},
					func() {
						ui.Column().Style(stCenter, s.Gap(6)).Children(func() {
							ui.Icon(icoImage).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.TextMuted))
							ui.Text(locales.ImageDecodeError).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						})
					},
				)
			})
		})
	}

	ui.ScrollView().Style(stFill).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinHeight(s.Fill),
			s.Padding(28),
			s.Gap(20),
			s.Align(s.Center),
			s.Justify(s.Center),
		).Children(func() {
			ui.Show(func() bool {
				return oldSig.Get() != nil && (a.imageMode.Get() == "2up" || newSig.Get() == nil)
			}, func() {
				imgCard(func() string {
					if newSig.Get() == nil {
						return locales.ImageDeleted()
					}
					return locales.ImageBefore()
				}, s.Palette.Danger, func() s.Color { return a.pal().delBg }, oldSig)
			})
			ui.Show(func() bool { return newSig.Get() != nil }, func() {
				imgCard(func() string {
					if oldSig.Get() == nil {
						return locales.ImageAdded()
					}
					return locales.ImageAfter()
				}, s.Palette.Success, func() s.Color { return a.pal().addedBg }, newSig)
			})
		})
	})
}

func (a *app) stashDetailView() {
	ui.Column().Style(stFill).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Shrink(0),
			s.Padding(12, 16),
			s.Gap(10),
			s.Align(s.Center),
			s.Background(func() s.Color { return a.pal().card }),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(func() s.Color { return a.pal().hair }),
		).Children(func() {
			ui.Icon(icoArchive).Style(stIcon16, s.TextColor(s.Palette.Warning), s.Shrink(0))
			ui.Column().Style(stGrowRow, s.Gap(2)).Children(func() {
				ui.Text(func() string {
					if e := a.currentStashEntry(); e != nil {
						return e.Message
					}
					return a.selectedStash.Get()
				}).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
				ui.Text(func() string {
					return fmt.Sprintf("%s · %s", a.selectedStash.Get(), locales.ChangedFiles(len(a.stashFiles.Get())))
				}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
			})
			ui.Button("").
				Key("stash-restore").
				Disabled(a.busy).
				Style(stPrimaryBtn, s.Height(28), s.Padding(0, 11), s.FontSize(12)).
				OnClick(func() { a.popStashRef(a.selectedStash.Peek()) }).
				Children(func() { ui.Text(locales.RestoreStash) })
			ui.Button("").
				Key("stash-apply").
				Disabled(a.busy).
				Style(stOutlineBtn, s.Height(28), s.Padding(0, 10), s.FontSize(12)).
				OnClick(func() { a.applyStashRef(a.selectedStash.Peek()) }).
				Children(func() { ui.Text(locales.ApplyStash) })
			ui.Button("").
				Key("stash-drop").
				Disabled(a.busy).
				Style(stDangerGhost, s.Height(28), s.Padding(0, 9), s.FontSize(12)).
				OnClick(func() { a.dropStashTarget.Set(a.selectedStash.Peek()) }).
				Children(func() {
					ui.Icon(icoTrash).Style(stIcon12)
					ui.Text(locales.DropStash)
				})
			ui.Button("").
				Label(locales.Close).
				Style(stIconBtn).
				OnClick(a.closeStashView).
				Children(func() { ui.Icon(icoClose).Style(stIcon14) })
		})

		ui.Split(a.stashFilesWidth, func() {
			a.compactFilesListView(a.stashFiles, a.selectedSFile, func(f git.ChangedFile) {
				a.selectStashFile(a.selectedStash.Peek(), f)
			})
		}, func() {
			ui.Column().Style(stFill).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Height(36),
					s.Shrink(0),
					s.Padding(0, 12),
					s.Gap(8),
					s.Align(s.Center),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(func() s.Color { return a.pal().hair2 }),
				).Children(func() {
					ui.Text(a.selectedSFile).Style(stGrowRow, s.Font(monoFont), s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
					a.diffStatsView(a.stashDiff)
					ui.Show(func() bool { d := a.stashDiff.Get(); return d != nil && d.Image }, a.imageControlsView, a.diffControlsView)
				})
				a.diffBodyView(a.stashDiff, a.stashDiffErr, a.stashDiffKey, a.stashImgOld, a.stashImgNew, func() *editor.DiffState { return a.stashDiffState })
			})
		}).Gap(0).Reset(220).Limits(ui.SplitLimits{FirstMin: 160, FirstMax: 380}).Style(stGrow, s.Width(s.Fill))
	})
}

func (a *app) historyDetailView() {
	ui.Show(
		func() bool { return a.selectedCommit.Get() == "" },
		func() {
			ui.Column().Style(stFill, stCenter).Children(func() {
				ui.Text(locales.SelectCommitHint).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			})
		},
		func() {
			// Commit header metadata.
			ui.Column().Style(
				s.Width(s.Fill),
				s.Shrink(0),
				s.Padding(14, 18),
				s.Gap(6),
				s.Background(func() s.Color { return a.pal().card }),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(func() s.Color { return a.pal().hair }),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
					ui.Text(func() string {
						if c := a.currentCommit(); c != nil {
							return c.Subject
						}
						return ""
					}).Style(
						stGrowRow,
						s.FontSize(15.5),
						s.FontWeight(s.Semibold),
						s.LetterSpacing(-0.2),
						s.TextColor(s.Palette.Text),
					)
					ui.Button("").
						Label(locales.NewTag).
						Tooltip(locales.NewTag).
						Style(stOutlineBtn, s.Height(26), s.Padding(0, 9), s.FontSize(11.5), s.Shrink(0)).
						OnClick(func() { a.openNewTagDialog(a.selectedCommit.Peek()) }).
						Children(func() {
							ui.Icon(icoTag).Style(stIcon12)
							ui.Text(locales.NewTag)
						})
					ui.Show(func() bool { return a.status.Get().GitHubOwner != "" }, func() {
						ui.Button("").
							Style(stOutlineBtn, s.Height(26), s.Padding(0, 10), s.FontSize(11.5), s.Shrink(0)).
							OnClick(func() {
								st := a.status.Peek()
								if c := a.selectedCommit.Peek(); st.GitHubOwner != "" && c != "" {
									a.openURL(github.CommitURL(st.GitHubOwner, st.GitHubRepo, c))
								}
							}).
							Children(func() {
								ui.Icon(icoExternal).Style(stIcon12)
								ui.Text(locales.ViewOnGitHub)
							})
					})
				})

				ui.Show(func() bool {
					c := a.currentCommit()
					return c != nil && c.Body != ""
				}, func() {
					ui.Text(func() string {
						if c := a.currentCommit(); c != nil {
							return c.Body
						}
						return ""
					}).Style(
						s.FontSize(12.5),
						s.LineHeight(1.45),
						s.TextColor(s.Palette.TextMuted),
						s.MaxLines(6),
					)
				})

				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Margin(2, 0, 0, 0)).Children(func() {
					ui.Text(func() string {
						if c := a.currentCommit(); c != nil {
							return c.Author
						}
						return ""
					}).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))

					ui.Text("·").Style(s.FontSize(12), s.TextColor(func() s.Color { return a.pal().faint }))

					ui.Text(func() string {
						if c := a.currentCommit(); c != nil {
							return c.Date.Format("2006-01-02 15:04")
						}
						return ""
					}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

					ui.Text("·").Style(s.FontSize(12), s.TextColor(func() s.Color { return a.pal().faint }))

					ui.Button("").
						Tooltip(locales.CopySHA).
						Style(
							stGhostBtn,
							s.Padding(2, 6),
							s.Radius(5),
							s.Background(func() s.Color { return a.pal().pillBg }),
						).
						OnClick(func() { a.copyText(a.selectedCommit.Peek()) }).
						Children(func() {
							ui.Text(func() string {
								if c := a.currentCommit(); c != nil {
									return c.ShortHash
								}
								return ""
							}).Style(stMonoSmall, s.TextColor(s.Palette.TextMuted))
							ui.Icon(icoCopy).Style(s.Width(10.5), s.Height(10.5), s.TextColor(s.Palette.TextMuted))
						})

					// Render tags attached to this commit.
					ui.For(func() []string {
						if c := a.currentCommit(); c != nil {
							return c.Tags
						}
						return nil
					}, func(t string) string { return t }, func(tag string) {
						a.tagPill(tag)
					})

					ui.Spacer()
					ui.Text(func() string {
						return locales.ChangedFiles(len(a.commitFiles.Get()))
					}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
				})
			})

			// Split: commit files list | file diff viewer.
			ui.Split(a.historyFilesWidth, func() {
				a.compactFilesListView(a.commitFiles, a.selectedHFile, func(f git.ChangedFile) {
					a.selectHistoryFile(a.selectedCommit.Peek(), f)
				})
			}, a.historyFileDiffView).
				Gap(0).
				Reset(224).
				Limits(ui.SplitLimits{FirstMin: 160, FirstMax: 380}).
				Style(stGrow, s.Width(s.Fill))
		},
	)
}

func (a *app) tagPill(name string) {
	ui.Row().Style(
		s.Gap(3),
		s.Align(s.Center),
		s.Padding(1.5, 6),
		s.Radius(4),
		s.Shrink(0),
		s.Background(func() s.Color { return a.pal().addedBg }),
	).Children(func() {
		ui.Icon(icoTag).Style(s.Width(9.5), s.Height(9.5), s.TextColor(s.Palette.Success), s.Shrink(0))
		ui.Text(name).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Success), s.NoWrap(true))
	})
}

func (a *app) compactFilesListView(filesSig *ui.Signal[[]git.ChangedFile], selSig *ui.Signal[string], onPick func(git.ChangedFile)) {
	ui.Column().Style(
		stFill,
		s.Background(func() s.Color { return a.pal().list }),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(func() s.Color { return a.pal().hair2 }),
	).Children(func() {
		ui.List(filesSig, func(f git.ChangedFile) string { return f.Path }, func(f git.ChangedFile, r ui.ListRow) {
			selected := func() bool { return selSig.Get() == f.Path }
			base := path.Base(f.Path)
			dir := path.Dir(f.Path)
			if dir == "." {
				dir = ""
			}
			ui.Row().Tooltip(f.Path).Style(
				s.Width(s.Fill),
				s.Height(40),
				s.Padding(0, 10, 0, 0),
				s.Gap(6),
				s.Align(s.Center),
				s.Overflow(s.Clip),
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
			).OnClick(func() { onPick(f) }).Children(func() {
				ui.Box().Style(
					s.Width(2.5),
					s.Height(s.Fill),
					s.Shrink(0),
					s.Margin(0, 1.5, 0, 0),
					s.Background(func() s.Color {
						if selected() {
							return s.Palette.Accent
						}
						return s.Transparent
					}),
				)
				ui.Column().Style(stGrowRow, s.Gap(1), s.Overflow(s.Clip)).Children(func() {
					ui.Text(base).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true))
					if dir != "" {
						ui.Text(dir).Style(s.FontSize(10.5), s.TextColor(func() s.Color { return a.pal().faint }), s.SingleLine(true))
					}
				})
				a.statusBadge(f.Status)
			})
		}).RowHeight(40).RowLabel(func(f git.ChangedFile) string { return f.Path }).KeepOffset(true).Style(stGrow, s.Width(s.Fill))
	})
}

func (a *app) historyFileDiffView() {
	ui.Column().Style(stFill).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(36),
			s.Shrink(0),
			s.Padding(0, 12),
			s.Gap(8),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(func() s.Color { return a.pal().hair2 }),
		).Children(func() {
			ui.Text(func() string {
				if d := a.histDiff.Get(); d != nil && d.OldPath != "" && d.OldPath != d.Path {
					return d.OldPath + " → " + d.Path
				}
				return a.selectedHFile.Get()
			}).Style(stGrowRow, s.Font(monoFont), s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
			a.diffStatsView(a.histDiff)
			ui.Show(func() bool { d := a.histDiff.Get(); return d != nil && d.Image }, a.imageControlsView, a.diffControlsView)
		})
		a.diffBodyView(a.histDiff, a.histDiffErr, a.histDiffKey, a.histImgOld, a.histImgNew, func() *editor.DiffState { return a.histDiffState })
	})
}
