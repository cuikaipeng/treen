package main

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/treen/locales"
)

func (a *app) squashDialogView(panel ui.Element) {
	panel.Label(locales.Squash).Style(
		stDialogPanel,
		s.Width(460),
		s.Background(func() s.Color { return a.pal().sheet }),
	)

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Text(func() string {
			return locales.SquashTitle(strconv.Itoa(a.squashCount.Get()))
		}).Style(s.FontSize(15.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Spacer()
		ui.Button("").Label(locales.Close).Style(stIconBtn).OnClick(func() { a.squashOpen.Set(false) }).Children(func() {
			ui.Icon(icoClose).Style(stIcon14)
		})
	})

	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(locales.SummaryPlaceholder).Style(stFieldLabel)
		ui.TextInput(a.squashSummary).
			Placeholder(locales.SummaryPlaceholder).
			OnSubmit(a.submitSquash).
			Label(locales.SummaryPlaceholder).
			Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
	})

	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(locales.DescriptionPlaceholder).Style(stFieldLabel)
		ui.TextArea(a.squashDesc).
			Placeholder(locales.DescriptionPlaceholder).
			Lines(4, 8).
			Label(locales.DescriptionPlaceholder).
			Style(s.Width(s.Fill), s.MinHeight(90), s.FontSize(12.5))
	})

	ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
		ui.Button("").Style(stOutlineBtn).OnClick(func() { a.squashOpen.Set(false) }).Children(func() { ui.Text(locales.Cancel) })
		ui.Button("").
			Key("confirm-squash").
			Style(stPrimaryBtn).
			Disabled(func() bool { return a.busy.Get() || strings.TrimSpace(a.squashSummary.Get()) == "" }).
			OnClick(a.submitSquash).
			Children(func() {
				ui.Show(a.busy, func() { ui.Spinner().Style(stIcon13) })
				ui.Text(locales.SquashConfirm)
			})
	})
}

func (a *app) newTagDialogView(panel ui.Element) {
	panel.Label(locales.CreateTagTitle).Style(
		stDialogPanel,
		s.Width(400),
		s.Background(func() s.Color { return a.pal().sheet }),
	)

	ui.Text(locales.CreateTagTitle).Style(s.FontSize(15.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))

	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(locales.TagName).Style(stFieldLabel)
		ui.TextInput(a.newTagName).
			Placeholder(locales.TagNamePlaceholder).
			OnSubmit(a.submitCreateTag).
			Label(locales.TagName).
			Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
	})

	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(locales.TagMessage).Style(stFieldLabel)
		ui.TextArea(a.newTagMessage).
			Placeholder(locales.TagMessagePlaceholder).
			Lines(2, 5).
			Label(locales.TagMessage).
			Style(s.Width(s.Fill), s.MinHeight(64), s.FontSize(12.5))
	})

	ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
		ui.Button("").Style(stOutlineBtn).OnClick(func() { a.newTagOpen.Set(false) }).Children(func() { ui.Text(locales.Cancel) })
		ui.Button("").
			Key("confirm-create-tag").
			Style(stPrimaryBtn).
			Disabled(func() bool { return a.busy.Get() || strings.TrimSpace(a.newTagName.Get()) == "" }).
			OnClick(a.submitCreateTag).
			Children(func() { ui.Text(locales.CreateTag) })
	})
}

