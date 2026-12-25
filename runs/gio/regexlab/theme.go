package main

import (
	"image/color"

	"gioui.org/font/gofont"
	"gioui.org/text"
	"gioui.org/widget/material"
)

// GroupColor defines highlight and badge colors for a capture group index.
type GroupColor struct {
	HighlightBg     color.NRGBA
	HighlightBorder color.NRGBA
	BadgeBg         color.NRGBA
	BadgeText       color.NRGBA
}

// Palette holds all semantic colors for the developer-tool UI in Light or Dark mode.
type Palette struct {
	Dark            bool
	WindowBg        color.NRGBA
	Surface         color.NRGBA
	SurfaceAlt      color.NRGBA
	SurfaceHover    color.NRGBA
	Border          color.NRGBA
	BorderStrong    color.NRGBA
	Text            color.NRGBA
	TextMuted       color.NRGBA
	TextSubtle      color.NRGBA
	Accent          color.NRGBA
	AccentText      color.NRGBA
	AccentSoft      color.NRGBA
	AccentSoftText  color.NRGBA
	ErrorBg         color.NRGBA
	ErrorBorder     color.NRGBA
	ErrorText       color.NRGBA
	SuccessBg       color.NRGBA
	SuccessBorder   color.NRGBA
	SuccessText     color.NRGBA
	MatchBg         color.NRGBA
	MatchBorder     color.NRGBA
	SelectedMatchBg color.NRGBA
	SelectedBorder  color.NRGBA
	RowAlt          color.NRGBA
	RowSelected     color.NRGBA
	SelectionBg     color.NRGBA
	Groups          []GroupColor
}

func rgb(hex uint32) color.NRGBA {
	return color.NRGBA{
		R: uint8(hex >> 16),
		G: uint8(hex >> 8),
		B: uint8(hex),
		A: 0xff,
	}
}

func rgba(r, g, b, a uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: a}
}

// LightPalette returns a crisp, high-contrast light developer palette.
func LightPalette() Palette {
	return Palette{
		Dark:            false,
		WindowBg:        rgb(0xF3F5F9),
		Surface:         rgb(0xFFFFFF),
		SurfaceAlt:      rgb(0xEDF1F7),
		SurfaceHover:    rgb(0xE2E8F0),
		Border:          rgb(0xD5DDE8),
		BorderStrong:    rgb(0xB8C4D4),
		Text:            rgb(0x0F172A),
		TextMuted:       rgb(0x475569),
		TextSubtle:      rgb(0x64748B),
		Accent:          rgb(0x2563EB),
		AccentText:      rgb(0xFFFFFF),
		AccentSoft:      rgb(0xDBEAFE),
		AccentSoftText:  rgb(0x1D4ED8),
		ErrorBg:         rgb(0xFEF2F2),
		ErrorBorder:     rgb(0xF87171),
		ErrorText:       rgb(0xB91C1C),
		SuccessBg:       rgb(0xECFDF5),
		SuccessBorder:   rgb(0x34D399),
		SuccessText:     rgb(0x047857),
		MatchBg:         rgba(254, 240, 138, 175),
		MatchBorder:     rgba(217, 119, 6, 150),
		SelectedMatchBg: rgba(253, 224, 71, 220),
		SelectedBorder:  rgb(0xB45309),
		RowAlt:          rgb(0xF8FAFC),
		RowSelected:     rgb(0xEFF6FF),
		SelectionBg:     rgba(37, 99, 235, 70),
		Groups: []GroupColor{
			{HighlightBg: rgba(147, 197, 253, 155), HighlightBorder: rgb(0x2563EB), BadgeBg: rgb(0xDBEAFE), BadgeText: rgb(0x1D4ED8)},
			{HighlightBg: rgba(110, 231, 183, 155), HighlightBorder: rgb(0x059669), BadgeBg: rgb(0xD1FAE5), BadgeText: rgb(0x047857)},
			{HighlightBg: rgba(196, 181, 253, 165), HighlightBorder: rgb(0x7C3AED), BadgeBg: rgb(0xEDE9FE), BadgeText: rgb(0x6D28D9)},
			{HighlightBg: rgba(253, 164, 175, 160), HighlightBorder: rgb(0xE11D48), BadgeBg: rgb(0xFFE4E6), BadgeText: rgb(0xBE123C)},
			{HighlightBg: rgba(103, 232, 249, 155), HighlightBorder: rgb(0x0891B2), BadgeBg: rgb(0xCFFAFE), BadgeText: rgb(0x0E7490)},
			{HighlightBg: rgba(253, 186, 116, 165), HighlightBorder: rgb(0xEA580C), BadgeBg: rgb(0xFFEDD5), BadgeText: rgb(0xC2410C)},
		},
	}
}

