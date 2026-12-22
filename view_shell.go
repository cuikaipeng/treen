package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/treen/internal/git"
	"github.com/cuikaipeng/treen/internal/github"
	"github.com/cuikaipeng/treen/locales"
)

const (
	sidebarDefaultWidth float32 = 228
	sidebarMinWidth     float32 = 192
	sidebarMaxWidth     float32 = 360
)

func (a *app) sidebarProgress() float32 {
	if a.sidebarOpen != nil {
		p := a.sidebarOpen.Get()
		if p < 0 {
			return 0
		}
		if p > 1 {
			return 1
		}
		return p
	}
	if a.sidebarCollapsed.Get() {
		return 0
	}
	return 1
}

func (a *app) clampedSidebarWidth() float32 {
	w := a.sidebarWidth.Get()
	if w < sidebarMinWidth {
		return sidebarMinWidth
	}
	if w > sidebarMaxWidth {
		return sidebarMaxWidth
	}
	return w
}

func (a *app) currentSidebarWidth() float32 {
	return a.clampedSidebarWidth() * a.sidebarProgress()
}

func (a *app) mainAreaLeftPad() float32 {
	p := a.pal()
	closed := 1 - a.sidebarProgress()
	switch {
	case p.floatingIsland:
		return 8 * closed
	case p.twinCards:
		return 4 + 6*closed
	default:
		return 0
	}
}

func (a *app) trafficLightToolbarLeft(bLeft, baseLeft, collapsedClearance float32) float32 {
	if bLeft <= 0 {
		return baseLeft
	}
	cardX := a.currentSidebarWidth() + a.mainAreaLeftPad()
	return max(baseLeft, bLeft+collapsedClearance-cardX)
}

func (a *app) view() {
	c := ui.Current()
	sidebarOpen := ui.Spring(func() float32 {
		if a.sidebarCollapsed.Get() {
			return 0
		}
		return 1
	}, ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0})
	a.mu.Lock()
	a.uiCtx = c
	a.sidebarOpen = sidebarOpen
	a.mu.Unlock()
	ui.OnCleanup(func() {
		a.mu.Lock()
		if a.uiCtx == c {
			a.uiCtx = nil
		}
		if a.sidebarOpen == sidebarOpen {
			a.sidebarOpen = nil
		}
		a.mu.Unlock()
	})

	// Keep the window's MyGo theme aligned with active theme + appearance.
	ui.Effect(func() {
		c.SetTheme(a.activeUITheme())
	})

	// Keep native vibrancy transparent behind Frost when the OS provides it.
	vibrant := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() && a.pal().useVibrancy {
			return s.Background(s.Transparent)
		}
		return s.Background(a.pal().shell)
	}))

	// Window-level keyboard shortcuts (works even when the menu bar is auto-hidden).
	mod := primaryMod()
	ui.Shortcut(mod, ui.KeyBackslash, a.toggleSidebar)
	ui.Shortcut(mod, ui.KeyK, a.openCommandPalette)
	ui.Shortcut(mod, ui.Key1, func() { a.activeTab.Set(tabChanges) })
	ui.Shortcut(mod, ui.Key2, func() { a.activeTab.Set(tabHistory) })
	ui.Shortcut(mod, ui.KeyB, a.openBranchPopover)
	ui.Shortcut(mod, ui.KeyR, a.refreshAll)
	ui.Shortcut(mod, ui.KeyComma, func() { a.settingsOpen.Set(true) })
	ui.Shortcut(mod, ui.KeyT, func() {
		if a.pal().commandTitlebar {
			a.openCommandPalette()
			return
		}
		if a.sidebarCollapsed.Peek() {
			a.sidebarCollapsed.Set(false)
		}
		if a.filterRepoEl.Valid() {
			a.filterRepoEl.Focus()
		}
	})
	ui.Shortcut(mod|ui.Shift, ui.KeyD, a.toggleDiffLayout)
	ui.Shortcut(mod|ui.Shift, ui.KeyN, func() {
		if a.activePath.Peek() != "" {
			a.openNewBranchDialog("")
		}
	})
	ui.Shortcut(mod|ui.Shift, ui.KeyO, func() { a.openAddDialog(addTabClone) })
	ui.Shortcut(mod, ui.KeyO, func() { a.openAddDialog(addTabLocal) })
	ui.Shortcut(mod, ui.KeyN, func() { a.openAddDialog(addTabCreate) })

	// Root window container (accepts dropped Git folders from OS).
	ui.Box().
		OnFileDragOver(func(over bool) { a.fileDragOn.Set(over) }).
		OnFileDrop(a.handleDroppedFiles).
		Style(
			stFill,
			s.Background(func() s.Color {
				p := a.pal()
				if vibrant.Get() && p.useVibrancy {
					return s.Transparent
				}
				return p.shell
			}),
		).Children(func() {
		ui.Column().Style(stFill).Children(func() {
			// Graphite: full-width 42px command titlebar with centered ⌘K pill.
			ui.Show(func() bool { return a.pal().commandTitlebar }, a.commandTitlebarView)

			a.sidebarSplitView()

			// Graphite: 26px developer telemetry status footer bar.
			ui.Show(func() bool { return a.pal().showStatusBar }, a.telemetryStatusBarView)
		})

		// Drag-and-drop overlay when dragging folders over the window.
		ui.Show(a.fileDragOn, func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(12), s.Right(12), s.Bottom(12), s.Left(12),
				s.Radius(14),
				s.BorderWidth(2),
				s.BorderStyle(s.Dashed),
				s.BorderColor(func() s.Color { return a.pal().brand }),
				s.Background(func() s.Color { return a.pal().sheet.Alpha(0.92) }),
				stCenter,
			).Children(func() {
				ui.Column().Style(stCenter, s.Gap(10), s.Padding(24)).Children(func() {
					ui.Icon(icoFolder).Style(s.Width(32), s.Height(32), s.TextColor(func() s.Color { return a.pal().brand }))
					ui.Text(locales.DropRepoTitle).Style(s.FontSize(17), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
					ui.Text(locales.DropRepoHint).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				})
			})
		})

		// Command palette (Cmd/Ctrl+K).
		a.commandPaletteView()

		// Modal dialogs & alerts.
		a.dialogsView()
	})
}

