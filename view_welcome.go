package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/treen/locales"
)

func (a *app) welcomeView() {
	bar := ui.Current().TitleBar()

	ui.Column().Style(stFill).Children(func() {
		// Minimal drag bar when collapsed so the user can reopen sidebar or move window.
		ui.Row().DragWindow().Style(
			s.Width(s.Fill),
			s.Height(48),
			s.Padding(func() s.Edges {
				clearance := float32(6)
				if a.pal().floatingIsland || a.pal().twinCards {
					clearance = 14
				}
				left := a.trafficLightToolbarLeft(bar.Get().Left, 14, clearance)
				return s.Edges{Left: left, Right: 14}
			}),
			s.Align(s.Center),
		).Children(func() {
			ui.Box().
				Hidden(func() bool { return !a.sidebarCollapsed.Get() && a.sidebarProgress() >= 0.995 }).
				Style(
					s.Shrink(0),
					s.Overflow(s.Clip),
					ui.LiveOpacity(func() float32 { return 1 - a.sidebarProgress() }),
					ui.LivePose(func() s.Transform {
						sc := 0.84 + 0.16*(1-a.sidebarProgress())
						return s.Transform{Scale: sc}
					}),
				).Children(func() {
				ui.Button("").
					Key("welcome-expand-sidebar").
					Label(locales.ToggleSidebar).
					Style(stIconBtn).
					OnClick(a.toggleSidebar).
					Children(func() { ui.Icon(icoSidebar).Style(stIcon15) })
			})
			ui.Spacer()
			ui.Show(func() bool { return !a.pal().commandTitlebar }, func() {
				a.windowControlsView(nil)
			})
		})

		ui.Column().Style(stGrow, s.Width(s.Fill), stCenter, s.Padding(32)).Children(func() {
			ui.Column().Style(s.MaxWidth(440), s.Gap(16), s.Align(s.Center)).Children(func() {
				ui.Box().Style(
					s.Width(48),
					s.Height(48),
					s.Radius(14),
					stCenter,
					s.Background(func() s.Color { return a.pal().brand }),
					s.TextColor(func() s.Color {
						if a.isDark() {
							return s.Hex("#111110")
						}
						return s.Hex("#ffffff")
					}),
				).Children(func() {
					ui.Icon(icoLogo).Style(s.Width(24), s.Height(24))
				})

				ui.Column().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(locales.NoRepositories).Style(
						s.FontSize(22),
						s.FontWeight(s.Bold),
						s.LetterSpacing(-0.4),
						s.TextColor(s.Palette.Text),
					)
					ui.Text(locales.NoRepositoriesHint).Style(
						s.FontSize(13.5),
						s.LineHeight(1.5),
						s.TextAlign(s.Center),
						s.TextColor(s.Palette.TextMuted),
					)
				})

				ui.Row().Style(s.Gap(10), s.Margin(8, 0, 0, 0), s.Align(s.Center)).Children(func() {
					ui.Button("").
						Key("welcome-add-local").
						Style(stPillPrimary).
						OnClick(func() { a.openAddDialog(addTabLocal) }).
						Children(func() {
							ui.Icon(icoFolder).Style(stIcon14)
							ui.Text(locales.AddLocal)
						})

					ui.Button("").
						Key("welcome-clone").
						Style(stPillBtn).
						OnClick(func() { a.openAddDialog(addTabClone) }).
						Children(func() {
							ui.Icon(icoDownload).Style(stIcon14)
							ui.Text(locales.CloneRepository)
						})

					ui.Button("").
						Key("welcome-create").
						Style(stPillBtn).
						OnClick(func() { a.openAddDialog(addTabCreate) }).
						Children(func() {
							ui.Icon(icoPlus).Style(stIcon14)
							ui.Text(locales.CreateRepository)
						})
				})
			})
		})
	})
}

func (a *app) missingRepoView() {
	ui.Column().Style(stGrow, s.Width(s.Fill), stCenter, s.Padding(32), s.Gap(12)).Children(func() {
		ui.Icon(icoAlert).Style(s.Width(28), s.Height(28), s.TextColor(s.Palette.Danger))
		ui.Text(locales.MissingRepository).Style(s.FontSize(18), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text(func() string {
			return locales.MissingRepositoryHint(a.activePath.Get())
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.MaxWidth(420))
		ui.Button("").
			Style(stPillBtn, s.Margin(6, 0, 0, 0), s.TextColor(s.Palette.Danger)).
			OnClick(func() { a.removeRepo(a.activePath.Peek()) }).
			Children(func() { ui.Text(locales.RemoveFromTreen) })
	})
}