func (a *app) repoSettingsDialogView(panel ui.Element) {
	panel.Label(locales.RepoSettingsTitle).Style(
		stDialogPanel,
		s.Width(500),
		s.Background(func() s.Color { return a.pal().sheet }),
	)

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Text(locales.RepoSettingsTitle).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Spacer()
		ui.Button("").Label(locales.Close).Style(stIconBtn).OnClick(func() { a.repoSettingsOpen.Set(false) }).Children(func() {
			ui.Icon(icoClose).Style(stIcon14)
		})
	})

	a.pillTabs(a.repoSettingsTab, []func() string{
		locales.RemoteTab,
		locales.GitConfigTab,
		locales.IgnoredFilesTab,
	}, nil)

	ui.DynamicOn(a.repoSettingsTab.Get, func(tab int) {
		switch tab {
		case 0:
			ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.MinHeight(120)).Children(func() {
				ui.Text(func() string {
					name := a.repoSettingsRemoteName.Get()
					if name == "" {
						name = "origin"
					}
					return locales.PrimaryRemote(name)
				}).Style(stFieldLabel)
				ui.TextInput(a.repoSettingsRemoteURL).
					Placeholder(locales.RemoteURLPlaceholder).
					Label(locales.RemoteTab).
					Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
			})
		case 1:
			ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.MinHeight(120)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Text(locales.GitUserName).Style(stFieldLabel)
					ui.TextInput(a.repoSettingsUserName).
						Label(locales.GitUserName).
						Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Text(locales.GitUserEmail).Style(stFieldLabel)
					ui.TextInput(a.repoSettingsUserEmail).
						Label(locales.GitUserEmail).
						Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
				})
				ui.Text(func() string {
					return locales.GitConfigHint(a.repoSettingsGlobalFallback.Get())
				}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
			})
		default:
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.Text(locales.GitignoreHint).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				ui.TextArea(a.repoSettingsIgnore).
					Lines(8, 12).
					Label(locales.IgnoredFilesTab).
					Style(
						s.Width(s.Fill),
						s.MinHeight(180),
						s.MaxHeight(260),
						s.Font(monoFont),
						s.FontSize(12),
						s.Background(func() s.Color { return a.pal().list }),
					)
			})
		}
	})

	ui.Show(func() bool { return a.repoSettingsErr.Get() != "" }, func() {
		ui.Text(a.repoSettingsErr).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
	})

	ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
		ui.Button("").Style(stOutlineBtn).OnClick(func() { a.repoSettingsOpen.Set(false) }).Children(func() { ui.Text(locales.Cancel) })
		ui.Button("").
			Key("save-repo-settings").
			Style(stPrimaryBtn).
			Disabled(a.busy).
			OnClick(a.saveRepoSettings).
			Children(func() { ui.Text(locales.Save) })
	})
}

func (a *app) groupDialogView(repoPath string, panel ui.Element) {
	panel.Label(locales.SetGroupTitle).Style(
		stDialogPanel,
		s.Width(400),
		s.Background(func() s.Color { return a.pal().sheet }),
	)
	ui.Text(locales.SetGroupTitle).Style(s.FontSize(15.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
		ui.Text(locales.GroupName).Style(stFieldLabel)
		ui.TextInput(a.groupDialogDraft).
			Placeholder(locales.GroupNamePlaceholder).
			OnSubmit(a.saveRepoGroup).
			Label(locales.GroupName).
			Style(s.Width(s.Fill), s.Height(32), s.FontSize(12.5))
	})
	ui.Show(func() bool { return len(a.repoGroups()) > 0 }, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
			ui.For(a.repoGroups, func(g string) string { return g }, func(g string) {
				ui.Button("").
					Style(stOutlineBtn, s.Height(24), s.Radius(999), s.Padding(0, 10), s.FontSize(11.5)).
					OnClick(func() { a.groupDialogDraft.Set(g) }).
					Children(func() { ui.Text(g) })
			})
		})
	})
	ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
		ui.Button("").Style(stOutlineBtn).OnClick(func() { a.groupDialogPath.Set("") }).Children(func() { ui.Text(locales.Cancel) })
		ui.Button("").
			Key("save-repo-group").
			Style(stPrimaryBtn).
			OnClick(a.saveRepoGroup).
			Children(func() { ui.Text(locales.Save) })
	})
}

type intChoiceOpt struct {
	value int
	label func() string
}

func (a *app) intChoice(sig *ui.Signal[int], opts []intChoiceOpt, onPick func(int)) {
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
				Key("ichoice-" + strconv.Itoa(o.value)).
				Label(o.label).
				Style(
					s.Height(25),
					s.Padding(0, 9),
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