func (a *app) commandTitlebarView() {
	bar := ui.Current().TitleBar()
	hasRepo := func() bool { return a.activePath.Get() != "" }

	ui.Row().DragWindow().Style(
		s.Width(s.Fill),
		s.Height(42),
		s.Shrink(0),
		s.Align(s.Center),
		s.Gap(8),
		s.Background(func() s.Color { return a.pal().shell }),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(func() s.Color { return a.pal().hair }),
		s.Padding(func() s.Edges {
			b := bar.Get()
			left := float32(12)
			if b.Left > 0 {
				left = b.Left + 8
			}
			right := max(b.Right+10, 12)
			return s.Edges{Left: left, Right: right}
		}),
	).Children(func() {
		// Left cluster: sidebar toggle + repo / branch breadcrumb.
		ui.Row().Style(stGrowRow, s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Button("").
				Key("titlebar-sidebar").
				Label(locales.ToggleSidebar).
				Tooltip(locales.ToggleSidebar).
				Style(stIconBtn, s.Width(26), s.Height(26)).
				OnClick(a.toggleSidebar).
				Children(func() { ui.Icon(icoSidebar).Style(stIcon14) })

			ui.Show(hasRepo, func() {
				ui.Box().Style(s.Width(1), s.Height(14), s.Background(func() s.Color { return a.pal().hair }), s.Shrink(0))
				ui.Text(a.activeRepoDisplayName).Style(
					s.FontSize(12.5),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
					s.MaxWidth(150),
				)
				a.branchSwitcherTrigger()
			})
		})

		// Centerpiece: clickable ⌘K Command Trigger Pill.
		ui.ButtonBase().
			Key("titlebar-cmdk").
			Label(locales.CommandPalette).
			Tooltip(locales.CommandPalette).
			Style(
				s.Width(316),
				s.Height(27),
				s.Padding(0, 9),
				s.Radius(7),
				s.Gap(7),
				s.Align(s.Center),
				s.Shrink(0),
				s.Cursor(s.CursorPointer),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color { return a.pal().hair }),
				s.Background(func() s.Color {
					p := a.pal()
					if p.dark {
						return s.RGBA(255, 255, 255, 0.045)
					}
					return s.RGBA(15, 23, 42, 0.04)
				}),
				s.Hover(s.Background(ghostHoverColor)),
				s.Pressed(s.Background(ghostPressColor)),
			).
			OnClick(a.openCommandPalette).
			Children(func() {
				ui.Icon(icoSearch).Style(stIcon12, s.TextColor(s.Palette.TextMuted), s.Shrink(0))
				ui.Text(locales.CommandTriggerHint).Style(
					stGrowRow,
					s.FontSize(11.5),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
					s.TextAlign(s.Start),
				)
				ui.Text(a.cmdShortcut("K")).Style(
					stMonoSmall,
					s.FontSize(10),
					s.Padding(1, 5),
					s.Radius(4),
					s.Background(func() s.Color { return a.pal().pillBg }),
					s.TextColor(s.Palette.TextMuted),
					s.Shrink(0),
				)
			})

		// Right cluster: Sync pill + quick tool icons + Windows caption controls.
		ui.Row().Style(stGrowRow, s.Gap(6), s.Align(s.Center), s.Justify(s.End)).Children(func() {
			ui.Show(hasRepo, func() {
				a.syncButtonView()
				a.toolbarToolsCluster()
			})
			a.windowControlsView(hasRepo)
		})
	})
}

