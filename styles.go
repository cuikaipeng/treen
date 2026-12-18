package main

import (
	s "github.com/egoist/mygo/style"
)

const monoFont = "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace"

// Shared constant style bundles (decoded once by MyGo).
var (
	stFill    = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	stGrow    = s.Of(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
	stGrowRow = s.Of(s.Grow(1), s.MinWidth(0))
	stGrowCol = s.Of(s.Grow(1), s.MinHeight(0))
	stCenter  = s.Of(s.Align(s.Center), s.Justify(s.Center))

	stIcon12 = s.Of(s.Width(12), s.Height(12))
	stIcon13 = s.Of(s.Width(13), s.Height(13))
	stIcon14 = s.Of(s.Width(14), s.Height(14))
	stIcon15 = s.Of(s.Width(15), s.Height(15))
	stIcon16 = s.Of(s.Width(16), s.Height(16))

	stGhostBtn = s.Of(
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Padding(5, 7),
		s.Radius(6),
		s.Gap(5),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(s.Palette.Text),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(ghostHoverColor)),
		s.Pressed(s.Background(ghostPressColor)),
		s.Disabled(s.Opacity(0.4)),
	)

	stIconBtn = s.Of(
		stGhostBtn,
		s.Width(28),
		s.Height(28),
		s.Padding(0),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(ghostHoverColor), s.TextColor(s.Palette.Text)),
	)

	stOutlineBtn = s.Of(
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Padding(5, 11),
		s.Height(30),
		s.Radius(7),
		s.Gap(6),
		s.FontSize(12.5),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.Text),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Disabled(s.Opacity(0.45)),
	)

	stPillBtn = s.Of(
		stOutlineBtn,
		s.Radius(999),
		s.Padding(5, 14),
		s.Height(32),
	)

	stPillPrimary = s.Of(
		s.Background(s.Palette.Accent),
		s.BorderWidth(0),
		s.Radius(999),
		s.Padding(5, 14),
		s.Height(32),
		s.Gap(6),
		s.FontSize(12.5),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.AccentText),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.AccentHover)),
		s.Pressed(s.Background(s.Palette.AccentPressed)),
		s.Disabled(s.Opacity(0.45)),
	)

	stPrimaryBtn = s.Of(
		s.Background(s.Palette.Accent),
		s.BorderWidth(0),
		s.Radius(7),
		s.Padding(6, 12),
		s.Height(32),
		s.Gap(6),
		s.FontSize(12.5),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.AccentText),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.AccentHover)),
		s.Pressed(s.Background(s.Palette.AccentPressed)),
		s.Disabled(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.TextMuted), s.Opacity(0.78), s.BorderWidth(1), s.BorderColor(s.Palette.Border)),
	)

	stDangerBtn = s.Of(
		s.Background(s.Palette.Danger),
		s.BorderWidth(0),
		s.Radius(7),
		s.Padding(6, 12),
		s.Height(32),
		s.Gap(6),
		s.FontSize(12.5),
		s.FontWeight(s.Medium),
		s.TextColor(s.Hex("#ffffff")),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Opacity(0.88)),
		s.Pressed(s.Opacity(0.76)),
		s.Disabled(s.Opacity(0.45)),
	)

	stDangerGhost = s.Of(
		stGhostBtn,
		s.Padding(4, 8),
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(dangerHoverBg), s.TextColor(s.Palette.Danger)),
	)

	stSectionLabel = s.Of(
		s.FontSize(12.5),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
	)

	stFieldLabel = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
	)

	stMonoSmall = s.Of(
		s.Font(monoFont),
		s.FontSize(11),
		s.FontFeatures("tnum"),
	)

	stTabular = s.FontFeatures("tnum")

	stMenuRow = s.Of(
		s.Width(s.Fill),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Padding(7, 10),
		s.Radius(6),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.FontSize(12.5),
		s.TextColor(s.Palette.Text),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(rowHoverColor)),
		s.Pressed(s.Background(rowPressColor)),
		s.Disabled(s.Opacity(0.4)),
	)

	stDialogPanel = s.Of(
		s.Padding(20),
		s.Gap(14),
		s.Radius(12),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)

	stPopoverPanel = s.Of(
		s.Padding(6),
		s.Gap(2),
		s.Radius(10),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
)
