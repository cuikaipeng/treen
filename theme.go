package main

import (
	"hash/fnv"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const (
	themeFrost    = "frost"    // Default: vibrancy sidebar + floating island
	themeInk      = "ink"      // Zero-shadow Swiss hairlines · Paper & Obsidian
	themeGraphite = "graphite" // Command titlebar · monograms · status footer
	themeGrove    = "grove"    // Twin floating cards · Nordic Mist & Velvet Pine
)

func normalizeThemeName(v string) string {
	switch v {
	case themeFrost, themeInk, themeGraphite, themeGrove:
		return v
	case "paper", "obsidian":
		return themeInk
	default:
		return themeFrost
	}
}

// palette holds Treen's full visual & structural design tokens for one
// theme × appearance pair (4 distinct themes × Light/Dark = 8 calibrated presets).
type palette struct {
	id   string
	dark bool

	// Surface hierarchy
	shell            s.Color // opaque window backdrop & sidebar fallback
	vibrantShell     s.Color // delicate tint layered over macOS Vibrancy / Win11 Mica
	list             s.Color // secondary list column (Changes / History)
	card             s.Color // primary workspace surface & diff canvas
	sheet            s.Color // lifted inputs, popovers, dialogs, commit card
	well             s.Color // recessed secondary region (Grove commit well / Graphite frame)
	activeRepoBg     s.Color // selected repository background in sidebar
	activeRepoBorder s.Color // selected repository border in sidebar

	// Borders & text helpers
	hair  s.Color // 1px structural divider
	hair2 s.Color // 1px subtle internal divider
	faint s.Color // placeholders, timestamps, line numbers

	// Brand & interactive accents
	brand      s.Color // signature theme accent (Cobalt / Vermilion-Ember / Indigo / Pine-Mint)
	brandSoft  s.Color // low-alpha brand wash for pills & badges
	brandText  s.Color // readable foreground over brand
	link       s.Color
	pillBg     s.Color // segmented control track & micro badge fill
	pillActive s.Color // raised active segment inside pillBg
	selRow     s.Color // selected row inside list/history

	// Checkbox overrides (keeps Ink dark checkboxes warm-white while keeping Ember surgical)
	checkBg s.Color
	checkFg s.Color

	// Semantic status tints
	addedBg s.Color
	modBg   s.Color
	delBg   s.Color
	renBg   s.Color
	warnBg  s.Color

	// Diff editor tint colors (tuned to stay airy and legible in both Light & Dark)
	diffAdded    s.Color
	diffDeleted  s.Color
	diffModified s.Color

	// Structural & geometric theme personality
	useVibrancy     bool    // A: translucent native VibrancySidebar behind fixed repo list
	floatingIsland  bool    // A: single 13px inset floating workspace island
	twinCards       bool    // D: twin sibling 14px floating cards (Changes card + Diff sheet)
	topBarTabs      bool    // A & B: Changes | History lives in top toolbar (frees middle list height)
	underlineTabs   bool    // B: 2px razor underline tabs in continuous architectural top bar
	commandTitlebar bool    // C: full-width titlebar with centered ⌘K command pill
	showStatusBar   bool    // C: 26px bottom developer telemetry footer bar
	repoMonograms   bool    // C: 22x22 deterministic squircle 2-letter monograms per repo
	dotFileBadges   bool    // A & D: clean semantic status dots (B & C use crisp unboxed mono letters)
	commitCard      bool    // A & C: unified floating Commit card with integrated Amend & Commit row
	recessedCommit  bool    // D: soft-tinted recessed commit well inside Changes floating card
	sharpStyle      bool    // B: architectural 4px radii, uppercase eyebrows, zero shadows
	framedDiff      bool    // C: inner padded framed diff code sheet
	noShadows       bool    // B: strictly zero drop shadows
	cardRadius      float32 // outer workspace card radius
	rowRadius       float32 // sidebar / list row radius
	btnRadius       float32 // primary CTA radius
	swatch1         s.Color // preview swatch 1 (shell)
	swatch2         s.Color // preview swatch 2 (card)
	swatch3         s.Color // preview swatch 3 (accent)
}

var (
	// Constant adaptive hover/pressed tints (required inside s.Hover/s.Pressed).
	rowHoverColor   = s.LightDark(s.RGBA(15, 23, 42, 0.045), s.RGBA(255, 255, 255, 0.05))
	rowPressColor   = s.LightDark(s.RGBA(15, 23, 42, 0.075), s.RGBA(255, 255, 255, 0.085))
	ghostHoverColor = s.LightDark(s.RGBA(15, 23, 42, 0.06), s.RGBA(255, 255, 255, 0.08))
	ghostPressColor = s.LightDark(s.RGBA(15, 23, 42, 0.10), s.RGBA(255, 255, 255, 0.12))
	dangerHoverBg   = s.LightDark(s.RGBA(209, 59, 36, 0.10), s.RGBA(255, 90, 60, 0.15))

	// Shadows (calibrated per light/dark & elevation tier).
	lightIslandShadows = []s.BoxShadow{
		{Y: 1, Blur: 3, Color: s.RGBA(15, 23, 42, 0.06)},
		{Y: 8, Blur: 26, Color: s.RGBA(15, 23, 42, 0.06)},
	}
	darkIslandShadows = []s.BoxShadow{
		{Y: 6, Blur: 24, Color: s.RGBA(0, 0, 0, 0.45)},
		{Y: 1, Color: s.RGBA(255, 255, 255, 0.06), Inset: true},
	}
	lightCardShadows = []s.BoxShadow{
		{Y: 1, Blur: 3, Color: s.RGBA(20, 32, 27, 0.05)},
		{Y: 6, Blur: 22, Color: s.RGBA(20, 32, 27, 0.045)},
	}
	darkCardShadows = []s.BoxShadow{
		{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, 0.40)},
		{Y: 1, Color: s.RGBA(255, 255, 255, 0.05), Inset: true},
	}
	lightPillShadows = []s.BoxShadow{
		{Y: 1, Blur: 2, Color: s.RGBA(15, 23, 42, 0.08)},
	}
	darkPillShadows = []s.BoxShadow{
		{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.35)},
		{Y: 1, Color: s.RGBA(255, 255, 255, 0.07), Inset: true},
	}
	lightComposerShadows = []s.BoxShadow{
		{Y: 2, Blur: 10, Color: s.RGBA(15, 23, 42, 0.05)},
	}
	darkComposerShadows = []s.BoxShadow{
		{Y: 3, Blur: 12, Color: s.RGBA(0, 0, 0, 0.32)},
		{Y: 1, Color: s.RGBA(255, 255, 255, 0.055), Inset: true},
	}

	// ─────────────────────────────────────────────────────────────────────────
	// Frost (Default) — Frosted Vibrancy Sidebar + Floating Island
	// ─────────────────────────────────────────────────────────────────────────
	frostLightPal = palette{
		id:               themeFrost,
		shell:            s.Hex("#e7ecf4"),
		vibrantShell:     s.Transparent,
		list:             s.Hex("#f7f8fb"),
		card:             s.Hex("#ffffff"),
		sheet:            s.Hex("#ffffff"),
		well:             s.Hex("#f9fafc"),
		activeRepoBg:     s.Hex("#ffffff"),
		activeRepoBorder: s.RGBA(15, 23, 42, 0.09),
		hair:             s.RGBA(15, 23, 42, 0.085),
		hair2:            s.RGBA(15, 23, 42, 0.05),
		faint:            s.Hex("#959dab"),
		brand:            s.Hex("#2563eb"),
		brandSoft:        s.RGBA(37, 99, 235, 0.10),
		brandText:        s.Hex("#ffffff"),
		link:             s.Hex("#2563eb"),
		pillBg:           s.RGBA(15, 23, 42, 0.055),
		pillActive:       s.Hex("#ffffff"),
		selRow:           s.RGBA(37, 99, 235, 0.08),
		checkBg:          s.Hex("#2563eb"),
		checkFg:          s.Hex("#ffffff"),
		addedBg:          s.RGBA(22, 163, 74, 0.11),
		modBg:            s.RGBA(217, 119, 6, 0.12),
		delBg:            s.RGBA(220, 38, 38, 0.11),
		renBg:            s.RGBA(37, 99, 235, 0.11),
		warnBg:           s.RGBA(217, 119, 6, 0.10),
		diffAdded:        s.Hex("#16a34a"),
		diffDeleted:      s.Hex("#dc2626"),
		diffModified:     s.Hex("#d97706"),
		useVibrancy:      true,
		floatingIsland:   true,
		topBarTabs:       true,
		dotFileBadges:    true,
		commitCard:       true,
		cardRadius:       13,
		rowRadius:        9,
		btnRadius:        999,
		swatch1:          s.Hex("#dce6f5"),
		swatch2:          s.Hex("#ffffff"),
		swatch3:          s.Hex("#2563eb"),
	}

	frostDarkPal = palette{
		id:               themeFrost,
		dark:             true,
		shell:            s.Hex("#0f1218"),
		vibrantShell:     s.Transparent,
		list:             s.Hex("#0e1117"),
		card:             s.Hex("#13161e"),
		sheet:            s.Hex("#1a1e28"),
		well:             s.Hex("#161a23"),
		activeRepoBg:     s.Hex("#232836"),
		activeRepoBorder: s.RGBA(255, 255, 255, 0.10),
		hair:             s.RGBA(255, 255, 255, 0.085),
		hair2:            s.RGBA(255, 255, 255, 0.05),
		faint:            s.Hex("#586173"),
		brand:            s.Hex("#5b9bff"),
		brandSoft:        s.RGBA(91, 155, 255, 0.15),
		brandText:        s.Hex("#0b101a"),
		link:             s.Hex("#6ea8ff"),
		pillBg:           s.RGBA(255, 255, 255, 0.065),
		pillActive:       s.Hex("#242937"),
		selRow:           s.RGBA(91, 155, 255, 0.12),
		checkBg:          s.Hex("#5b9bff"),
		checkFg:          s.Hex("#0c111b"),
		addedBg:          s.RGBA(52, 211, 153, 0.14),
		modBg:            s.RGBA(251, 191, 36, 0.15),
		delBg:            s.RGBA(248, 113, 113, 0.15),
		renBg:            s.RGBA(91, 155, 255, 0.16),
		warnBg:           s.RGBA(251, 191, 36, 0.13),
		diffAdded:        s.Hex("#34d399"),
		diffDeleted:      s.Hex("#f87171"),
		diffModified:     s.Hex("#fbbf24"),
		useVibrancy:      true,
		floatingIsland:   true,
		topBarTabs:       true,
		dotFileBadges:    true,
		commitCard:       true,
		cardRadius:       13,
		rowRadius:        9,
		btnRadius:        999,
		swatch1:          s.Hex("#182032"),
		swatch2:          s.Hex("#13161e"),
		swatch3:          s.Hex("#5b9bff"),
	}

	// ─────────────────────────────────────────────────────────────────────────
	// Ink — Zero-Shadow Swiss Hairlines · Paper & True Obsidian
	// ─────────────────────────────────────────────────────────────────────────
	inkLightPal = palette{
		id:               themeInk,
		shell:            s.Hex("#efece4"),
		vibrantShell:     s.Hex("#efece4"),
		list:             s.Hex("#f7f5f0"),
		card:             s.Hex("#fdfcf9"),
		sheet:            s.Hex("#fdfcf9"),
		well:             s.Hex("#f5f2ea"),
		activeRepoBg:     s.Hex("#f7f5f0"),
		activeRepoBorder: s.RGBA(20, 20, 19, 0.07),
		hair:             s.RGBA(20, 20, 19, 0.105),
		hair2:            s.RGBA(20, 20, 19, 0.055),
		faint:            s.Hex("#9f9a8f"),
		brand:            s.Hex("#c94a1a"),
		brandSoft:        s.RGBA(201, 74, 26, 0.10),
		brandText:        s.Hex("#fdfcf9"),
		link:             s.Hex("#c94a1a"),
		pillBg:           s.RGBA(20, 20, 19, 0.055),
		pillActive:       s.Hex("#ffffff"),
		selRow:           s.RGBA(20, 20, 19, 0.055),
		checkBg:          s.Hex("#141413"),
		checkFg:          s.Hex("#fdfcf9"),
		addedBg:          s.RGBA(34, 134, 58, 0.10),
		modBg:            s.RGBA(184, 118, 11, 0.12),
		delBg:            s.RGBA(209, 59, 36, 0.11),
		renBg:            s.RGBA(47, 91, 234, 0.11),
		warnBg:           s.RGBA(184, 118, 11, 0.10),
		diffAdded:        s.Hex("#22863a"),
		diffDeleted:      s.Hex("#d13b24"),
		diffModified:     s.Hex("#b8760b"),
		topBarTabs:       true,
		underlineTabs:    true,
		sharpStyle:       true,
		noShadows:        true,
		cardRadius:       0,
		rowRadius:        0,
		btnRadius:        4,
		swatch1:          s.Hex("#efece4"),
		swatch2:          s.Hex("#fdfcf9"),
		swatch3:          s.Hex("#c94a1a"),
	}

	inkDarkPal = palette{
		id:               themeInk,
		dark:             true,
		shell:            s.Hex("#050505"),
		vibrantShell:     s.Hex("#050505"),
		list:             s.Hex("#0a0a0a"),
		card:             s.Hex("#0f0f0e"),
		sheet:            s.Hex("#151514"),
		well:             s.Hex("#0c0c0b"),
		activeRepoBg:     s.Hex("#0f0f0e"),
		activeRepoBorder: s.RGBA(255, 255, 255, 0.07),
		hair:             s.RGBA(255, 255, 255, 0.10),
		hair2:            s.RGBA(255, 255, 255, 0.055),
		faint:            s.Hex("#5c5b56"),
		brand:            s.Hex("#ff6e1a"),
		brandSoft:        s.RGBA(255, 110, 26, 0.14),
		brandText:        s.Hex("#050505"),
		link:             s.Hex("#ff8b47"),
		pillBg:           s.RGBA(255, 255, 255, 0.06),
		pillActive:       s.Hex("#1f1f1d"),
		selRow:           s.RGBA(255, 255, 255, 0.055),
		checkBg:          s.Hex("#e6e4dd"),
		checkFg:          s.Hex("#050505"),
		addedBg:          s.RGBA(61, 220, 132, 0.13),
		modBg:            s.RGBA(255, 176, 32, 0.14),
		delBg:            s.RGBA(255, 90, 60, 0.14),
		renBg:            s.RGBA(91, 157, 255, 0.14),
		warnBg:           s.RGBA(255, 110, 26, 0.13),
		diffAdded:        s.Hex("#3ddc84"),
		diffDeleted:      s.Hex("#ff5a3c"),
		diffModified:     s.Hex("#ffb020"),
		topBarTabs:       true,
		underlineTabs:    true,
		sharpStyle:       true,
		noShadows:        true,
		cardRadius:       0,
		rowRadius:        0,
		btnRadius:        4,
		swatch1:          s.Hex("#050505"),
		swatch2:          s.Hex("#0f0f0e"),
		swatch3:          s.Hex("#ff6e1a"),
	}

	// ─────────────────────────────────────────────────────────────────────────
	// Graphite — Command Titlebar · Monograms · Framed Diff · Status Bar
	// ─────────────────────────────────────────────────────────────────────────
	graphiteLightPal = palette{
		id:               themeGraphite,
		shell:            s.Hex("#eef0f5"),
		vibrantShell:     s.Hex("#eef0f5"),
		list:             s.Hex("#f8f9fc"),
		card:             s.Hex("#ffffff"),
		sheet:            s.Hex("#ffffff"),
		well:             s.Hex("#f3f5f9"),
		activeRepoBg:     s.Hex("#ffffff"),
		activeRepoBorder: s.RGBA(15, 23, 42, 0.085),
		hair:             s.RGBA(15, 23, 42, 0.085),
		hair2:            s.RGBA(15, 23, 42, 0.05),
		faint:            s.Hex("#94a0b4"),
		brand:            s.Hex("#4f5bd5"),
		brandSoft:        s.RGBA(79, 91, 213, 0.11),
		brandText:        s.Hex("#ffffff"),
		link:             s.Hex("#4f5bd5"),
		pillBg:           s.RGBA(15, 23, 42, 0.055),
		pillActive:       s.Hex("#ffffff"),
		selRow:           s.RGBA(79, 91, 213, 0.085),
		checkBg:          s.Hex("#4f5bd5"),
		checkFg:          s.Hex("#ffffff"),
		addedBg:          s.RGBA(16, 185, 129, 0.11),
		modBg:            s.RGBA(217, 119, 6, 0.12),
		delBg:            s.RGBA(220, 38, 38, 0.11),
		renBg:            s.RGBA(79, 91, 213, 0.11),
		warnBg:           s.RGBA(217, 119, 6, 0.10),
		diffAdded:        s.Hex("#059669"),
		diffDeleted:      s.Hex("#dc2626"),
		diffModified:     s.Hex("#d97706"),
		commandTitlebar:  true,
		showStatusBar:    true,
		repoMonograms:    true,
		commitCard:       true,
		framedDiff:       true,
		cardRadius:       0,
		rowRadius:        7,
		btnRadius:        6,
		swatch1:          s.Hex("#eef0f5"),
		swatch2:          s.Hex("#ffffff"),
		swatch3:          s.Hex("#4f5bd5"),
	}

	graphiteDarkPal = palette{
		id:               themeGraphite,
		dark:             true,
		shell:            s.Hex("#0e1016"),
		vibrantShell:     s.Hex("#0e1016"),
		list:             s.Hex("#12151d"),
		card:             s.Hex("#161923"),
		sheet:            s.Hex("#1d212e"),
		well:             s.Hex("#11141c"),
		activeRepoBg:     s.Hex("#1b1f2c"),
		activeRepoBorder: s.RGBA(255, 255, 255, 0.085),
		hair:             s.RGBA(255, 255, 255, 0.08),
		hair2:            s.RGBA(255, 255, 255, 0.045),
		faint:            s.Hex("#555c70"),
		brand:            s.Hex("#6e7bf2"),
		brandSoft:        s.RGBA(110, 123, 242, 0.16),
		brandText:        s.Hex("#ffffff"),
		link:             s.Hex("#8894ff"),
		pillBg:           s.RGBA(255, 255, 255, 0.06),
		pillActive:       s.Hex("#24293a"),
		selRow:           s.RGBA(110, 123, 242, 0.13),
		checkBg:          s.Hex("#6e7bf2"),
		checkFg:          s.Hex("#ffffff"),
		addedBg:          s.RGBA(52, 211, 153, 0.13),
		modBg:            s.RGBA(251, 191, 36, 0.14),
		delBg:            s.RGBA(248, 113, 113, 0.14),
		renBg:            s.RGBA(110, 123, 242, 0.16),
		warnBg:           s.RGBA(251, 191, 36, 0.13),
		diffAdded:        s.Hex("#34d399"),
		diffDeleted:      s.Hex("#f87171"),
		diffModified:     s.Hex("#fbbf24"),
		commandTitlebar:  true,
		showStatusBar:    true,
		repoMonograms:    true,
		commitCard:       true,
		framedDiff:       true,
		cardRadius:       0,
		rowRadius:        7,
		btnRadius:        6,
		swatch1:          s.Hex("#0e1016"),
		swatch2:          s.Hex("#161923"),
		swatch3:          s.Hex("#6e7bf2"),
	}

	// ─────────────────────────────────────────────────────────────────────────
	// Grove — Twin Floating Cards · Nordic Mist & Velvet Pine
	// ─────────────────────────────────────────────────────────────────────────
	groveLightPal = palette{
		id:               themeGrove,
		shell:            s.Hex("#e6eae7"),
		vibrantShell:     s.Hex("#e6eae7"),
		list:             s.Hex("#ffffff"),
		card:             s.Hex("#ffffff"),
		sheet:            s.Hex("#ffffff"),
		well:             s.Hex("#f4f6f5"),
		activeRepoBg:     s.Hex("#ffffff"),
		activeRepoBorder: s.RGBA(20, 32, 27, 0.07),
		hair:             s.RGBA(20, 32, 27, 0.075),
		hair2:            s.RGBA(20, 32, 27, 0.045),
		faint:            s.Hex("#90a09a"),
		brand:            s.Hex("#1b6b50"),
		brandSoft:        s.RGBA(27, 107, 80, 0.10),
		brandText:        s.Hex("#ffffff"),
		link:             s.Hex("#1b6b50"),
		pillBg:           s.RGBA(20, 32, 27, 0.055),
		pillActive:       s.Hex("#ffffff"),
		selRow:           s.RGBA(27, 107, 80, 0.08),
		checkBg:          s.Hex("#1b6b50"),
		checkFg:          s.Hex("#ffffff"),
		addedBg:          s.RGBA(27, 107, 80, 0.11),
		modBg:            s.RGBA(180, 114, 12, 0.12),
		delBg:            s.RGBA(217, 64, 50, 0.11),
		renBg:            s.RGBA(27, 107, 80, 0.11),
		warnBg:           s.RGBA(180, 114, 12, 0.10),
		diffAdded:        s.Hex("#1b6b50"),
		diffDeleted:      s.Hex("#d94032"),
		diffModified:     s.Hex("#b4720c"),
		twinCards:        true,
		dotFileBadges:    true,
		recessedCommit:   true,
		cardRadius:       14,
		rowRadius:        10,
		btnRadius:        999,
		swatch1:          s.Hex("#e6eae7"),
		swatch2:          s.Hex("#ffffff"),
		swatch3:          s.Hex("#1b6b50"),
	}

	groveDarkPal = palette{
		id:               themeGrove,
		dark:             true,
		shell:            s.Hex("#0c100f"),
		vibrantShell:     s.Hex("#0c100f"),
		list:             s.Hex("#141918"),
		card:             s.Hex("#171d1b"),
		sheet:            s.Hex("#1c2321"),
		well:             s.Hex("#101514"),
		activeRepoBg:     s.Hex("#19211f"),
		activeRepoBorder: s.RGBA(220, 245, 235, 0.08),
		hair:             s.RGBA(220, 245, 235, 0.08),
		hair2:            s.RGBA(220, 245, 235, 0.045),
		faint:            s.Hex("#586762"),
		brand:            s.Hex("#38c98f"),
		brandSoft:        s.RGBA(56, 201, 143, 0.14),
		brandText:        s.Hex("#07140f"),
		link:             s.Hex("#54dba5"),
		pillBg:           s.RGBA(220, 245, 235, 0.06),
		pillActive:       s.Hex("#222b28"),
		selRow:           s.RGBA(56, 201, 143, 0.11),
		checkBg:          s.Hex("#38c98f"),
		checkFg:          s.Hex("#07140f"),
		addedBg:          s.RGBA(56, 201, 143, 0.14),
		modBg:            s.RGBA(245, 178, 56, 0.15),
		delBg:            s.RGBA(248, 113, 113, 0.15),
		renBg:            s.RGBA(56, 201, 143, 0.14),
		warnBg:           s.RGBA(245, 178, 56, 0.13),
		diffAdded:        s.Hex("#38c98f"),
		diffDeleted:      s.Hex("#f87171"),
		diffModified:     s.Hex("#f5b238"),
		twinCards:        true,
		dotFileBadges:    true,
		recessedCommit:   true,
		cardRadius:       14,
		rowRadius:        10,
		btnRadius:        999,
		swatch1:          s.Hex("#0c100f"),
		swatch2:          s.Hex("#171d1b"),
		swatch3:          s.Hex("#38c98f"),
	}

	uiThemes = map[string][2]*ui.Theme{
		themeFrost:    {buildUITheme(frostLightPal), buildUITheme(frostDarkPal)},
		themeInk:      {buildUITheme(inkLightPal), buildUITheme(inkDarkPal)},
		themeGraphite: {buildUITheme(graphiteLightPal), buildUITheme(graphiteDarkPal)},
		themeGrove:    {buildUITheme(groveLightPal), buildUITheme(groveDarkPal)},
	}
)