func (a *app) telemetryStatusBarView() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(26),
		s.Shrink(0),
		s.Padding(0, 12),
		s.Gap(12),
		s.Align(s.Center),
		s.Background(func() s.Color { return a.pal().shell }),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(func() s.Color { return a.pal().hair }),
	).Children(func() {
		ui.Show(func() bool { return a.activePath.Get() != "" }, func() {
			// Active branch pill with accent status dot.
			ui.Row().Style(s.Gap(5), s.Align(s.Center), s.Shrink(0)).Children(func() {
				ui.Box().Style(
					s.Width(6),
					s.Height(6),
					s.Radius(999),
					s.Background(func() s.Color { return a.pal().brand }),
				)
				ui.Text(func() string {
					return a.status.Get().DisplayBranch()
				}).Style(stMonoSmall, s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			})

			// Upstream & ahead/behind counters.
			ui.Show(func() bool {
				st := a.status.Get()
				return (st.Upstream != "" && !st.UpstreamGone) || st.Ahead > 0 || st.Behind > 0
			}, func() {
				ui.Text(func() string {
					st := a.status.Get()
					parts := make([]string, 0, 3)
					if st.Upstream != "" && !st.UpstreamGone {
						parts = append(parts, st.Upstream)
					}
					if st.Behind > 0 {
						parts = append(parts, fmt.Sprintf("↓%d", st.Behind))
					}
					if st.Ahead > 0 {
						parts = append(parts, fmt.Sprintf("↑%d", st.Ahead))
					}
					return strings.Join(parts, " ")
				}).Style(stMonoSmall, s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
			})

			// Shortened repo path.
			ui.Text(func() string {
				return shortenHomePath(a.activePath.Get())
			}).Style(stGrowRow, stMonoSmall, s.FontSize(10.5), s.TextColor(func() s.Color { return a.pal().faint }), s.SingleLine(true))
		}, func() {
			ui.Spacer()
		})

		// Right telemetry: changed files, auto-fetch status, UTF-8.
		ui.Show(func() bool { return a.activePath.Get() != "" }, func() {
			ui.Text(func() string {
				return locales.ChangedFiles(len(a.status.Get().Files))
			}).Style(stMonoSmall, s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
		})

		ui.Row().Style(s.Gap(4), s.Align(s.Center), s.Shrink(0)).Children(func() {
			ui.Box().Style(
				s.Width(5.5),
				s.Height(5.5),
				s.Radius(999),
				s.Background(func() s.Color {
					if a.autoFetchMinutes.Get() > 0 {
						return s.Palette.Success
					}
					return a.pal().faint
				}),
			)
			ui.Text(func() string {
				if m := a.autoFetchMinutes.Get(); m > 0 {
					return locales.StatusBarSynced(strconv.Itoa(m))
				}
				return locales.StatusBarManual()
			}).Style(stMonoSmall, s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
		})

		ui.Text("UTF-8").Style(stMonoSmall, s.FontSize(10.5), s.TextColor(func() s.Color { return a.pal().faint }), s.Shrink(0))
	})
}

func (a *app) sidebarSplitView() {
	var splitRow ui.Element
	var gripEl ui.Element
	dividerHovered := ui.NewSignal(false)
	dividerDragging := ui.NewSignal(false)
	var dragStartW, dragStartX float32

	clampWidth := func(w float32) float32 {
		hi := sidebarMaxWidth
		if splitRow.Valid() {
			if room := splitRow.Bounds().W - 320; room > sidebarMinWidth && room < hi {
				hi = room
			}
		}
		if w < sidebarMinWidth {
			return sidebarMinWidth
		}
		if w > hi {
			return hi
		}
		return w
	}

	sidebarHidden := func() bool {
		return a.sidebarCollapsed.Get() && a.sidebarProgress() <= 0.002
	}
	dividerHidden := func() bool {
		return a.sidebarCollapsed.Get() || a.sidebarProgress() < 0.99
	}

	ui.Row().
		Ref(&splitRow).
		Style(stGrow, s.Width(s.Fill), s.MinWidth(0), s.Align(s.Stretch)).
		Children(func() {
			// Animated sidebar container: outer box smoothly clips width while inner box
			// keeps true sidebar width and glides/fades at paint time (no text reflow jitter).
			ui.Box().
				Key("sidebar-shell").
				Hidden(sidebarHidden).
				Style(
					s.Height(s.Fill),
					s.Shrink(0),
					s.Overflow(s.Clip),
					s.Width(func() s.Length { return s.Px(a.currentSidebarWidth()) }),
				).Children(func() {
				ui.Box().Style(
					s.Height(s.Fill),
					s.Shrink(0),
					s.Width(func() s.Length { return s.Px(a.clampedSidebarWidth()) }),
					ui.LivePose(func() s.Transform {
						p := a.sidebarProgress()
						if p >= 0.999 {
							return s.Transform{}
						}
						return s.Transform{X: (p - 1) * a.clampedSidebarWidth()}
					}),
					ui.LiveOpacity(func() float32 {
						p := a.sidebarProgress()
						if p >= 0.999 {
							return 1
						}
						return min(float32(1), 0.15+0.85*p)
					}),
				).Children(a.sidebarView)
			})

			a.mainAreaView()

			// Overlaid 6px drag handle along the sidebar boundary (0px layout gap, double-click resets).
			grip := ui.Box().
				Ref(&gripEl).
				Key("sidebar-divider").
				Hidden(dividerHidden).
				Focusable().
				Role(ui.RoleSplitter).
				Label(locales.ToggleSidebar).
				Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Bottom(0),
					s.Width(6),
					s.Left(func() s.Length { return s.Px(a.currentSidebarWidth() - 3) }),
					s.Cursor(s.CursorResizeEW),
				).
				OnHover(func(in bool) { dividerHovered.Set(in) }).
				OnPointer(func(ev ui.PointerEvent) {
					if ev.Button != 0 && (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) {
						return
					}
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Clicks == 2 {
							a.sidebarWidth.Set(sidebarDefaultWidth)
							a.saveState()
							return
						}
						dragStartW = a.clampedSidebarWidth()
						dragStartX = ev.Window.X
						dividerDragging.Set(true)
					case ui.PointerMove:
						if dividerDragging.Peek() {
							a.sidebarWidth.Set(clampWidth(dragStartW + (ev.Window.X - dragStartX)))
						}
					case ui.PointerRelease, ui.PointerCancel:
						if dividerDragging.Peek() {
							dividerDragging.Set(false)
							a.saveState()
						}
					}
				}).
				OnKey(func(k ui.KeyEvent) bool {
					if k.Mods != 0 {
						return false
					}
					switch k.Key {
					case ui.KeyLeft:
						a.sidebarWidth.Set(clampWidth(a.clampedSidebarWidth() - 10))
						a.saveState()
						return true
					case ui.KeyRight:
						a.sidebarWidth.Set(clampWidth(a.clampedSidebarWidth() + 10))
						a.saveState()
						return true
					}
					return false
				}).
				Draw(func(p *ui.Painter, r ui.Rect) {
					if dividerHovered.Peek() || dividerDragging.Peek() {
						p.Fill(ui.Rect{X: r.X + (r.W-1)/2, Y: r.Y, W: 1, H: r.H}, s.Palette.Accent, 0)
					}
				})
			_ = grip
			ui.Effect(func() {
				dividerHovered.Get()
				dividerDragging.Get()
				if gripEl.Valid() {
					gripEl.Repaint()
				}
			})
		})
}

func (a *app) mainAreaView() {
	ui.Box().Style(
		stGrow,
		s.Padding(func() s.Edges {
			p := a.pal()
			left := a.mainAreaLeftPad()
			switch {
			case p.floatingIsland:
				return s.Edges{Top: 8, Right: 8, Bottom: 8, Left: left}
			case p.twinCards:
				return s.Edges{Top: 8, Right: 10, Bottom: 10, Left: left}
			default:
				return s.Edges{}
			}
		}),
	).Children(func() {
		ui.Column().Style(
			stFill,
			s.Radius(func() float32 {
				p := a.pal()
				if p.floatingIsland {
					return p.cardRadius
				}
				return 0
			}),
			s.Overflow(s.Clip),
			s.Background(func() s.Color {
				p := a.pal()
				if p.twinCards {
					return s.Transparent
				}
				return p.card
			}),
			s.BorderWidth(func() float32 {
				if a.pal().floatingIsland {
					return 1
				}
				return 0
			}),
			s.BorderColor(func() s.Color { return a.pal().hair }),
			s.Shadow(func() []s.BoxShadow {
				p := a.pal()
				if p.floatingIsland {
					return p.panelShadow()
				}
				return nil
			}),
		).Children(func() {
			ui.Show(
				func() bool { return a.activePath.Get() != "" },
				a.workspaceView,
				func() {
					// In Grove (twinCards), wrap welcome page inside a floating 14px card.
					ui.Column().Style(
						stFill,
						s.Radius(func() float32 {
							if a.pal().twinCards {
								return a.pal().cardRadius
							}
							return 0
						}),
						s.Background(func() s.Color { return a.pal().card }),
						s.BorderWidth(func() float32 {
							if a.pal().twinCards {
								return 1
							}
							return 0
						}),
						s.BorderColor(func() s.Color { return a.pal().hair }),
						s.Shadow(func() []s.BoxShadow {
							if a.pal().twinCards {
								return a.pal().panelShadow()
							}
							return nil
						}),
					).Children(a.welcomeView)
				},
			)
		})
	})
}

func (a *app) workspaceView() {
	// Frost, Ink, and Grove render their own workspace toolbar; Graphite uses the full-width command titlebar.
	ui.Show(func() bool { return !a.pal().commandTitlebar }, a.toolbarView)
	a.bannerView()

	ui.Show(
		func() bool { return a.status.Get().Missing },
		a.missingRepoView,
		func() {
			ui.Split(a.listWidth, a.middlePaneView, a.diffPaneView).
				Gap(0).
				Reset(286).
				Limits(ui.SplitLimits{FirstMin: 228, FirstMax: 480}).
				Style(stGrow, s.Width(s.Fill))
		},
	)
}

func (a *app) activeRepoDisplayName() string {
	if it := a.activeRepoItem(); it != nil {
		return it.name.Get()
	}
	if p := a.activePath.Get(); p != "" {
		return filepath.Base(p)
	}
	return ""
}

func (a *app) cmdShortcut(key string) string {
	if isMac() {
		return "⌘" + key
	}
	return "Ctrl+" + key
}

func (a *app) toolbarView() {
	bar := ui.Current().TitleBar()

	ui.Row().DragWindow().Style(
		s.Width(s.Fill),
		s.Height(func() s.Length {
			p := a.pal()
			switch {
			case p.twinCards:
				return s.Px(40)
			case p.sharpStyle:
				return s.Px(42)
			default:
				return s.Px(46)
			}
		}),
		s.Shrink(0),
		s.Align(s.Center),
		s.Gap(8),
		s.Background(func() s.Color {
			p := a.pal()
			if p.twinCards {
				return s.Transparent
			}
			return p.card
		}),
		s.BorderWidth(0, 0, 1, 0),
		s.When(func() bool { return a.pal().twinCards }, s.BorderWidth(0)),
		s.BorderColor(func() s.Color { return a.pal().hair }),
		s.Padding(func() s.Edges {
			b := bar.Get()
			p := a.pal()
			if p.twinCards {
				left := a.trafficLightToolbarLeft(b.Left, 2, 14)
				return s.Edges{Top: 0, Left: left, Right: max(b.Right+4, 2), Bottom: 8}
			}
			clearance := float32(6)
			if p.floatingIsland {
				clearance = 14
			}
			left := a.trafficLightToolbarLeft(b.Left, 14, clearance)
			right := max(b.Right+10, 12)
			return s.Edges{Left: left, Right: right}
		}),
	).Children(func() {
		// Left cluster: expand sidebar + repo / branch breadcrumb.
		ui.Row().Style(
			s.Align(s.Center),
			s.MinWidth(0),
			s.Grow(func() float32 {
				if a.pal().topBarTabs {
					return 1
				}
				return 0
			}),
		).Children(func() {
			// Smoothly expand/collapse the reopen-sidebar button in lockstep with the sidebar
			// spring so the repo breadcrumb never snaps or overlaps during toggle.
			ui.Box().
				Hidden(func() bool { return !a.sidebarCollapsed.Get() && a.sidebarProgress() >= 0.995 }).
				Style(
					s.Height(26),
					s.Shrink(0),
					s.Overflow(s.Clip),
					s.Width(func() s.Length { return s.Px(26 * (1 - a.sidebarProgress())) }),
					s.Margin(func() s.Edges { return s.Edges{Right: 6 * (1 - a.sidebarProgress())} }),
				).Children(func() {
				ui.Button("").
					Key("toolbar-expand-sidebar").
					Label(locales.ToggleSidebar).
					Tooltip(locales.ToggleSidebar).
					Style(
						stIconBtn,
						s.Width(26),
						s.Height(26),
						ui.LiveOpacity(func() float32 { return 1 - a.sidebarProgress() }),
						ui.LivePose(func() s.Transform {
							sc := 0.84 + 0.16*(1-a.sidebarProgress())
							return s.Transform{Scale: sc}
						}),
					).
					OnClick(a.toggleSidebar).
					Children(func() { ui.Icon(icoSidebar).Style(stIcon14) })
			})

			ui.Row().Style(s.Gap(6), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				ui.Show(
					func() bool { return a.pal().twinCards },
					func() {
						// Grove: unified floating white/velvet Repo · Branch capsule.
						ui.Row().Style(
							s.Height(30),
							s.Padding(0, 4, 0, 11),
							s.Gap(3),
							s.Radius(999),
							s.Align(s.Center),
							s.Background(func() s.Color { return a.pal().card }),
							s.BorderWidth(1),
							s.BorderColor(func() s.Color { return a.pal().hair }),
							s.Shadow(func() []s.BoxShadow { return a.pal().pillShadow() }),
						).Children(func() {
							ui.Text(a.activeRepoDisplayName).Style(
								s.FontSize(12.5),
								s.FontWeight(s.Semibold),
								s.TextColor(s.Palette.Text),
								s.SingleLine(true),
								s.MaxWidth(170),
							)
							ui.Text("·").Style(s.FontSize(12), s.TextColor(func() s.Color { return a.pal().faint }))
							a.branchSwitcherTrigger()
						})
					},
					func() {
						// Frost & Ink: clean breadcrumb repo / branch.
						ui.Text(a.activeRepoDisplayName).Style(
							s.FontSize(13),
							s.FontWeight(func() s.Weight {
								if a.pal().sharpStyle {
									return s.Semibold
								}
								return s.Medium
							}),
							s.TextColor(func() s.Color {
								if a.pal().sharpStyle {
									return s.Palette.Text
								}
								return s.Palette.TextMuted
							}),
							s.SingleLine(true),
							s.MaxWidth(170),
						)
						ui.Text("/").Style(s.FontSize(13), s.TextColor(func() s.Color { return a.pal().faint }))
						a.branchSwitcherTrigger()
					},
				)
			})
		})

		// Center cluster (Frost glassy pill tabs OR Ink Swiss underline tabs).
		ui.Show(func() bool { return a.pal().topBarTabs }, func() {
			ui.Show(
				func() bool { return a.pal().underlineTabs },
				a.underlineTopTabsView,
				a.pillTopTabsView,
			)
		})

		ui.Show(func() bool { return !a.pal().topBarTabs }, func() {
			ui.Spacer()
		})

		// Right cluster: Sync button + tool icons + Windows caption controls.
		ui.Row().Style(
			s.Gap(8),
			s.Align(s.Center),
			s.Justify(s.End),
			s.Shrink(0),
			s.Grow(func() float32 {
				if a.pal().topBarTabs {
					return 1
				}
				return 0
			}),
		).Children(func() {
			a.syncButtonView()
			a.toolbarToolsCluster()
			a.windowControlsView(func() bool { return true })
		})
	})
}

