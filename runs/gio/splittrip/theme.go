package main

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type Palette struct {
	Bg            color.NRGBA
	HeaderBg      color.NRGBA
	Surface       color.NRGBA
	SurfaceSubtle color.NRGBA
	Border        color.NRGBA
	Divider       color.NRGBA
	TextPrimary   color.NRGBA
	TextSecondary color.NRGBA
	TextMuted     color.NRGBA
	Accent        color.NRGBA
	AccentSoft    color.NRGBA
	AccentText    color.NRGBA
	Positive      color.NRGBA
	PositiveSoft  color.NRGBA
	Negative      color.NRGBA
	NegativeSoft  color.NRGBA
	Warning       color.NRGBA
	WarningSoft   color.NRGBA
	BarTrack      color.NRGBA
	BarAxis       color.NRGBA
	Scrim         color.NRGBA
}

type BadgeColors struct {
	Bg color.NRGBA
	Fg color.NRGBA
}

func LightPalette() Palette {
	return Palette{
		Bg:            hexColor(0xF6F2EA),
		HeaderBg:      hexColor(0xFFFDF8),
		Surface:       hexColor(0xFFFDF9),
		SurfaceSubtle: hexColor(0xF2ECE1),
		Border:        hexColor(0xE2D9C9),
		Divider:       hexColor(0xECE4D7),
		TextPrimary:   hexColor(0x231F1B),
		TextSecondary: hexColor(0x635B51),
		TextMuted:     hexColor(0x8C8276),
		Accent:        hexColor(0x2A6658),
		AccentSoft:    hexColor(0xE2F0EC),
		AccentText:    hexColor(0xFFFDF9),
		Positive:      hexColor(0x1D7E54),
		PositiveSoft:  hexColor(0xE0F2EA),
		Negative:      hexColor(0xC64736),
		NegativeSoft:  hexColor(0xFAE5E1),
		Warning:       hexColor(0xB46B17),
		WarningSoft:   hexColor(0xFBF0DC),
		BarTrack:      hexColor(0xEDE7DC),
		BarAxis:       hexColor(0xBDB3A4),
		Scrim:         color.NRGBA{R: 0x1A, G: 0x17, B: 0x14, A: 0x99},
	}
}

func DarkPalette() Palette {
	return Palette{
		Bg:            hexColor(0x171513),
		HeaderBg:      hexColor(0x201D1A),
		Surface:       hexColor(0x221F1C),
		SurfaceSubtle: hexColor(0x2C2824),
		Border:        hexColor(0x3B352F),
		Divider:       hexColor(0x302B26),
		TextPrimary:   hexColor(0xF3EDE3),
		TextSecondary: hexColor(0xB0A699),
		TextMuted:     hexColor(0x847A6E),
		Accent:        hexColor(0x47A38B),
		AccentSoft:    hexColor(0x1E3831),
		AccentText:    hexColor(0x101815),
		Positive:      hexColor(0x3EC287),
		PositiveSoft:  hexColor(0x1B362A),
		Negative:      hexColor(0xEB6D5C),
		NegativeSoft:  hexColor(0x3E211D),
		Warning:       hexColor(0xE59B3E),
		WarningSoft:   hexColor(0x3B2B17),
		BarTrack:      hexColor(0x2F2A25),
		BarAxis:       hexColor(0x696056),
		Scrim:         color.NRGBA{R: 0x08, G: 0x07, B: 0x06, A: 0xB8},
	}
}

func (p Palette) CategoryBadge(cat Category, dark bool) BadgeColors {
	if dark {
		switch cat {
		case CategoryFood:
			return BadgeColors{Bg: hexColor(0x3D291C), Fg: hexColor(0xF0A36E)}
		case CategoryTransit:
			return BadgeColors{Bg: hexColor(0x1D2E3F), Fg: hexColor(0x7CB8F0)}
		case CategoryLodging:
			return BadgeColors{Bg: hexColor(0x2E243D), Fg: hexColor(0xC09DF0)}
		case CategoryTickets:
			return BadgeColors{Bg: hexColor(0x1C362E), Fg: hexColor(0x6ED4B3)}
		default:
			return BadgeColors{Bg: hexColor(0x332F2A), Fg: hexColor(0xC2B8AB)}
		}
	}
	switch cat {
	case CategoryFood:
		return BadgeColors{Bg: hexColor(0xFBEADE), Fg: hexColor(0xA64D1E)}
	case CategoryTransit:
		return BadgeColors{Bg: hexColor(0xE1EFFA), Fg: hexColor(0x225B8C)}
	case CategoryLodging:
		return BadgeColors{Bg: hexColor(0xEFE6FA), Fg: hexColor(0x633B99)}
	case CategoryTickets:
		return BadgeColors{Bg: hexColor(0xDFF3EC), Fg: hexColor(0x1E6E54)}
	default:
		return BadgeColors{Bg: hexColor(0xEFEAE1), Fg: hexColor(0x5C544B)}
	}
}

type AppTheme struct {
	Mat    *material.Theme
	Dark   bool
	Colors Palette
}

func NewAppTheme(dark bool) *AppTheme {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	th.TextSize = unit.Sp(13.5)
	at := &AppTheme{Mat: th}
	at.SetDark(dark)
	return at
}