type monogramTone struct {
	bgL, fgL s.Color
	bgD, fgD s.Color
}

var monogramTones = []monogramTone{
	{s.Hex("#e0ecff"), s.Hex("#1d4ed8"), s.Hex("#1c2b48"), s.Hex("#7eb2ff")},
	{s.Hex("#e2f5eb"), s.Hex("#157f49"), s.Hex("#163327"), s.Hex("#5ce0a0")},
	{s.Hex("#ffedd5"), s.Hex("#c2410c"), s.Hex("#3a2113"), s.Hex("#ff9957")},
	{s.Hex("#ede9fe"), s.Hex("#6d28d9"), s.Hex("#281f42"), s.Hex("#b89eff")},
	{s.Hex("#fce7f3"), s.Hex("#be185d"), s.Hex("#3a1b2e"), s.Hex("#f472b6")},
	{s.Hex("#e5e7eb"), s.Hex("#374151"), s.Hex("#242833"), s.Hex("#a5adbe")},
}

// repoMonogram returns a 2-letter uppercase monogram and deterministic tonal colors.
func repoMonogram(name string, dark bool) (string, s.Color, s.Color) {
	cleaned := strings.TrimSpace(name)
	var letters []rune
	parts := strings.FieldsFunc(cleaned, func(r rune) bool {
		return r == '-' || r == '_' || r == '.' || r == ' ' || r == '/'
	})
	if len(parts) >= 2 {
		for _, p := range parts[:2] {
			for _, r := range p {
				if unicode.IsLetter(r) || unicode.IsDigit(r) {
					letters = append(letters, unicode.ToUpper(r))
					break
				}
			}
		}
	}
	if len(letters) < 2 {
		letters = letters[:0]
		for _, r := range cleaned {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				letters = append(letters, unicode.ToUpper(r))
				if len(letters) == 2 {
					break
				}
			}
		}
	}
	text := string(letters)
	if text == "" {
		text = "RP"
	}

	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(cleaned)))
	tone := monogramTones[int(h.Sum32())%len(monogramTones)]
	if dark {
		return text, tone.bgD, tone.fgD
	}
	return text, tone.bgL, tone.fgL
}