func (a *app) windowControlsView(showDivider func() bool) {
	ui.Show(func() bool { return a.customWindowControls && !a.windowFullScreen.Get() }, func() {
		ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Shrink(0)).Children(func() {
			if showDivider != nil {
				ui.Show(showDivider, func() {
					ui.Box().Style(
						s.Width(1),
						s.Height(14),
						s.Margin(0, 4, 0, 2),
						s.Background(func() s.Color { return a.pal().hair }),
						s.Shrink(0),
					)
				})
			}

			winBtnRadius := func() float32 {
				if a.pal().sharpStyle {
					return 4
				}
				return 6
			}
			winBtnBase := s.Of(
				stIconBtn,
				s.Width(28),
				s.Height(26),
				s.Radius(winBtnRadius),
				s.Shrink(0),
			)

			ui.Button("").
				Key("win-minimize").
				Label(locales.WindowMinimize).
				Tooltip(locales.WindowMinimize).
				Style(winBtnBase).
				OnClick(a.minimizeWindow).
				Children(func() { ui.Icon(icoWinMin).Style(stIcon12) })

			ui.Button("").
				Key("win-maximize").
				MaximizeButton().
				Label(func() string {
					if a.windowMaximized.Get() {
						return locales.WindowRestore()
					}
					return locales.WindowMaximize()
				}).
				Tooltip(func() string {
					if a.windowMaximized.Get() {
						return locales.WindowRestore()
					}
					return locales.WindowMaximize()
				}).
				Style(winBtnBase).
				OnClick(a.toggleMaximizeWindow).
				Children(func() {
					ui.DynamicOn(a.windowMaximized.Get, func(maxed bool) {
						if maxed {
							ui.Icon(icoWinRestore).Style(stIcon12)
						} else {
							ui.Icon(icoWinMax).Style(stIcon12)
						}
					})
				})

			ui.Button("").
				Key("win-close").
				Label(locales.Close).
				Tooltip(locales.Close).
				Style(
					winBtnBase,
					s.Hover(s.Background(s.Hex("#C42B1C")), s.TextColor(s.Hex("#FFFFFF"))),
					s.Pressed(s.Background(s.Hex("#A52316")), s.TextColor(s.Hex("#FFFFFF"))),
				).
				OnClick(a.closeWindow).
				Children(func() { ui.Icon(icoWinClose).Style(stIcon12) })
		})
	})
}

