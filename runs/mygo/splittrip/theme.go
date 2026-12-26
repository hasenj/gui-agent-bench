package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Warm editorial palette pairs registered once at package init (LightDark limit: 224).
var (
	colCardBg       = s.LightDark(s.Hex("#FFFDF9"), s.Hex("#22201D"))
	colSubtleBg     = s.LightDark(s.Hex("#F2EDE4"), s.Hex("#2B2824"))
	colRowHover     = s.LightDark(s.Hex("#F8F4EC"), s.Hex("#2A2723"))
	colHeaderBg     = s.LightDark(s.Hex("#FAF7F1"), s.Hex("#1C1A17"))
	colDivider      = s.LightDark(s.Hex("#E7DFD2"), s.Hex("#34302B"))
	colTrackBg      = s.LightDark(s.Hex("#ECE6DC"), s.Hex("#302C27"))
	colAxisLine     = s.LightDark(s.Hex("#C5BAAB"), s.Hex("#575047"))
	colPositive     = s.LightDark(s.Hex("#1F7A53"), s.Hex("#4CC38A"))
	colPositiveBg   = s.LightDark(s.Hex("#E5F4EC"), s.Hex("#1D3329"))
	colNegative     = s.LightDark(s.Hex("#C4402F"), s.Hex("#F06E5E"))
	colNegativeBg   = s.LightDark(s.Hex("#FCEBE8"), s.Hex("#3A211E"))
	colWarningText  = s.LightDark(s.Hex("#9F620D"), s.Hex("#EAB056"))
	colWarningBg    = s.LightDark(s.Hex("#FDF3E1"), s.Hex("#362B1A"))
	colAccentSoftBg = s.LightDark(s.Hex("#FBECE5"), s.Hex("#38241C"))
	colAccentSoftFg = s.LightDark(s.Hex("#A84523"), s.Hex("#F08B67"))
	colCardShadow   = s.LightDark(s.RGBA(31, 29, 26, 0.06), s.RGBA(0, 0, 0, 0.28))

	// Category badge colors (background, foreground).
	catFoodBg    = s.LightDark(s.Hex("#FBECE5"), s.Hex("#3A251D"))
	catFoodFg    = s.LightDark(s.Hex("#A64422"), s.Hex("#F2926F"))
	catTransitBg = s.LightDark(s.Hex("#E5EFF7"), s.Hex("#1D2C3A"))
	catTransitFg = s.LightDark(s.Hex("#245E8A"), s.Hex("#78B8E8"))
	catLodgingBg = s.LightDark(s.Hex("#EFE9F8"), s.Hex("#2C2438"))
	catLodgingFg = s.LightDark(s.Hex("#634194"), s.Hex("#BD9DF0"))
	catTicketsBg = s.LightDark(s.Hex("#E5F4EC"), s.Hex("#1D3228"))
	catTicketsFg = s.LightDark(s.Hex("#1F744E"), s.Hex("#64D19E"))
	catOtherBg   = s.LightDark(s.Hex("#EEEAE3"), s.Hex("#312E29"))
	catOtherFg   = s.LightDark(s.Hex("#5F584F"), s.Hex("#BDB5A9"))

	// Avatar dot palette for participants.
	avatarBgColors = []s.Color{
		s.LightDark(s.Hex("#C25934"), s.Hex("#D96E48")),
		s.LightDark(s.Hex("#2D6E96"), s.Hex("#4B94C2")),
		s.LightDark(s.Hex("#2A7B57"), s.Hex("#43A678")),
		s.LightDark(s.Hex("#8B5A9E"), s.Hex("#AE7BC2")),
		s.LightDark(s.Hex("#B3761F"), s.Hex("#D6993D")),
		s.LightDark(s.Hex("#9E4B6A"), s.Hex("#C76D8E")),
	}
)

var (
	warmLightTheme = buildWarmLightTheme()
	warmDarkTheme  = buildWarmDarkTheme()
)

