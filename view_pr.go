package main

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/cuikaipeng/treen/internal/github"
	"github.com/cuikaipeng/treen/locales"
)

func (a *app) checkDotColor(state string) s.Color {
	switch state {
	case "success", "neutral":
		return s.Palette.Success
	case "failure":
		return s.Palette.Danger
	case "pending":
		return s.Palette.Warning
	default:
		return a.pal().faint
	}
}

func checkSummaryText(sum *github.CheckSummary) string {
	if sum == nil || sum.Total == 0 {
		return ""
	}
	switch sum.State {
	case "failure":
		return locales.ChecksFailed(strconv.Itoa(sum.Failed), strconv.Itoa(sum.Total))
	case "pending":
		return locales.ChecksPending(strconv.Itoa(sum.Pending))
	default:
		return locales.ChecksPassed(strconv.Itoa(sum.Passed), strconv.Itoa(sum.Total))
	}
}

func (a *app) checkDotView(sumFn func() *github.CheckSummary) {
	ui.Show(func() bool {
		sum := sumFn()
		return sum != nil && sum.State != ""
	}, func() {
		ui.Box().
			Tooltip(func() string { return checkSummaryText(sumFn()) }).
			Style(
				s.Width(7),
				s.Height(7),
				s.Radius(999),
				s.Shrink(0),
				s.Background(func() s.Color {
					if sum := sumFn(); sum != nil {
						return a.checkDotColor(sum.State)
					}
					return s.Transparent
				}),
			)
	})
}