func (a *app) branchSwitcherTrigger() {
	var branchBtn ui.Element
	ui.Button("").
		Ref(&branchBtn).
		Key("branch-switcher").
		Label(locales.Branches).
		Style(
			stGhostBtn,
			s.Height(func() s.Length {
				if a.pal().sharpStyle {
					return s.Px(26)
				}
				return s.Px(27)
			}),
			s.Padding(0, 8),
			s.Gap(5),
			s.MaxWidth(230),
			s.Radius(func() float32 {
				p := a.pal()
				switch {
				case p.sharpStyle:
					return 4
				case p.twinCards:
					return 999
				default:
					return 7
				}
			}),
			s.Background(func() s.Color {
				p := a.pal()
				switch {
				case p.floatingIsland:
					return p.pillBg
				case p.sharpStyle:
					return p.list
				default:
					return s.Transparent
				}
			}),
			s.BorderWidth(func() float32 {
				if a.pal().sharpStyle {
					return 1
				}
				return 0
			}),
			s.BorderColor(func() s.Color { return a.pal().hair }),
			s.When(a.branchPopOpen, s.Background(ghostHoverColor)),
		).
		OnClick(a.openBranchPopover).
		Children(func() {
			ui.Icon(icoBranch).Style(stIcon13, s.TextColor(func() s.Color { return a.pal().brand }), s.Shrink(0))
			ui.Text(func() string {
				st := a.status.Get()
				if st.Detached {
					return st.DisplayBranch() + " (" + locales.Detached() + ")"
				}
				return st.DisplayBranch()
			}).Style(
				s.Font(func() string {
					if a.pal().sharpStyle {
						return monoFont
					}
					return ""
				}),
				s.FontSize(func() float32 {
					if a.pal().sharpStyle {
						return 11.5
					}
					return 12.5
				}),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			)
			ui.Icon(icoChevronD).Style(stIcon12, s.TextColor(s.Palette.TextMuted), s.Shrink(0))
		})

	ui.Popover(branchBtn, a.branchPopOpen, a.branchPopoverView, ui.Placement{
		Side:   ui.SideBottom,
		Align:  s.Start,
		Offset: 6,
	})
}

// pillTopTabsView renders Frost's centered glassy segmented Changes | History switch.
func (a *app) pillTopTabsView() {
	ui.Row().Style(
		s.Padding(3),
		s.Radius(9),
		s.Gap(2),
		s.Shrink(0),
		s.Background(func() s.Color { return a.pal().pillBg }),
	).Children(func() {
		a.topPillTab(tabChanges, locales.Changes, func() string {
			if n := len(a.status.Get().Files); n > 0 {
				return strconv.Itoa(n)
			}
			return ""
		})
		a.topPillTab(tabHistory, locales.History, nil)
	})
}

func (a *app) topPillTab(idx int, label func() string, badge func() string) {
	active := func() bool { return a.activeTab.Get() == idx }
	key := "tab-changes"
	if idx == tabHistory {
		key = "tab-history"
	}
	ui.ButtonBase().
		Key(key).
		Label(label).
		Style(
			s.Height(24),
			s.Padding(0, 12),
			s.Radius(6.5),
			s.BorderWidth(0),
			s.Gap(5),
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
			s.Shadow(func() []s.BoxShadow {
				if !active() {
					return nil
				}
				return a.pal().pillShadow()
			}),
			s.Hover(s.Opacity(0.86)),
			s.Pressed(s.Opacity(0.74)),
		).
		OnClick(func() {
			a.activeTab.Set(idx)
			if idx == tabHistory && len(a.commits.Peek()) == 0 {
				a.refreshHistory()
			}
		}).
		Children(func() {
			ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
			if badge != nil {
				ui.Show(func() bool { return badge() != "" }, func() {
					ui.Text(badge).Style(
						stMonoSmall,
						s.FontSize(10.5),
						s.FontWeight(s.Semibold),
						s.Padding(0.5, 5.5),
						s.Radius(999),
						s.Background(func() s.Color { return a.pal().brandSoft }),
						s.TextColor(func() s.Color { return a.pal().brand }),
					)
				})
			}
		})
}

// underlineTopTabsView renders Ink's razor-sharp 2px underline tabs in the top bar.
func (a *app) underlineTopTabsView() {
	tab := func(idx int, label func() string, badge func() string) {
		active := func() bool { return a.activeTab.Get() == idx }
		key := "tab-changes"
		if idx == tabHistory {
			key = "tab-history"
		}
		ui.ButtonBase().
			Key(key).
			Label(label).
			Style(
				s.Height(42),
				s.Padding(0, 4),
				s.Gap(5),
				stCenter,
				s.Radius(0),
				s.Background(s.Transparent),
				s.Cursor(s.CursorPointer),
				s.BorderWidth(0, 0, 2, 0),
				s.BorderColor(func() s.Color {
					if active() {
						return a.pal().brand
					}
					return s.Transparent
				}),
				s.TextColor(func() s.Color {
					if active() {
						return s.Palette.Text
					}
					return s.Palette.TextMuted
				}),
				s.Hover(s.TextColor(s.Palette.Text)),
			).
			OnClick(func() {
				a.activeTab.Set(idx)
				if idx == tabHistory && len(a.commits.Peek()) == 0 {
					a.refreshHistory()
				}
			}).
			Children(func() {
				ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
				if badge != nil {
					ui.Show(func() bool { return badge() != "" }, func() {
						ui.Text(badge).Style(
							stMonoSmall,
							s.FontSize(11),
							s.FontWeight(s.Semibold),
							s.TextColor(func() s.Color {
								if active() {
									return a.pal().brand
								}
								return a.pal().faint
							}),
						)
					})
				}
			})
	}

	ui.Row().Style(s.Gap(20), s.Align(s.Center), s.Height(42), s.Shrink(0)).Children(func() {
		tab(tabChanges, locales.Changes, func() string {
			if n := len(a.status.Get().Files); n > 0 {
				return strconv.Itoa(n)
			}
			return ""
		})
		tab(tabHistory, locales.History, nil)
	})
}