func buildUITheme(p palette) *ui.Theme {
	var t ui.Theme
	if p.dark {
		t = *ui.DarkTheme()
	} else {
		t = *ui.LightTheme()
	}
	t.Radius = 7
	if p.sharpStyle {
		t.Radius = 4
	}
	t.FontSize = 13
	t.Spacing = 4
	t.ScrollbarWidth = 5

	t.Background = p.shell
	t.Surface = p.sheet
	t.Border = p.hair
	t.Selection = p.selRow
	t.Focus = p.brand
	t.Success = p.diffAdded
	t.Warning = p.diffModified
	t.Danger = p.diffDeleted

	switch {
	case p.id == themeFrost && !p.dark:
		t.SurfaceHover = s.Hex("#f1f3f8")
		t.SurfacePressed = s.Hex("#e6eaf2")
		t.Text = s.Hex("#14171f")
		t.TextMuted = s.Hex("#646c7a")
		t.Accent = s.Hex("#14171f")
		t.AccentHover = s.Hex("#282d3a")
		t.AccentPressed = s.Hex("#0a0c10")
		t.AccentText = s.Hex("#ffffff")
		t.InactiveAccent = s.Hex("#788090")
		t.Scrollbar = s.RGBA(15, 23, 42, 0.20)
	case p.id == themeFrost && p.dark:
		t.SurfaceHover = s.Hex("#222734")
		t.SurfacePressed = s.Hex("#2a3040")
		t.Text = s.Hex("#f1f3f7")
		t.TextMuted = s.Hex("#8e96a5")
		t.Accent = s.Hex("#f1f3f7")
		t.AccentHover = s.Hex("#ffffff")
		t.AccentPressed = s.Hex("#d5dbe6")
		t.AccentText = s.Hex("#0e1117")
		t.InactiveAccent = s.Hex("#6d7585")
		t.Scrollbar = s.RGBA(255, 255, 255, 0.20)
	case p.id == themeInk && !p.dark:
		t.SurfaceHover = s.Hex("#f1eee6")
		t.SurfacePressed = s.Hex("#e7e3d9")
		t.Text = s.Hex("#141413")
		t.TextMuted = s.Hex("#757168")
		t.Accent = s.Hex("#141413")
		t.AccentHover = s.Hex("#2a2926")
		t.AccentPressed = s.Hex("#080807")
		t.AccentText = s.Hex("#fdfcf9")
		t.InactiveAccent = s.Hex("#7a766d")
		t.Scrollbar = s.RGBA(20, 20, 19, 0.22)
	case p.id == themeInk && p.dark:
		t.SurfaceHover = s.Hex("#1e1e1c")
		t.SurfacePressed = s.Hex("#282825")
		t.Text = s.Hex("#f4f3ee")
		t.TextMuted = s.Hex("#8a8983")
		t.Accent = s.Hex("#ff6e1a")
		t.AccentHover = s.Hex("#ff853d")
		t.AccentPressed = s.Hex("#e05b0e")
		t.AccentText = s.Hex("#050505")
		t.InactiveAccent = s.Hex("#7c4726")
		t.Scrollbar = s.RGBA(255, 255, 255, 0.20)
	case p.id == themeGraphite && !p.dark:
		t.SurfaceHover = s.Hex("#f2f4f8")
		t.SurfacePressed = s.Hex("#e6e9f1")
		t.Text = s.Hex("#111827")
		t.TextMuted = s.Hex("#647084")
		t.Accent = s.Hex("#4f5bd5")
		t.AccentHover = s.Hex("#434ec2")
		t.AccentPressed = s.Hex("#3842ad")
		t.AccentText = s.Hex("#ffffff")
		t.InactiveAccent = s.Hex("#7f87c2")
		t.Scrollbar = s.RGBA(15, 23, 42, 0.20)
	case p.id == themeGraphite && p.dark:
		t.SurfaceHover = s.Hex("#252a3a")
		t.SurfacePressed = s.Hex("#2e3447")
		t.Text = s.Hex("#eceef4")
		t.TextMuted = s.Hex("#858c9e")
		t.Accent = s.Hex("#5e6ad2")
		t.AccentHover = s.Hex("#6e7bf2")
		t.AccentPressed = s.Hex("#4e59bd")
		t.AccentText = s.Hex("#ffffff")
		t.InactiveAccent = s.Hex("#4a518a")
		t.Scrollbar = s.RGBA(255, 255, 255, 0.18)
	case p.id == themeGrove && !p.dark:
		t.SurfaceHover = s.Hex("#f2f5f3")
		t.SurfacePressed = s.Hex("#e7ece9")
		t.Text = s.Hex("#14201b")
		t.TextMuted = s.Hex("#5f6f69")
		t.Accent = s.Hex("#1b6b50")
		t.AccentHover = s.Hex("#155a43")
		t.AccentPressed = s.Hex("#104936")
		t.AccentText = s.Hex("#ffffff")
		t.InactiveAccent = s.Hex("#6a9685")
		t.Scrollbar = s.RGBA(20, 32, 27, 0.20)
	default: // themeGrove dark
		t.SurfaceHover = s.Hex("#232c29")
		t.SurfacePressed = s.Hex("#2b3632")
		t.Text = s.Hex("#edf2f0")
		t.TextMuted = s.Hex("#899a94")
		t.Accent = s.Hex("#38c98f")
		t.AccentHover = s.Hex("#52d6a0")
		t.AccentPressed = s.Hex("#28b07a")
		t.AccentText = s.Hex("#07140f")
		t.InactiveAccent = s.Hex("#3a7a61")
		t.Scrollbar = s.RGBA(220, 245, 235, 0.18)
	}
	return &t
}

