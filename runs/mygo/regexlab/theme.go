package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func appLightTheme() *ui.Theme {
	t := *ui.LightTheme()
	t.Dark = false
	t.Background = s.Hex("#F8FAFC")
	t.Surface = s.Hex("#FFFFFF")
	t.SurfaceHover = s.Hex("#F1F5F9")
	t.SurfacePressed = s.Hex("#E2E8F0")
	t.Border = s.Hex("#CBD5E1")
	t.BorderStrong = s.Hex("#94A3B8")
	t.Text = s.Hex("#0F172A")
	t.TextMuted = s.Hex("#475569")
	t.Accent = s.Hex("#2563EB")
	t.AccentHover = s.Hex("#1D4ED8")
	t.AccentPressed = s.Hex("#1E40AF")
	t.AccentText = s.Hex("#FFFFFF")
	t.Danger = s.Hex("#DC2626")
	t.Warning = s.Hex("#D97706")
	t.Success = s.Hex("#059669")
	t.Selection = s.RGBA(37, 99, 235, 0.22)
	t.Focus = s.Hex("#2563EB")
	t.Radius = 6
	return &t
}

func appDarkTheme() *ui.Theme {
	t := *ui.DarkTheme()
	t.Dark = true
	t.Background = s.Hex("#0D1117")
	t.Surface = s.Hex("#161B22")
	t.SurfaceHover = s.Hex("#21262D")
	t.SurfacePressed = s.Hex("#30363D")
	t.Border = s.Hex("#30363D")
	t.BorderStrong = s.Hex("#484F58")
	t.Text = s.Hex("#E6EDF3")
	t.TextMuted = s.Hex("#8B949E")
	t.Accent = s.Hex("#3B82F6")
	t.AccentHover = s.Hex("#60A5FA")
	t.AccentPressed = s.Hex("#2563EB")
	t.AccentText = s.Hex("#FFFFFF")
	t.Danger = s.Hex("#F85149")
	t.Warning = s.Hex("#D29922")
	t.Success = s.Hex("#3FB950")
	t.Selection = s.RGBA(59, 130, 246, 0.35)
	t.Focus = s.Hex("#58A6FF")
	t.Radius = 6
	return &t
}

// Adaptive colors using style.LightDark so every panel, badge, and highlight
// resolves with crisp high contrast in both light and dark themes.
var (
	colToolbarBg = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#161B22"))
	colPaneHead  = s.LightDark(s.Hex("#F1F5F9"), s.Hex("#131820"))
	colCodeBg    = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#0B0F14"))
	colStatusBg  = s.LightDark(s.Hex("#F1F5F9"), s.Hex("#161B22"))
	colPillBg    = s.LightDark(s.Hex("#E2E8F0"), s.Hex("#21262D"))
	colBrandBg   = s.LightDark(s.Hex("#DBEAFE"), s.Hex("#1E3A5F"))
	colBrandFg   = s.LightDark(s.Hex("#1D4ED8"), s.Hex("#93C5FD"))

	colErrBg     = s.LightDark(s.Hex("#FEF2F2"), s.Hex("#2D1215"))
	colErrBorder = s.LightDark(s.Hex("#FECACA"), s.Hex("#7F1D1D"))
	colErrText   = s.LightDark(s.Hex("#B91C1C"), s.Hex("#FCA5A5"))

	// Full match highlight (base) and selected match highlight.
	colMatchBg    = s.LightDark(s.Hex("#FEF08A"), s.Hex("#42360A"))
	colMatchFg    = s.LightDark(s.Hex("#713F12"), s.Hex("#FDE047"))
	colSelectedBg = s.LightDark(s.Hex("#FDE047"), s.Hex("#5C480C"))
	colSelectedFg = s.LightDark(s.Hex("#422006"), s.Hex("#FEF08A"))

	// Row highlight in the matches list.
	colRowSelectedBg = s.LightDark(s.Hex("#EFF6FF"), s.Hex("#172554"))
	colRowSelectedBd = s.LightDark(s.Hex("#3B82F6"), s.Hex("#60A5FA"))
	colCardBg        = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#161B22"))
	colCardHoverBg   = s.LightDark(s.Hex("#F8FAFC"), s.Hex("#1C222B"))

	// Distinct capture group palettes ($1..$6 cycling).
	groupBgColors = []s.Color{
		s.LightDark(s.Hex("#DBEAFE"), s.Hex("#172B4D")), // $1 sky/blue
		s.LightDark(s.Hex("#D1FAE5"), s.Hex("#0F3529")), // $2 emerald
		s.LightDark(s.Hex("#EDE9FE"), s.Hex("#2E1A47")), // $3 violet
		s.LightDark(s.Hex("#FFEDD5"), s.Hex("#43220B")), // $4 orange
		s.LightDark(s.Hex("#FCE7F3"), s.Hex("#4A1432")), // $5 rose
		s.LightDark(s.Hex("#CFFAFE"), s.Hex("#0E3742")), // $6 cyan/teal
	}
	groupFgColors = []s.Color{
		s.LightDark(s.Hex("#1E40AF"), s.Hex("#93C5FD")), // $1
		s.LightDark(s.Hex("#065F46"), s.Hex("#6EE7B7")), // $2
		s.LightDark(s.Hex("#5B21B6"), s.Hex("#C4B5FD")), // $3
		s.LightDark(s.Hex("#9A3412"), s.Hex("#FDBA74")), // $4
		s.LightDark(s.Hex("#9D174D"), s.Hex("#F9A8D4")), // $5
		s.LightDark(s.Hex("#155E75"), s.Hex("#67E8F9")), // $6
	}
	groupDotColors = []s.Color{
		s.LightDark(s.Hex("#2563EB"), s.Hex("#60A5FA")),
		s.LightDark(s.Hex("#059669"), s.Hex("#34D399")),
		s.LightDark(s.Hex("#7C3AED"), s.Hex("#A78BFA")),
		s.LightDark(s.Hex("#EA580C"), s.Hex("#FB923C")),
		s.LightDark(s.Hex("#DB2777"), s.Hex("#F472B6")),
		s.LightDark(s.Hex("#0891B2"), s.Hex("#22D3EE")),
	}
)