func (a *app) toolbarToolsCluster() {
	ui.Row().Style(
		s.Gap(2),
		s.Align(s.Center),
		s.Shrink(0),
		s.Height(func() s.Length {
			p := a.pal()
			if p.floatingIsland || p.twinCards {
				return s.Px(28)
			}
			return s.Auto
		}),
		s.Padding(func() s.Edges {
			p := a.pal()
			switch {
			case p.floatingIsland:
				return s.Edges{Left: 3, Right: 3}
			case p.twinCards:
				return s.Edges{Left: 5, Right: 5}
			case p.sharpStyle:
				return s.Edges{Left: 6}
			default:
				return s.Edges{}
			}
		}),
		s.Radius(func() float32 {
			p := a.pal()
			switch {
			case p.twinCards:
				return 999
			case p.floatingIsland:
				return 8
			default:
				return 0
			}
		}),
		s.Background(func() s.Color {
			p := a.pal()
			switch {
			case p.floatingIsland:
				return p.pillBg
			case p.twinCards:
				return p.card
			default:
				return s.Transparent
			}
		}),
		s.BorderWidth(0),
		s.When(func() bool { return a.pal().twinCards }, s.BorderWidth(1)),
		s.When(func() bool { return a.pal().sharpStyle }, s.BorderWidth(0, 0, 0, 1)),
		s.BorderColor(func() s.Color { return a.pal().hair }),
	).Children(func() {
		ui.Show(func() bool { return a.status.Get().GitHubOwner != "" }, func() {
			ui.Button("").
				Label(locales.CreatePullRequest).
				Tooltip(locales.CreatePullRequest).
				Style(stIconBtn, s.Width(25), s.Height(25)).
				OnClick(a.openCreatePR).
				Children(func() { ui.Icon(icoPR).Style(stIcon14) })

			ui.Button("").
				Label(locales.ViewOnGitHub).
				Tooltip(locales.ViewOnGitHub).
				Style(stIconBtn, s.Width(25), s.Height(25)).
				OnClick(func() {
					st := a.status.Peek()
					if st.GitHubOwner != "" {
						a.openURL(github.RepoURL(st.GitHubOwner, st.GitHubRepo))
					}
				}).
				Children(func() { ui.Icon(icoGitHub).Style(stIcon14) })
		})

		ui.Button("").
			Label(locales.OpenInEditor).
			Tooltip(locales.OpenInEditor).
			Style(stIconBtn, s.Width(25), s.Height(25)).
			OnClick(func() { a.openEditorFor(a.activePath.Peek()) }).
			Children(func() { ui.Icon(icoCode).Style(stIcon14) })

		ui.Button("").
			Label(locales.OpenInTerminal).
			Tooltip(locales.OpenInTerminal).
			Style(stIconBtn, s.Width(25), s.Height(25)).
			OnClick(func() { a.openTerminalFor(a.activePath.Peek()) }).
			Children(func() { ui.Icon(icoTerminal).Style(stIcon14) })

		ui.Button("").
			Label(locales.RevealInFolder).
			Tooltip(locales.RevealInFolder).
			Style(stIconBtn, s.Width(25), s.Height(25)).
			OnClick(func() { a.revealPath(a.activePath.Peek()) }).
			Children(func() { ui.Icon(icoFolder).Style(stIcon14) })

		var moreBtn ui.Element
		ui.Button("").
			Ref(&moreBtn).
			Label(locales.MoreActions).
			Tooltip(locales.MoreActions).
			Style(stIconBtn, s.Width(25), s.Height(25)).
			OnClick(func() { a.morePopOpen.Set(!a.morePopOpen.Peek()) }).
			Children(func() { ui.Icon(icoMore).Style(stIcon14) })

		ui.Popover(moreBtn, a.morePopOpen, a.morePopoverView, ui.Placement{
			Side:   ui.SideBottom,
			Align:  s.End,
			Offset: 6,
		})
	})
}

func (a *app) syncButtonView() {
	isPrimary := func() bool {
		st := a.status.Get()
		return st.HasRemote && !st.Missing && (st.Ahead > 0 || st.Behind > 0 || st.NeedsPublish())
	}

	ui.Button("").
		Key("sync-button").
		Label(func() string { return a.syncLabel() }).
		Disabled(func() bool {
			st := a.status.Get()
			return a.syncBusy.Get() != "" || !st.HasRemote || st.Missing
		}).
		Style(
			stOutlineBtn,
			s.Height(27),
			s.Padding(0, 11),
			s.Shrink(0),
			s.Radius(func() float32 { return a.pal().btnRadius }),
			s.When(isPrimary, stPillPrimary, s.Height(27), s.Padding(0, 11)),
			s.Radius(func() float32 { return a.pal().btnRadius }),
		).
		OnClick(a.runSync).
		Children(func() {
			ui.Show(
				func() bool { return a.syncBusy.Get() != "" },
				func() { ui.Spinner().Style(s.Width(13), s.Height(13)) },
				func() {
					ui.DynamicOn(func() string {
						st := a.status.Get()
						switch {
						case st.Behind > 0:
							return "down"
						case st.Ahead > 0 || st.NeedsPublish():
							return "up"
						default:
							return "fetch"
						}
					}, func(kind string) {
						switch kind {
						case "down":
							ui.Icon(icoArrowDn).Style(stIcon13)
						case "up":
							ui.Icon(icoArrowUp).Style(stIcon13)
						default:
							ui.Icon(icoRefresh).Style(stIcon13)
						}
					})
				},
			)
			ui.Text(a.syncLabel).Style(
				stTabular,
				s.Font(func() string {
					if a.pal().sharpStyle {
						return monoFont
					}
					return ""
				}),
				s.FontSize(11.5),
				s.FontWeight(s.Medium),
				s.NoWrap(true),
			)
		})
}

func (a *app) syncLabel() string {
	switch a.syncBusy.Get() {
	case "fetch":
		return locales.Fetching()
	case "pull":
		return locales.Pulling()
	case "push":
		return locales.Pushing()
	}
	st := a.status.Get()
	if !st.HasRemote {
		return locales.NoRemote()
	}
	remote := st.RemoteName
	if remote == "" {
		remote = "origin"
	}
	switch {
	case st.NeedsPublish():
		return locales.PublishBranch()
	case st.Behind > 0 && st.Ahead > 0:
		return fmt.Sprintf("%s ↓%d ↑%d", locales.PullOrigin(remote), st.Behind, st.Ahead)
	case st.Behind > 0:
		return fmt.Sprintf("%s ↓%d", locales.PullOrigin(remote), st.Behind)
	case st.Ahead > 0:
		return fmt.Sprintf("%s ↑%d", locales.PushOrigin(remote), st.Ahead)
	default:
		return locales.FetchOrigin(remote)
	}
}