func paletteFor(themeName string, dark bool) palette {
	switch normalizeThemeName(themeName) {
	case themeInk:
		if dark {
			return inkDarkPal
		}
		return inkLightPal
	case themeGraphite:
		if dark {
			return graphiteDarkPal
		}
		return graphiteLightPal
	case themeGrove:
		if dark {
			return groveDarkPal
		}
		return groveLightPal
	default:
		if dark {
			return frostDarkPal
		}
		return frostLightPal
	}
}

func uiThemeFor(themeName string, dark bool) *ui.Theme {
	pair, ok := uiThemes[normalizeThemeName(themeName)]
	if !ok {
		pair = uiThemes[themeFrost]
	}
	if dark {
		return pair[1]
	}
	return pair[0]
}

func editorThemeFor(themeName string, dark bool) *editor.Theme {
	base := uiThemeFor(themeName, dark)
	pal := paletteFor(themeName, dark)
	et := editor.DefaultTheme(base)
	et.Background = pal.card
	if pal.framedDiff && dark {
		et.Background = s.Hex("#13161f")
	}
	et.Text = base.Text
	et.LineNumber = pal.faint
	et.ActiveLineNumber = base.Text
	et.GutterBorder = pal.hair2
	if dark {
		et.ActiveLine = s.RGBA(255, 255, 255, 0.025)
		et.ActiveLineGutter = s.RGBA(255, 255, 255, 0.025)
	} else {
		et.ActiveLine = s.RGBA(15, 23, 42, 0.022)
		et.ActiveLineGutter = s.RGBA(15, 23, 42, 0.022)
	}
	et.Added = pal.diffAdded
	et.Deleted = pal.diffDeleted
	et.Modified = pal.diffModified
	return et
}

func (p palette) panelShadow() []s.BoxShadow {
	if p.noShadows {
		return nil
	}
	if p.floatingIsland {
		if p.dark {
			return darkIslandShadows
		}
		return lightIslandShadows
	}
	if p.dark {
		return darkCardShadows
	}
	return lightCardShadows
}

func (p palette) pillShadow() []s.BoxShadow {
	if p.noShadows {
		return nil
	}
	if p.dark {
		return darkPillShadows
	}
	return lightPillShadows
}

func (p palette) composerShadow() []s.BoxShadow {
	if p.noShadows {
		return nil
	}
	if p.dark {
		return darkComposerShadows
	}
	return lightComposerShadows
}

// themeCatalog defines the 4 user-selectable themes in display order.
var themeCatalog = []string{themeFrost, themeInk, themeGraphite, themeGrove}
