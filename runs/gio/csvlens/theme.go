package main

import (
	"hash/fnv"
	"image/color"
	"strings"

	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// ColorScheme defines the complete visual palette for Light and Dark modes.
type ColorScheme struct {
	Dark bool

	Bg                color.NRGBA
	Surface           color.NRGBA
	SurfaceAlt        color.NRGBA
	ToolbarBg         color.NRGBA
	InspectorBg       color.NRGBA
	HeaderBg          color.NRGBA
	HeaderHoverBg     color.NRGBA
	RowHoverBg        color.NRGBA
	RowSelectedBg     color.NRGBA
	RowSelectedAccent color.NRGBA

	Border           color.NRGBA
	Divider          color.NRGBA
	InputBg          color.NRGBA
	InputBorder      color.NRGBA
	InputFocusBorder color.NRGBA

	TextPrimary   color.NRGBA
	TextSecondary color.NRGBA
	TextMuted     color.NRGBA

	Accent       color.NRGBA
	AccentFg     color.NRGBA
	AccentSoft   color.NRGBA
	AccentSoftFg color.NRGBA

	ButtonBg      color.NRGBA
	ButtonHoverBg color.NRGBA
	ButtonFg      color.NRGBA
	ButtonBorder  color.NRGBA

	ChipBg       color.NRGBA
	ChipHoverBg  color.NRGBA
	ChipFg       color.NRGBA
	ChipActiveBg color.NRGBA
	ChipActiveFg color.NRGBA

	ScrollTrack      color.NRGBA
	ScrollThumb      color.NRGBA
	ScrollThumbHover color.NRGBA

	DangerBg color.NRGBA
	DangerFg color.NRGBA
}

func rgb(r, g, b uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

func rgba(r, g, b, a uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: a}
}

func LightScheme() ColorScheme {
	return ColorScheme{
		Dark:              false,
		Bg:                rgb(245, 247, 251),
		Surface:           rgb(255, 255, 255),
		SurfaceAlt:        rgb(249, 250, 252),
		ToolbarBg:         rgb(255, 255, 255),
		InspectorBg:       rgb(250, 251, 253),
		HeaderBg:          rgb(241, 244, 249),
		HeaderHoverBg:     rgb(230, 235, 244),
		RowHoverBg:        rgb(238, 243, 253),
		RowSelectedBg:     rgb(224, 235, 255),
		RowSelectedAccent: rgb(37, 99, 235),

		Border:           rgb(220, 226, 236),
		Divider:          rgb(232, 236, 243),
		InputBg:          rgb(255, 255, 255),
		InputBorder:      rgb(203, 213, 225),
		InputFocusBorder: rgb(37, 99, 235),

		TextPrimary:   rgb(15, 23, 42),
		TextSecondary: rgb(51, 65, 85),
		TextMuted:     rgb(100, 116, 139),

		Accent:       rgb(37, 99, 235),
		AccentFg:     rgb(255, 255, 255),
		AccentSoft:   rgb(232, 240, 254),
		AccentSoftFg: rgb(29, 78, 216),

		ButtonBg:      rgb(248, 250, 252),
		ButtonHoverBg: rgb(238, 242, 247),
		ButtonFg:      rgb(30, 41, 59),
		ButtonBorder:  rgb(203, 213, 225),

		ChipBg:       rgb(241, 245, 249),
		ChipHoverBg:  rgb(226, 232, 240),
		ChipFg:       rgb(51, 65, 85),
		ChipActiveBg: rgb(37, 99, 235),
		ChipActiveFg: rgb(255, 255, 255),

		ScrollTrack:      rgba(148, 163, 184, 30),
		ScrollThumb:      rgba(100, 116, 139, 130),
		ScrollThumbHover: rgba(71, 85, 105, 200),

		DangerBg: rgb(254, 226, 226),
		DangerFg: rgb(185, 28, 28),
	}
}

func DarkScheme() ColorScheme {
	return ColorScheme{
		Dark:              true,
		Bg:                rgb(15, 20, 29),
		Surface:           rgb(22, 28, 39),
		SurfaceAlt:        rgb(26, 33, 46),
		ToolbarBg:         rgb(19, 24, 34),
		InspectorBg:       rgb(18, 23, 33),
		HeaderBg:          rgb(28, 36, 50),
		HeaderHoverBg:     rgb(37, 47, 64),
		RowHoverBg:        rgb(33, 45, 65),
		RowSelectedBg:     rgb(30, 52, 89),
		RowSelectedAccent: rgb(96, 165, 250),

		Border:           rgb(45, 56, 74),
		Divider:          rgb(35, 44, 60),
		InputBg:          rgb(15, 20, 29),
		InputBorder:      rgb(56, 69, 91),
		InputFocusBorder: rgb(96, 165, 250),

		TextPrimary:   rgb(241, 245, 249),
		TextSecondary: rgb(203, 213, 225),
		TextMuted:     rgb(148, 163, 184),

		Accent:       rgb(59, 130, 246),
		AccentFg:     rgb(255, 255, 255),
		AccentSoft:   rgb(29, 49, 82),
		AccentSoftFg: rgb(147, 197, 253),

		ButtonBg:      rgb(30, 38, 53),
		ButtonHoverBg: rgb(42, 53, 72),
		ButtonFg:      rgb(226, 232, 240),
		ButtonBorder:  rgb(56, 69, 91),

		ChipBg:       rgb(30, 38, 53),
		ChipHoverBg:  rgb(43, 54, 74),
		ChipFg:       rgb(203, 213, 225),
		ChipActiveBg: rgb(59, 130, 246),
		ChipActiveFg: rgb(255, 255, 255),

		ScrollTrack:      rgba(148, 163, 184, 24),
		ScrollThumb:      rgba(148, 163, 184, 110),
		ScrollThumbHover: rgba(203, 213, 225, 185),

		DangerBg: rgb(69, 26, 33),
		DangerFg: rgb(252, 165, 165),
	}
}

// StatusBadge returns background and foreground colors for a status or categorical value.
func (s ColorScheme) StatusBadge(val string) (bg, fg color.NRGBA) {
	v := strings.ToLower(strings.TrimSpace(val))
	if !s.Dark {
		switch v {
		case "paid", "active", "completed", "success", "approved":
			return rgb(220, 252, 231), rgb(21, 128, 61)
		case "pending", "in progress", "processing", "warning":
			return rgb(254, 243, 199), rgb(180, 83, 9)
		case "overdue", "failed", "error", "rejected", "cancelled":
			return rgb(254, 226, 226), rgb(185, 28, 28)
		case "refunded", "reversed":
			return rgb(237, 233, 254), rgb(109, 40, 217)
		case "draft", "archived", "inactive":
			return rgb(226, 232, 240), rgb(71, 85, 105)
		}
		palette := [][2]color.NRGBA{
			{rgb(224, 242, 254), rgb(3, 105, 161)},
			{rgb(209, 250, 229), rgb(4, 120, 87)},
			{rgb(254, 243, 199), rgb(180, 83, 9)},
			{rgb(243, 232, 255), rgb(126, 34, 206)},
		}
		h := fnv.New32a()
		_, _ = h.Write([]byte(v))
		pair := palette[int(h.Sum32())%len(palette)]
		return pair[0], pair[1]
	}

	switch v {
	case "paid", "active", "completed", "success", "approved":
		return rgb(20, 58, 42), rgb(110, 231, 183)
	case "pending", "in progress", "processing", "warning":
		return rgb(66, 46, 17), rgb(252, 211, 77)
	case "overdue", "failed", "error", "rejected", "cancelled":
		return rgb(69, 26, 34), rgb(252, 165, 165)
	case "refunded", "reversed":
		return rgb(49, 34, 82), rgb(196, 181, 253)
	case "draft", "archived", "inactive":
		return rgb(42, 51, 66), rgb(148, 163, 184)
	}
	palette := [][2]color.NRGBA{
		{rgb(23, 52, 77), rgb(125, 211, 252)},
		{rgb(20, 58, 42), rgb(110, 231, 183)},
		{rgb(66, 46, 17), rgb(252, 211, 77)},
		{rgb(49, 34, 82), rgb(196, 181, 253)},
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(v))
	pair := palette[int(h.Sum32())%len(palette)]
	return pair[0], pair[1]
}

// BuildMaterialTheme creates a material.Theme sharing the provided text.Shaper.
func BuildMaterialTheme(shaper *text.Shaper, scheme ColorScheme) *material.Theme {
	th := material.NewTheme()
	th.Shaper = shaper
	th.TextSize = unit.Sp(13)
	th.Palette = material.Palette{
		Bg:         scheme.Surface,
		Fg:         scheme.TextPrimary,
		ContrastBg: scheme.Accent,
		ContrastFg: scheme.AccentFg,
	}
	return th
}