// DarkPalette returns a crisp, high-contrast dark developer palette.
func DarkPalette() Palette {
	return Palette{
		Dark:            true,
		WindowBg:        rgb(0x0D1117),
		Surface:         rgb(0x161B22),
		SurfaceAlt:      rgb(0x1E2530),
		SurfaceHover:    rgb(0x283241),
		Border:          rgb(0x2D3748),
		BorderStrong:    rgb(0x475569),
		Text:            rgb(0xE6EDF3),
		TextMuted:       rgb(0x9BA7B4),
		TextSubtle:      rgb(0x768390),
		Accent:          rgb(0x3B82F6),
		AccentText:      rgb(0xFFFFFF),
		AccentSoft:      rgb(0x1B3254),
		AccentSoftText:  rgb(0x93C5FD),
		ErrorBg:         rgb(0x3A161B),
		ErrorBorder:     rgb(0xEF4444),
		ErrorText:       rgb(0xFCA5A5),
		SuccessBg:       rgb(0x0F2D23),
		SuccessBorder:   rgb(0x10B981),
		SuccessText:     rgb(0x6EE7B7),
		MatchBg:         rgba(234, 179, 8, 52),
		MatchBorder:     rgba(250, 204, 21, 140),
		SelectedMatchBg: rgba(245, 158, 11, 95),
		SelectedBorder:  rgb(0xFBBF24),
		RowAlt:          rgb(0x1A2029),
		RowSelected:     rgb(0x172A46),
		SelectionBg:     rgba(96, 165, 250, 95),
		Groups: []GroupColor{
			{HighlightBg: rgba(59, 130, 246, 95), HighlightBorder: rgb(0x60A5FA), BadgeBg: rgb(0x1B3254), BadgeText: rgb(0x93C5FD)},
			{HighlightBg: rgba(16, 185, 129, 95), HighlightBorder: rgb(0x34D399), BadgeBg: rgb(0x12382D), BadgeText: rgb(0x6EE7B7)},
			{HighlightBg: rgba(139, 92, 246, 105), HighlightBorder: rgb(0xA78BFA), BadgeBg: rgb(0x2C1E52), BadgeText: rgb(0xC4B5FD)},
			{HighlightBg: rgba(244, 63, 94, 95), HighlightBorder: rgb(0xFB7185), BadgeBg: rgb(0x471926), BadgeText: rgb(0xFDA4AF)},
			{HighlightBg: rgba(6, 182, 212, 95), HighlightBorder: rgb(0x22D3EE), BadgeBg: rgb(0x123A45), BadgeText: rgb(0x67E8F9)},
			{HighlightBg: rgba(249, 115, 22, 100), HighlightBorder: rgb(0xFB923C), BadgeBg: rgb(0x472612), BadgeText: rgb(0xFDBA74)},
		},
	}
}

// GroupColorFor returns the color scheme for a 1-based capture group index.
func (p Palette) GroupColorFor(groupIndex int) GroupColor {
	if len(p.Groups) == 0 {
		return GroupColor{}
	}
	idx := (groupIndex - 1) % len(p.Groups)
	if idx < 0 {
		idx = 0
	}
	return p.Groups[idx]
}

// newMaterialTheme creates a Gio material.Theme backed by the embedded Go font collection.
func newMaterialTheme(p Palette) *material.Theme {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	th.Face = "Go, sans-serif"
	th.TextSize = 13
	applyPaletteToMaterial(th, p)
	return th
}

func applyPaletteToMaterial(th *material.Theme, p Palette) {
	th.Palette = material.Palette{
		Bg:         p.Surface,
		Fg:         p.Text,
		ContrastBg: p.Accent,
		ContrastFg: p.AccentText,
	}
}