func groupBg(groupIdx int) s.Color {
	if groupIdx <= 0 {
		return colMatchBg
	}
	return groupBgColors[(groupIdx-1)%len(groupBgColors)]
}

func groupFg(groupIdx int) s.Color {
	if groupIdx <= 0 {
		return colMatchFg
	}
	return groupFgColors[(groupIdx-1)%len(groupFgColors)]
}

func groupDot(groupIdx int) s.Color {
	if groupIdx <= 0 {
		return s.LightDark(s.Hex("#CA8A04"), s.Hex("#FACC15"))
	}
	return groupDotColors[(groupIdx-1)%len(groupDotColors)]
}

// Reusable style bundles (constant decoding, zero per-frame allocations).
var (
	stRoot = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	)
	stToolbar = s.Of(
		s.Width(s.Fill),
		s.Padding(8, 14),
		s.Gap(10),
		s.Align(s.Center),
		s.Background(colToolbarBg),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	)
	stPatternBar = s.Of(
		s.Width(s.Fill),
		s.Padding(8, 14),
		s.Gap(8),
		s.Align(s.Center),
		s.Background(colToolbarBg),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	)
	stErrorBanner = s.Of(
		s.Width(s.Fill),
		s.Padding(7, 14),
		s.Gap(8),
		s.Align(s.Center),
		s.Background(colErrBg),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colErrBorder),
	)
	stPane = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Background(s.Palette.Background),
	)
	stPaneHeader = s.Of(
		s.Width(s.Fill),
		s.Padding(6, 12),
		s.Gap(8),
		s.Align(s.Center),
		s.Background(colPaneHead),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	)
	stSectionLabel = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.LetterSpacing(0.6),
		s.TextColor(s.Palette.TextMuted),
	)
	stMonoText = s.Of(
		s.Font("monospace"),
		s.FontSize(12.5),
		s.LineHeight(1.55),
	)
	stStatusBar = s.Of(
		s.Width(s.Fill),
		s.Padding(6, 14),
		s.Gap(14),
		s.Align(s.Center),
		s.Background(colStatusBg),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.Palette.Border),
	)
	stMatchCard = s.Of(
		s.Width(s.Fill),
		s.Padding(8, 10),
		s.Gap(6),
		s.Radius(6),
		s.Background(colCardBg),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(colCardHoverBg)),
		s.Cursor(s.CursorPointer),
	)
	stMatchCardSelected = s.Of(
		s.Background(colRowSelectedBg),
		s.BorderColor(colRowSelectedBd),
		s.Hover(s.Background(colRowSelectedBg)),
	)
)