func (a *app) morePopoverView(panel ui.Element) {
	panel.Style(
		stPopoverPanel,
		s.Width(210),
		s.Radius(func() float32 {
			if a.pal().sharpStyle {
				return 6
			}
			return 10
		}),
		s.Background(func() s.Color { return a.pal().sheet }),
	)
	menuItem := func(icon *ui.SVG, label func() string, disabled func() bool, fn func()) {
		btn := ui.Button("").Style(stMenuRow).OnClick(func() {
			a.morePopOpen.Set(false)
			fn()
		})
		if disabled != nil {
			btn.Disabled(disabled)
		}
		btn.Children(func() {
			ui.Icon(icon).Style(stIcon14, s.TextColor(s.Palette.TextMuted))
			ui.Text(label).Style(s.SingleLine(true))
		})
	}

	remoteName := func() string {
		r := a.status.Get().RemoteName
		if r == "" {
			r = "origin"
		}
		return r
	}
	canSync := func() bool {
		st := a.status.Get()
		return a.syncBusy.Get() == "" && st.HasRemote && !st.Missing
	}
	canPushPull := func() bool {
		st := a.status.Get()
		return canSync() && !st.Detached && !st.Unborn
	}

	menuItem(icoRefresh, locales.Refresh, nil, a.refreshAll)
	menuItem(icoDownload, func() string {
		return locales.FetchOrigin(remoteName())
	}, func() bool { return !canSync() }, func() {
		a.fetch(a.activePath.Peek())
	})
	menuItem(icoArrowDn, func() string {
		return locales.PullOrigin(remoteName())
	}, func() bool {
		st := a.status.Get()
		return !canPushPull() || st.Upstream == "" || st.UpstreamGone
	}, a.pull)
	menuItem(icoArrowUp, func() string {
		if a.status.Get().NeedsPublish() {
			return locales.PublishBranch()
		}
		return locales.PushOrigin(remoteName())
	}, func() bool { return !canPushPull() }, func() {
		a.push(a.status.Peek().NeedsPublish())
	})
	ui.Divider().Style(s.Margin(3, 4))
	menuItem(icoArchive, locales.StashChanges, func() bool { return len(a.status.Get().Files) == 0 }, a.stashAll)
	menuItem(icoUndo, func() string {
		return locales.PopStash(strconv.Itoa(a.status.Get().StashCount))
	}, func() bool { return a.status.Get().StashCount == 0 }, a.popStash)
	ui.Divider().Style(s.Margin(3, 4))
	menuItem(icoBranch, locales.NewBranch, nil, func() { a.openNewBranchDialog("") })
	menuItem(icoTag, locales.NewTag, nil, func() { a.openNewTagDialog("HEAD") })
	menuItem(icoSliders, locales.RepoSettings, nil, a.openRepoSettings)
	menuItem(icoCopy, locales.CopyPath, nil, func() { a.copyText(a.activePath.Peek()) })
	ui.Show(func() bool { return len(a.status.Get().Files) > 0 }, func() {
		ui.Divider().Style(s.Margin(3, 4))
		ui.Button("").Style(
			stMenuRow,
			s.TextColor(s.Palette.Danger),
			s.Hover(s.Background(dangerHoverBg)),
		).OnClick(func() {
			a.morePopOpen.Set(false)
			a.discardAlert.Set(&discardTarget{all: true, count: len(a.status.Peek().Files)})
		}).Children(func() {
			ui.Icon(icoTrash).Style(stIcon14)
			ui.Text(locales.DiscardAll).Style(s.SingleLine(true))
		})
	})
}

func (a *app) bannerView() {
	bannerRadius := func() float32 {
		if a.pal().twinCards {
			return 10
		}
		return 0
	}
	bannerMargin := func() s.Edges {
		if a.pal().twinCards {
			return s.Edges{Bottom: 8}
		}
		return s.Edges{}
	}

	// Error banner.
	ui.Show(func() bool { return a.errBanner.Get() != "" }, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(7, 14),
			s.Margin(bannerMargin),
			s.Radius(bannerRadius),
			s.Gap(8),
			s.Align(s.Center),
			s.Background(func() s.Color { return a.pal().delBg }),
			s.BorderWidth(0, 0, 1, 0),
			s.When(func() bool { return a.pal().twinCards }, s.BorderWidth(1)),
			s.BorderColor(func() s.Color { return a.pal().hair2 }),
		).Children(func() {
			ui.Icon(icoAlert).Style(stIcon14, s.TextColor(s.Palette.Danger), s.Shrink(0))
			ui.Text(a.errBanner).Style(stGrowRow, s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(2))
			ui.Button("").
				Label(locales.Close).
				Style(stIconBtn, s.Width(22), s.Height(22)).
				OnClick(func() { a.errBanner.Set("") }).
				Children(func() { ui.Icon(icoClose).Style(stIcon12) })
		})
	})

	// Merge / rebase / cherry-pick / revert / conflict state banner.
	ui.Show(func() bool {
		st := a.status.Get()
		return st.State != git.StateNormal || st.HasConflicts()
	}, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(7, 14),
			s.Margin(bannerMargin),
			s.Radius(bannerRadius),
			s.Gap(8),
			s.Align(s.Center),
			s.Background(func() s.Color { return a.pal().warnBg }),
			s.BorderWidth(0, 0, 1, 0),
			s.When(func() bool { return a.pal().twinCards }, s.BorderWidth(1)),
			s.BorderColor(func() s.Color { return a.pal().hair2 }),
		).Children(func() {
			ui.Icon(icoAlert).Style(stIcon14, s.TextColor(s.Palette.Warning), s.Shrink(0))
			ui.Text(func() string {
				st := a.status.Get()
				n := st.ConflictCount()
				if n > 0 {
					return locales.ConflictsCount(strconv.Itoa(n)) + " — " + locales.ConflictsBanner()
				}
				switch st.State {
				case git.StateMerging:
					return locales.ReadyToContinue() + " (merge)"
				case git.StateRebasing:
					return locales.ReadyToContinue() + " (rebase)"
				case git.StateCherryPicking:
					return locales.ReadyToContinue() + " (cherry-pick)"
				case git.StateReverting:
					return locales.ReadyToContinue() + " (revert)"
				default:
					return locales.ConflictsBanner()
				}
			}).Style(stGrowRow, s.FontSize(12), s.TextColor(s.Palette.Text), s.SingleLine(true))
			ui.Show(func() bool { return a.status.Get().State != git.StateNormal }, func() {
				ui.Button("").
					Key("continue-op").
					Disabled(func() bool { return a.busy.Get() || a.status.Get().HasConflicts() }).
					Style(stPrimaryBtn, s.Height(24), s.Padding(0, 10), s.FontSize(11.5)).
					OnClick(a.continueState).
					Children(func() { ui.Text(locales.ContinueOp) })
				ui.Button("").
					Key("abort-op").
					Disabled(a.busy).
					Style(stOutlineBtn, s.Height(24), s.Padding(0, 10), s.FontSize(11.5)).
					OnClick(a.abortState).
					Children(func() { ui.Text(locales.AbortOp) })
			})
		})
	})
}