func (a *app) prPreviewDialogView(pr *github.PullRequest, panel ui.Element) {
	panel.Label(pr.Title).Style(
		s.Width(640),
		s.MaxHeight(680),
		s.Padding(0),
		s.Radius(12),
		s.Overflow(s.Clip),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color { return a.pal().hair }),
		s.Background(func() s.Color { return a.pal().sheet }),
	)

	live := func() *github.PullRequest {
		if cur := a.previewPR.Get(); cur != nil {
			return cur
		}
		return pr
	}

	// Header.
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(16, 20, 12, 20),
		s.Gap(8),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(func() s.Color { return a.pal().hair2 }),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
			col := s.Palette.Success
			if pr.Draft {
				col = s.Palette.TextMuted
			}
			ui.Icon(icoPR).Style(stIcon16, s.TextColor(col), s.Margin(3, 0, 0, 0), s.Shrink(0))
			ui.Text(func() string {
				cur := live()
				return fmt.Sprintf("%s  #%d", cur.Title, cur.Number)
			}).Style(stGrowRow, s.FontSize(15.5), s.FontWeight(s.Semibold), s.LineHeight(1.3), s.TextColor(s.Palette.Text))
			ui.Button("").Label(locales.Close).Style(stIconBtn, s.Shrink(0)).OnClick(a.closePRPreview).Children(func() {
				ui.Icon(icoClose).Style(stIcon14)
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(7), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Show(func() bool { return live().Draft }, func() {
				ui.Text(locales.Draft).Style(
					s.FontSize(10.5),
					s.FontWeight(s.Semibold),
					s.Padding(2, 7),
					s.Radius(999),
					s.Background(func() s.Color { return a.pal().pillBg }),
					s.TextColor(s.Palette.TextMuted),
				)
			})

			ui.Show(func() bool {
				sum := a.previewPRChecks.Get()
				return sum != nil && sum.Total > 0
			}, func() {
				ui.Row().Style(
					s.Gap(5),
					s.Align(s.Center),
					s.Padding(2, 8),
					s.Radius(999),
					s.Background(func() s.Color {
						p := a.pal()
						if sum := a.previewPRChecks.Get(); sum != nil {
							switch sum.State {
							case "failure":
								return p.delBg
							case "pending":
								return p.modBg
							default:
								return p.addedBg
							}
						}
						return p.pillBg
					}),
				).Children(func() {
					a.checkDotView(a.previewPRChecks.Get)
					ui.Text(func() string { return checkSummaryText(a.previewPRChecks.Get()) }).Style(
						s.FontSize(10.5),
						s.FontWeight(s.Semibold),
						s.TextColor(func() s.Color {
							if sum := a.previewPRChecks.Get(); sum != nil {
								return a.checkDotColor(sum.State)
							}
							return s.Palette.TextMuted
						}),
					)
				})
			})

			ui.Text(func() string { return "@" + live().User.Login }).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			ui.Text("·").Style(s.FontSize(12), s.TextColor(func() s.Color { return a.pal().faint }))
			ui.Text(func() string {
				cur := live()
				return cur.Head.Ref + " → " + cur.Base.Ref
			}).Style(
				stMonoSmall,
				s.Padding(1, 6),
				s.Radius(4),
				s.Background(func() s.Color { return a.pal().pillBg }),
				s.TextColor(s.Palette.TextMuted),
			)

			ui.Show(func() bool { return live().ChangedFiles > 0 }, func() {
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("+%d", live().Additions) }).Style(stMonoSmall, s.FontWeight(s.Semibold), s.TextColor(s.Palette.Success))
					ui.Text(func() string { return fmt.Sprintf("−%d", live().Deletions) }).Style(stMonoSmall, s.FontWeight(s.Semibold), s.TextColor(s.Palette.Danger))
				})
			})

			ui.Show(a.previewPRLoading, func() {
				ui.Spinner().Style(s.Width(12), s.Height(12))
			})
		})

		ui.Show(func() bool { return len(live().Labels) > 0 }, func() {
			ui.Row().Style(s.Gap(5), s.Wrap(true)).Children(func() {
				ui.For(func() []github.Label { return live().Labels }, func(l github.Label) string { return l.Name }, func(l github.Label) {
					ui.Text(l.Name).Style(
						s.FontSize(10.5),
						s.FontWeight(s.Medium),
						s.Padding(1.5, 7),
						s.Radius(999),
						s.Background(func() s.Color { return a.pal().pillBg }),
						s.TextColor(s.Palette.Text),
					)
				})
			})
		})
	})

	// Scrollable Markdown body + CI checks list.
	ui.ScrollView().Style(stGrow, s.Width(s.Fill), s.Padding(16, 20)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			ui.Show(
				func() bool { return strings.TrimSpace(live().Body) == "" },
				func() {
					ui.Text(locales.PrNoDescription).Style(s.FontSize(13), s.Italic(true), s.TextColor(s.Palette.TextMuted))
				},
				func() {
					markdown.View(func() string { return live().Body }, &a.mdOpts).Style(s.Width(s.Fill))
				},
			)

			ui.Show(func() bool {
				sum := a.previewPRChecks.Get()
				return sum != nil && len(sum.Checks) > 0
			}, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Gap(6),
					s.Padding(12, 14),
					s.Radius(8),
					s.BorderWidth(1),
					s.BorderColor(func() s.Color { return a.pal().hair2 }),
					s.Background(func() s.Color { return a.pal().list }),
				).Children(func() {
					ui.Text(locales.Checks).Style(stSectionLabel)
					ui.For(func() []github.CheckItem {
						if sum := a.previewPRChecks.Get(); sum != nil {
							return sum.Checks
						}
						return nil
					}, func(ch github.CheckItem) string { return ch.Name + ":" + ch.State }, func(ch github.CheckItem) {
						row := ui.Row().Style(
							s.Width(s.Fill),
							s.Padding(4, 6),
							s.Radius(5),
							s.Gap(8),
							s.Align(s.Center),
						)
						if ch.HTMLURL != "" {
							row.Style(s.Cursor(s.CursorPointer), s.Hover(s.Background(rowHoverColor))).
								OnClick(func() { a.openURL(ch.HTMLURL) })
						}
						row.Children(func() {
							ui.Box().Style(s.Width(7), s.Height(7), s.Radius(999), s.Shrink(0), s.Background(func() s.Color { return a.checkDotColor(ch.State) }))
							ui.Text(ch.Name).Style(stGrowRow, s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true))
							label := ch.Conclusion
							if label == "" {
								label = ch.State
							}
							ui.Text(label).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
							if ch.HTMLURL != "" {
								ui.Icon(icoExternal).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
							}
						})
					})
				})
			})
		})
	})

	// Footer.
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(12, 20),
		s.Gap(8),
		s.Align(s.Center),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(func() s.Color { return a.pal().hair2 }),
	).Children(func() {
		ui.Text(func() string { return formatRelativeTime(live().UpdatedAt) }).Style(s.FontSize(11.5), s.TextColor(func() s.Color { return a.pal().faint }))
		ui.Spacer()
		ui.Button("").
			Style(stOutlineBtn, s.Height(30)).
			OnClick(func() {
				if u := live().HTMLURL; u != "" {
					a.openURL(u)
				}
			}).
			Children(func() {
				ui.Icon(icoExternal).Style(stIcon13)
				ui.Text(locales.OpenInBrowser)
			})
		ui.Button("").
			Key("pr-preview-checkout").
			Disabled(a.busy).
			Style(stPrimaryBtn, s.Height(30)).
			OnClick(func() {
				cur := *live()
				a.closePRPreview()
				a.checkoutPR(cur)
			}).
			Children(func() {
				ui.Icon(icoBranch).Style(stIcon13)
				ui.Text(locales.Checkout)
			})
	})
}