func (t *AppTheme) SetDark(dark bool) {
	t.Dark = dark
	if dark {
		t.Colors = DarkPalette()
	} else {
		t.Colors = LightPalette()
	}
	t.Mat.Palette = material.Palette{
		Bg:         t.Colors.Surface,
		Fg:         t.Colors.TextPrimary,
		ContrastBg: t.Colors.Accent,
		ContrastFg: t.Colors.AccentText,
	}
}

func hexColor(rgb uint32) color.NRGBA {
	return color.NRGBA{
		R: uint8((rgb >> 16) & 0xFF),
		G: uint8((rgb >> 8) & 0xFF),
		B: uint8(rgb & 0xFF),
		A: 0xFF,
	}
}

func fontNormal() font.Font   { return font.Font{Typeface: "Go", Weight: font.Normal} }
func fontMedium() font.Font   { return font.Font{Typeface: "Go", Weight: font.Medium} }
func fontBold() font.Font     { return font.Font{Typeface: "Go", Weight: font.Bold} }
func fontMono() font.Font     { return font.Font{Typeface: "Go Mono", Weight: font.Normal} }
func fontMonoBold() font.Font { return font.Font{Typeface: "Go Mono", Weight: font.Bold} }

func (t *AppTheme) Label(size unit.Sp, txt string, f font.Font, col color.NRGBA) material.LabelStyle {
	l := material.Label(t.Mat, size, txt)
	l.Font = f
	l.Color = col
	return l
}

func fillRoundedRect(gtx layout.Context, size image.Point, radius unit.Dp, col color.NRGBA) {
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	r := gtx.Dp(radius)
	paint.FillShape(gtx.Ops, col, clip.UniformRRect(image.Rectangle{Max: size}, r).Op(gtx.Ops))
}

func drawCard(gtx layout.Context, colors Palette, radius unit.Dp, inset layout.Inset, w layout.Widget) layout.Dimensions {
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			fillRoundedRect(gtx, gtx.Constraints.Min, radius, colors.Surface)
			return widget.Border{
				Color:        colors.Border,
				CornerRadius: radius,
				Width:        unit.Dp(1),
			}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: gtx.Constraints.Min}
			})
		},
		func(gtx layout.Context) layout.Dimensions {
			return inset.Layout(gtx, w)
		},
	)
}

func drawPill(gtx layout.Context, bg color.NRGBA, border color.NRGBA, radius unit.Dp, inset layout.Inset, w layout.Widget) layout.Dimensions {
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			fillRoundedRect(gtx, gtx.Constraints.Min, radius, bg)
			if border.A > 0 {
				return widget.Border{
					Color:        border,
					CornerRadius: radius,
					Width:        unit.Dp(1),
				}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Dimensions{Size: gtx.Constraints.Min}
				})
			}
			return layout.Dimensions{Size: gtx.Constraints.Min}
		},
		func(gtx layout.Context) layout.Dimensions {
			return inset.Layout(gtx, w)
		},
	)
}

func drawDivider(gtx layout.Context, col color.NRGBA) layout.Dimensions {
	h := max(1, gtx.Dp(unit.Dp(1)))
	sz := image.Point{X: gtx.Constraints.Max.X, Y: h}
	paint.FillShape(gtx.Ops, col, clip.Rect{Max: sz}.Op())
	return layout.Dimensions{Size: sz}
}

func drawChevronDown(gtx layout.Context, col color.NRGBA) layout.Dimensions {
	w := float32(gtx.Dp(unit.Dp(8)))
	h := float32(gtx.Dp(unit.Dp(5)))
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(0, 0.5))
	p.LineTo(f32.Pt(w/2, h))
	p.LineTo(f32.Pt(w, 0.5))
	p.Close()
	paint.FillShape(gtx.Ops, col, clip.Outline{Path: p.End()}.Op())
	return layout.Dimensions{Size: image.Point{X: int(w), Y: int(h)}}
}

func (t *AppTheme) ActionButton(gtx layout.Context, btn *widget.Clickable, label string, bg, fg, border color.NRGBA, inset layout.Inset, size unit.Sp) layout.Dimensions {
	return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill := bg
		if btn.Hovered() {
			fill = shiftBrightness(bg, t.Dark)
		}
		return drawPill(gtx, fill, border, unit.Dp(7), inset, func(gtx layout.Context) layout.Dimensions {
			lbl := t.Label(size, label, fontMedium(), fg)
			lbl.MaxLines = 1
			return lbl.Layout(gtx)
		})
	})
}

func shiftBrightness(c color.NRGBA, dark bool) color.NRGBA {
	if c.A == 0 {
		return c
	}
	delta := -12
	if dark {
		delta = 14
	}
	clamp := func(v int) uint8 {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(v)
	}
	return color.NRGBA{
		R: clamp(int(c.R) + delta),
		G: clamp(int(c.G) + delta),
		B: clamp(int(c.B) + delta),
		A: c.A,
	}
}

func (t *AppTheme) InputBox(gtx layout.Context, ed *widget.Editor, hint string, mono bool) layout.Dimensions {
	return drawPill(gtx, t.Colors.SurfaceSubtle, t.Colors.Border, unit.Dp(7), layout.Inset{
		Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(10), Right: unit.Dp(10),
	}, func(gtx layout.Context) layout.Dimensions {
		e := material.Editor(t.Mat, ed, hint)
		e.TextSize = unit.Sp(13)
		e.Color = t.Colors.TextPrimary
		e.HintColor = t.Colors.TextMuted
		if mono {
			e.Font = fontMono()
		} else {
			e.Font = fontNormal()
		}
		return e.Layout(gtx)
	})
}