func (a *app) middlePaneView() {
	// Outer channel padding creates the 10px breathing gap between Grove's twin floating cards.
	ui.Box().Style(
		stFill,
		s.Padding(func() s.Edges {
			if a.pal().twinCards {
				return s.Edges{Right: 5}
			}
			return s.Edges{}
		}),
	).Children(func() {
		ui.Column().Style(
			stFill,
			s.Overflow(s.Clip),
			s.Radius(func() float32 {
				if a.pal().twinCards {
					return a.pal().cardRadius
				}
				return 0
			}),
			s.Background(func() s.Color { return a.pal().list }),
			s.BorderWidth(0, 1, 0, 0),
			s.When(func() bool { return a.pal().twinCards }, s.BorderWidth(1)),
			s.BorderColor(func() s.Color { return a.pal().hair }),
			s.Shadow(func() []s.BoxShadow {
				if a.pal().twinCards {
					return a.pal().panelShadow()
				}
				return nil
			}),
		).Children(func() {
			// Graphite & Grove keep segmented Changes | History at the top of the middle list card;
			// Frost & Ink elevate Changes | History to the top toolbar to give the list +44px breathing room.
			ui.Show(func() bool { return !a.pal().topBarTabs }, func() {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Padding(10, 10, 8, 10),
					s.BorderWidth(0, 0, 1, 0),
					s.When(func() bool { return a.pal().twinCards }, s.BorderWidth(0)),
					s.BorderColor(func() s.Color { return a.pal().hair2 }),
				).Children(func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(3),
						s.Radius(func() float32 {
							if a.pal().twinCards {
								return 10
							}
							return 8
						}),
						s.Gap(2),
						s.Background(func() s.Color { return a.pal().pillBg }),
					).Children(func() {
						a.tabButton(tabChanges, func() string {
							return locales.Changes()
						}, func() string {
							if n := len(a.status.Get().Files); n > 0 {
								return strconv.Itoa(n)
							}
							return ""
						})
						a.tabButton(tabHistory, func() string {
							return locales.History()
						}, nil)
					})
				})
			})

			ui.Show(
				func() bool { return a.activeTab.Get() == tabChanges },
				a.changesPaneView,
				a.historyPaneView,
			)
		})
	})
}

func (a *app) tabButton(idx int, label func() string, badge func() string) {
	active := func() bool { return a.activeTab.Get() == idx }
	key := "tab-changes"
	if idx == tabHistory {
		key = "tab-history"
	}
	ui.ButtonBase().
		Key(key).
		Label(label).
		Style(
			stGrowRow,
			s.Height(26),
			s.Radius(func() float32 {
				if a.pal().twinCards {
					return 7.5
				}
				return 5.5
			}),
			s.BorderWidth(0),
			s.Gap(5),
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
			s.Shadow(func() []s.BoxShadow {
				if !active() {
					return nil
				}
				return a.pal().pillShadow()
			}),
			s.Hover(s.Opacity(0.86)),
			s.Pressed(s.Opacity(0.74)),
		).
		OnClick(func() {
			a.activeTab.Set(idx)
			if idx == tabHistory && len(a.commits.Peek()) == 0 {
				a.refreshHistory()
			}
		}).
		Children(func() {
			ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
			if badge != nil {
				ui.Show(func() bool { return badge() != "" }, func() {
					ui.Text(badge).Style(
						stMonoSmall,
						s.FontSize(10.5),
						s.FontWeight(s.Semibold),
						s.Padding(0.5, 5.5),
						s.Radius(999),
						s.Background(func() s.Color { return a.pal().brandSoft }),
						s.TextColor(func() s.Color { return a.pal().brand }),
					)
				})
			}
		})
}

func (a *app) diffPaneView() {
	ui.Box().Style(
		stFill,
		s.Padding(func() s.Edges {
			if a.pal().twinCards {
				return s.Edges{Left: 5}
			}
			return s.Edges{}
		}),
	).Children(func() {
		ui.Column().Style(
			stFill,
			s.Overflow(s.Clip),
			s.Radius(func() float32 {
				if a.pal().twinCards {
					return a.pal().cardRadius
				}
				return 0
			}),
			s.Background(func() s.Color { return a.pal().card }),
			s.BorderWidth(func() float32 {
				if a.pal().twinCards {
					return 1
				}
				return 0
			}),
			s.BorderColor(func() s.Color { return a.pal().hair }),
			s.Shadow(func() []s.BoxShadow {
				if a.pal().twinCards {
					return a.pal().panelShadow()
				}
				return nil
			}),
		).Children(func() {
			ui.Show(
				func() bool { return a.activeTab.Get() == tabChanges },
				a.workingDiffView,
				a.historyDetailView,
			)
		})
	})
}

func statusSemanticColor(st git.FileStatus) s.Color {
	switch st {
	case git.StatusAdded, git.StatusUntracked:
		return s.Palette.Success
	case git.StatusDeleted, git.StatusConflicted:
		return s.Palette.Danger
	case git.StatusRenamed, git.StatusCopied:
		return s.Palette.Focus
	default:
		return s.Palette.Warning
	}
}

// statusBadge adapts cleanly per theme: Frost & Grove draw a serene semantic status dot;
// Ink & Graphite draw a crisp unboxed monospace status letter (M, A, D, R, ?, U).
func (a *app) statusBadge(st git.FileStatus) {
	label := string(st)
	if label == "" {
		label = "M"
	}
	fg := statusSemanticColor(st)
	ui.Show(
		func() bool { return a.pal().dotFileBadges },
		func() {
			ui.Box().
				Tooltip(label).
				Style(
					s.Width(7),
					s.Height(7),
					s.Radius(999),
					s.Shrink(0),
					s.Background(fg),
				)
		},
		func() {
			ui.Text(label).Style(
				stMonoSmall,
				s.FontSize(11),
				s.FontWeight(s.Bold),
				s.TextColor(fg),
				s.Shrink(0),
				s.Width(14),
				s.TextAlign(s.Center),
			)
		},
	)
}

// miniCheck renders a crisp 15x15 tri-state checkbox without external text clutter.
// state returns 0 (unchecked), 1 (checked), or 2 (indeterminate).
func (a *app) miniCheck(state func() int, label func() string, onToggle func()) {
	btn := ui.ButtonBase().
		Role(ui.RoleCheckBox).
		Checked(func() bool { return state() == 1 }).
		Style(
			s.Width(14.5),
			s.Height(14.5),
			s.Padding(0),
			s.Radius(func() float32 {
				p := a.pal()
				switch {
				case p.sharpStyle:
					return 3
				case p.twinCards:
					return 4.5
				default:
					return 4
				}
			}),
			s.Shrink(0),
			stCenter,
			s.Cursor(s.CursorPointer),
			s.BorderWidth(func() float32 {
				if state() == 0 {
					return 1.25
				}
				return 0
			}),
			s.BorderColor(func() s.Color { return a.pal().faint }),
			s.Background(func() s.Color {
				if state() == 0 {
					return s.Transparent
				}
				return a.pal().checkBg
			}),
			s.TextColor(func() s.Color { return a.pal().checkFg }),
			s.Hover(s.BorderColor(s.Palette.Text), s.Opacity(0.86)),
			s.Pressed(s.Opacity(0.72)),
		).
		OnClick(onToggle)
	if label != nil {
		btn.Label(label)
	}
	btn.Children(func() {
		ui.DynamicOn(state, func(v int) {
			switch v {
			case 1:
				ui.Icon(icoCheck).Style(s.Width(9.5), s.Height(9.5))
			case 2:
				ui.Icon(icoMinus).Style(s.Width(9.5), s.Height(9.5))
			}
		})
	})
}

func shortenHomePath(p string) string {
	if p == "" {
		return ""
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && strings.HasPrefix(p, home) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}