func buildWarmLightTheme() *ui.Theme {
	t := *ui.LightTheme()
	t.Dark = false
	t.Background = s.Hex("#F5F1E9")
	t.Surface = s.Hex("#FFFDF9")
	t.SurfaceHover = s.Hex("#F4EFE6")
	t.SurfacePressed = s.Hex("#EAE2D5")
	t.Border = s.Hex("#E0D7C8")
	t.BorderStrong = s.Hex("#C7BBA8")
	t.Text = s.Hex("#1F1D1A")
	t.TextMuted = s.Hex("#6D665C")
	t.Accent = s.Hex("#C25934")
	t.AccentHover = s.Hex("#AA4B29")
	t.AccentPressed = s.Hex("#913D20")
	t.AccentText = s.Hex("#FFFDF9")
	t.Danger = s.Hex("#C4402F")
	t.Warning = s.Hex("#B57010")
	t.Success = s.Hex("#1F7A53")
	t.Focus = s.Hex("#C25934")
	t.Selection = s.RGBA(194, 89, 52, 0.22)
	t.Scrollbar = s.RGBA(90, 80, 68, 0.28)
	t.Radius = 8
	t.FontSize = 13.5
	return &t
}

func buildWarmDarkTheme() *ui.Theme {
	t := *ui.DarkTheme()
	t.Dark = true
	t.Background = s.Hex("#161513")
	t.Surface = s.Hex("#22201D")
	t.SurfaceHover = s.Hex("#2C2925")
	t.SurfacePressed = s.Hex("#35312C")
	t.Border = s.Hex("#36322C")
	t.BorderStrong = s.Hex("#4F4940")
	t.Text = s.Hex("#F3EEE5")
	t.TextMuted = s.Hex("#A59D90")
	t.Accent = s.Hex("#DF714A")
	t.AccentHover = s.Hex("#EA835E")
	t.AccentPressed = s.Hex("#CA603B")
	t.AccentText = s.Hex("#1A1411")
	t.Danger = s.Hex("#F06E5E")
	t.Warning = s.Hex("#EAB056")
	t.Success = s.Hex("#4CC38A")
	t.Focus = s.Hex("#DF714A")
	t.Selection = s.RGBA(223, 113, 74, 0.30)
	t.Scrollbar = s.RGBA(220, 210, 195, 0.24)
	t.Radius = 8
	t.FontSize = 13.5
	return &t
}

func categoryColors(cat string) (bg, fg s.Color) {
	switch cat {
	case "Food":
		return catFoodBg, catFoodFg
	case "Transit":
		return catTransitBg, catTransitFg
	case "Lodging":
		return catLodgingBg, catLodgingFg
	case "Tickets":
		return catTicketsBg, catTicketsFg
	default:
		return catOtherBg, catOtherFg
	}
}

func participantColor(name string) s.Color {
	switch name {
	case "Ken":
		return avatarBgColors[0] // terracotta
	case "Yuki":
		return avatarBgColors[1] // slate blue
	case "Maya":
		return avatarBgColors[2] // pine green
	case "Alex":
		return avatarBgColors[3] // plum
	}
	var h uint32 = 2166136261
	for i := 0; i < len(name); i++ {
		h ^= uint32(name[i])
		h *= 16777619
	}
	return avatarBgColors[int(h)%len(avatarBgColors)]
}

// Reusable style presets.
var (
	styleCard = s.Of(
		s.Background(colCardBg),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(12),
		s.Padding(13, 15),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: colCardShadow}),
	)
	styleSectionTitle = s.Of(
		s.FontSize(14.5),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
	)
	styleMutedSmall = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
	)
	styleTabular = s.Of(
		s.FontFeatures("tnum"),
	)
	styleSubtleBtn = s.Of(
		s.Background(colSubtleBg),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.Text),
		s.Radius(8),
		s.Padding(6, 12),
		s.FontSize(12.5),
		s.FontWeight(s.Medium),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	styleIconTextBtn = s.Of(
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.TextColor(s.Palette.TextMuted),
		s.Radius(6),
		s.Padding(4, 8),
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.Hover(s.Background(colSubtleBg), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	styleDangerGhostBtn = s.Of(
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.TextColor(s.Palette.TextMuted),
		s.Radius(6),
		s.Padding(4, 8),
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.Hover(s.Background(colNegativeBg), s.TextColor(colNegative)),
		s.Pressed(s.Background(colNegativeBg)),
	)
)
