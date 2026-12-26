package main

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// WarmLightTheme builds a warm, readable personal-software light theme.
func WarmLightTheme() fluidui.Theme {
	t, err := fluidui.NewTheme(fluidui.ThemeStone, fluidui.LightMode)
	if err != nil {
		t = fluidui.NeutralLight()
	}
	t.Background = fluidui.RGB(0xF8F4EE)          // Warm linen paper
	t.Foreground = fluidui.RGB(0x211C17)          // Deep warm espresso ink
	t.Card = fluidui.RGB(0xFFFDF9)                // Crisp warm ivory card
	t.CardForeground = fluidui.RGB(0x211C17)
	t.Popover = fluidui.RGB(0xFFFDF9)
	t.PopoverForeground = fluidui.RGB(0x211C17)
	t.Primary = fluidui.RGB(0xB85028)             // Warm Kyoto terracotta
	t.PrimaryForeground = fluidui.RGB(0xFFFBF7)
	t.Secondary = fluidui.RGB(0xEFE8DD)           // Soft warm sand
	t.SecondaryForeground = fluidui.RGB(0x2B241D)
	t.Muted = fluidui.RGB(0xEFE8DD)
	t.MutedForeground = fluidui.RGB(0x6E6256)
	t.Accent = fluidui.RGB(0xEAE1D3)
	t.AccentForeground = fluidui.RGB(0x211C17)
	t.Destructive = fluidui.RGB(0xC93B2B)
	t.DestructiveForeground = fluidui.RGB(0xFFFBF7)
	t.Border = fluidui.RGB(0xE2D8C9)
	t.Input = fluidui.RGB(0xD8CCBA)
	t.Ring = fluidui.RGB(0xB85028)
	t.Radius = 10
	t.Dark = false
	return t
}

// WarmDarkTheme builds a cozy, high-contrast warm dark theme.
func WarmDarkTheme() fluidui.Theme {
	t, err := fluidui.NewTheme(fluidui.ThemeStone, fluidui.DarkMode)
	if err != nil {
		t = fluidui.NeutralDark()
	}
	t.Background = fluidui.RGB(0x161310)          // Deep warm charcoal
	t.Foreground = fluidui.RGB(0xF4EEE6)          // Warm alabaster ink
	t.Card = fluidui.RGB(0x211D19)                // Elevated warm slate-espresso
	t.CardForeground = fluidui.RGB(0xF4EEE6)
	t.Popover = fluidui.RGB(0x26211C)
	t.PopoverForeground = fluidui.RGB(0xF4EEE6)
	t.Primary = fluidui.RGB(0xDF7447)             // Luminous warm terracotta
	t.PrimaryForeground = fluidui.RGB(0x191410)
	t.Secondary = fluidui.RGB(0x2E2822)
	t.SecondaryForeground = fluidui.RGB(0xEFE8DE)
	t.Muted = fluidui.RGB(0x2B2520)
	t.MutedForeground = fluidui.RGB(0xA69A8D)
	t.Accent = fluidui.RGB(0x342D26)
	t.AccentForeground = fluidui.RGB(0xF4EEE6)
	t.Destructive = fluidui.RGB(0xE05545)
	t.DestructiveForeground = fluidui.RGB(0xFFF7F5)
	t.Border = fluidui.RGB(0x383028)
	t.Input = fluidui.RGB(0x473D33)
	t.Ring = fluidui.RGB(0xDF7447)
	t.Radius = 10
	t.Dark = true
	return t
}

// CategoryTone maps an expense category to a distinct FluidUI accent tone.
func CategoryTone(cat Category) fluidui.Tone {
	switch cat {
	case CategoryFood:
		return fluidui.ToneWarning
	case CategoryTransit:
		return fluidui.ToneInfo
	case CategoryLodging:
		return fluidui.TonePurple
	case CategoryTickets:
		return fluidui.ToneTeal
	default:
		return fluidui.ToneMuted
	}
}

// BalanceTone returns semantic green/red/muted tone for a net balance.
func BalanceTone(net int64) fluidui.Tone {
	if net > 0 {
		return fluidui.ToneSuccess
	}
	if net < 0 {
		return fluidui.ToneDestructive
	}
	return fluidui.ToneMuted
}

// PaintBalanceBar draws a centered, diverging horizontal balance bar:
// positive balances extend right from center in emerald green;
// negative balances extend left from center in warm crimson/amber.
func PaintBalanceBar(r *fluidui.Renderer, b fluidui.Rect, net, maxAbs int64) {
	if b.W <= 4 || b.H <= 2 {
		return
	}
	trackH := 10.0
	if b.H < trackH {
		trackH = b.H
	}
	trackY := b.Y + (b.H-trackH)/2
	track := fluidui.Rect{X: b.X, Y: trackY, W: b.W, H: trackH}
	radius := trackH / 2

	trackColor := color.NRGBA{R: 0xEB, G: 0xE3, B: 0xD6, A: 0xFF}
	axisColor := color.NRGBA{R: 0xB8, G: 0xAB, B: 0x9B, A: 0xFF}
	posColor := color.NRGBA{R: 0x1D, G: 0x9A, B: 0x62, A: 0xFF}
	negColor := color.NRGBA{R: 0xD4, G: 0x4C, B: 0x3A, A: 0xFF}
	if r.Theme.Dark {
		trackColor = color.NRGBA{R: 0x31, G: 0x2B, B: 0x25, A: 0xFF}
		axisColor = color.NRGBA{R: 0x68, G: 0x5D, B: 0x52, A: 0xFF}
		posColor = color.NRGBA{R: 0x38, G: 0xC1, B: 0x7E, A: 0xFF}
		negColor = color.NRGBA{R: 0xE6, G: 0x67, B: 0x55, A: 0xFF}
	}

	r.Fill(track, radius, trackColor)

	midX := b.X + b.W/2
	halfW := b.W/2 - 2
	if maxAbs > 0 && net != 0 && halfW > 2 {
		absNet := net
		if absNet < 0 {
			absNet = -absNet
		}
		frac := float64(absNet) / float64(maxAbs)
		if frac > 1 {
			frac = 1
		}
		fillW := frac * halfW
		if fillW < 4 {
			fillW = 4
		}
		if net > 0 {
			bar := fluidui.Rect{X: midX, Y: trackY, W: fillW, H: trackH}
			r.Fill(bar, radius, posColor)
		} else {
			bar := fluidui.Rect{X: midX - fillW, Y: trackY, W: fillW, H: trackH}
			r.Fill(bar, radius, negColor)
		}
	}

	// Crisp zero-line center marker.
	axis := fluidui.Rect{X: midX - 1, Y: trackY - 2, W: 2, H: trackH + 4}
	r.Fill(axis, 1, axisColor)
}
