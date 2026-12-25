package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Palette holds semantic colors for custom surfaces, typography, bars, and category badges.
type Palette struct {
	WindowBg       color.NRGBA
	HeaderBg       color.NRGBA
	Surface        color.NRGBA
	SurfaceAlt     color.NRGBA
	Border         color.NRGBA
	Divider        color.NRGBA
	TextPrimary    color.NRGBA
	TextSecondary  color.NRGBA
	TextMuted      color.NRGBA
	Accent         color.NRGBA
	AccentSoft     color.NRGBA
	Positive       color.NRGBA
	PositiveSoft   color.NRGBA
	Negative       color.NRGBA
	NegativeSoft   color.NRGBA
	Warning        color.NRGBA
	BarTrack       color.NRGBA
	BarAxis        color.NRGBA
	ButtonBg       color.NRGBA
	InputBg        color.NRGBA
	InputBorder    color.NRGBA
	HoverBg        color.NRGBA
	SelectionBg    color.NRGBA
}

var lightPalette = Palette{
	WindowBg:      color.NRGBA{R: 246, G: 243, B: 237, A: 255}, // Warm linen
	HeaderBg:      color.NRGBA{R: 253, G: 251, B: 247, A: 255}, // Crisp ivory
	Surface:       color.NRGBA{R: 255, G: 253, B: 250, A: 255}, // Warm paper card
	SurfaceAlt:    color.NRGBA{R: 243, G: 239, B: 231, A: 255}, // Soft stone inset
	Border:        color.NRGBA{R: 225, G: 218, B: 206, A: 255}, // Warm hairline
	Divider:       color.NRGBA{R: 232, G: 226, B: 215, A: 255},
	TextPrimary:   color.NRGBA{R: 32, G: 29, B: 25, A: 255},    // Warm charcoal ink
	TextSecondary: color.NRGBA{R: 88, G: 82, B: 74, A: 255},
	TextMuted:     color.NRGBA{R: 132, G: 125, B: 114, A: 255},
	Accent:        color.NRGBA{R: 196, G: 86, B: 46, A: 255},   // Kyoto terracotta
	AccentSoft:    color.NRGBA{R: 250, G: 235, B: 228, A: 255},
	Positive:      color.NRGBA{R: 28, G: 126, B: 90, A: 255},   // Deep botanical green
	PositiveSoft:  color.NRGBA{R: 227, G: 245, B: 236, A: 255},
	Negative:      color.NRGBA{R: 199, G: 66, B: 58, A: 255},   // Warm coral-crimson
	NegativeSoft:  color.NRGBA{R: 252, G: 234, B: 232, A: 255},
	Warning:       color.NRGBA{R: 184, G: 118, B: 20, A: 255},
	BarTrack:      color.NRGBA{R: 236, G: 231, B: 222, A: 255},
	BarAxis:       color.NRGBA{R: 184, G: 175, B: 162, A: 255},
	ButtonBg:      color.NRGBA{R: 238, G: 233, B: 224, A: 255},
	InputBg:       color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	InputBorder:   color.NRGBA{R: 210, G: 202, B: 189, A: 255},
	HoverBg:       color.NRGBA{R: 232, G: 225, B: 214, A: 180},
	SelectionBg:   color.NRGBA{R: 196, G: 86, B: 46, A: 42},
}

var darkPalette = Palette{
	WindowBg:      color.NRGBA{R: 23, G: 22, B: 20, A: 255},    // Warm obsidian
	HeaderBg:      color.NRGBA{R: 31, G: 29, B: 26, A: 255},    // Warm dark slate
	Surface:       color.NRGBA{R: 36, G: 34, B: 30, A: 255},    // Elevated charcoal card
	SurfaceAlt:    color.NRGBA{R: 45, G: 42, B: 37, A: 255},    // Subtle inset row
	Border:        color.NRGBA{R: 62, G: 58, B: 51, A: 255},    // Warm dark border
	Divider:       color.NRGBA{R: 52, G: 48, B: 43, A: 255},
	TextPrimary:   color.NRGBA{R: 243, G: 239, B: 231, A: 255}, // Warm alabaster
	TextSecondary: color.NRGBA{R: 186, G: 178, B: 166, A: 255},
	TextMuted:     color.NRGBA{R: 138, G: 130, B: 118, A: 255},
	Accent:        color.NRGBA{R: 224, G: 116, B: 76, A: 255},  // Warm terracotta glow
	AccentSoft:    color.NRGBA{R: 72, G: 44, B: 34, A: 255},
	Positive:      color.NRGBA{R: 66, G: 189, B: 136, A: 255},  // Mint emerald
	PositiveSoft:  color.NRGBA{R: 28, G: 66, B: 50, A: 255},
	Negative:      color.NRGBA{R: 237, G: 108, B: 98, A: 255},  // Soft coral red
	NegativeSoft:  color.NRGBA{R: 74, G: 36, B: 34, A: 255},
	Warning:       color.NRGBA{R: 234, G: 173, B: 72, A: 255},
	BarTrack:      color.NRGBA{R: 51, G: 48, B: 42, A: 255},
	BarAxis:       color.NRGBA{R: 115, G: 108, B: 98, A: 255},
	ButtonBg:      color.NRGBA{R: 51, G: 48, B: 42, A: 255},
	InputBg:       color.NRGBA{R: 29, G: 27, B: 24, A: 255},
	InputBorder:   color.NRGBA{R: 76, G: 71, B: 63, A: 255},
	HoverBg:       color.NRGBA{R: 70, G: 65, B: 58, A: 180},
	SelectionBg:   color.NRGBA{R: 224, G: 116, B: 76, A: 65},
}

// CategoryColors returns background and foreground badge colors for a given expense category.
func CategoryColors(cat string, dark bool) (bg, fg color.NRGBA) {
	if dark {
		switch cat {
		case "Food":
			return color.NRGBA{R: 76, G: 52, B: 30, A: 255}, color.NRGBA{R: 247, G: 188, B: 116, A: 255}
		case "Transit":
			return color.NRGBA{R: 32, G: 58, B: 74, A: 255}, color.NRGBA{R: 132, G: 204, B: 240, A: 255}
		case "Lodging":
			return color.NRGBA{R: 60, G: 44, B: 74, A: 255}, color.NRGBA{R: 206, G: 168, B: 242, A: 255}
		case "Tickets":
			return color.NRGBA{R: 30, G: 66, B: 54, A: 255}, color.NRGBA{R: 122, G: 214, B: 176, A: 255}
		default:
			return color.NRGBA{R: 58, G: 55, B: 50, A: 255}, color.NRGBA{R: 196, G: 189, B: 178, A: 255}
		}
	}
	switch cat {
	case "Food":
		return color.NRGBA{R: 252, G: 237, B: 218, A: 255}, color.NRGBA{R: 158, G: 84, B: 18, A: 255}
	case "Transit":
		return color.NRGBA{R: 224, G: 240, B: 250, A: 255}, color.NRGBA{R: 28, G: 102, B: 148, A: 255}
	case "Lodging":
		return color.NRGBA{R: 239, G: 231, B: 250, A: 255}, color.NRGBA{R: 104, G: 62, B: 154, A: 255}
	case "Tickets":
		return color.NRGBA{R: 224, G: 245, B: 235, A: 255}, color.NRGBA{R: 24, G: 118, B: 82, A: 255}
	default:
		return color.NRGBA{R: 236, G: 232, B: 224, A: 255}, color.NRGBA{R: 92, G: 86, B: 77, A: 255}
	}
}

// SplitTripTheme implements fyne.Theme with a warm personal-software aesthetic and explicit light/dark mode.
type SplitTripTheme struct {
	Dark bool
}

func NewSplitTripTheme(dark bool) *SplitTripTheme {
	return &SplitTripTheme{Dark: dark}
}

func (t *SplitTripTheme) Palette() Palette {
	if t.Dark {
		return darkPalette
	}
	return lightPalette
}

func (t *SplitTripTheme) variant() fyne.ThemeVariant {
	if t.Dark {
		return theme.VariantDark
	}
	return theme.VariantLight
}

func (t *SplitTripTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	p := t.Palette()
	switch name {
	case theme.ColorNameBackground:
		return p.WindowBg
	case theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return p.Surface
	case theme.ColorNameHeaderBackground:
		return p.HeaderBg
	case theme.ColorNameForeground:
		return p.TextPrimary
	case theme.ColorNamePlaceHolder:
		return p.TextMuted
	case theme.ColorNameDisabled:
		return p.TextMuted
	case theme.ColorNamePrimary:
		return p.Accent
	case theme.ColorNameForegroundOnPrimary:
		return color.NRGBA{R: 255, G: 253, B: 250, A: 255}
	case theme.ColorNameSuccess:
		return p.Positive
	case theme.ColorNameForegroundOnSuccess:
		return color.NRGBA{R: 255, G: 253, B: 250, A: 255}
	case theme.ColorNameError:
		return p.Negative
	case theme.ColorNameForegroundOnError:
		return color.NRGBA{R: 255, G: 253, B: 250, A: 255}
	case theme.ColorNameWarning:
		return p.Warning
	case theme.ColorNameButton:
		return p.ButtonBg
	case theme.ColorNameDisabledButton:
		return p.SurfaceAlt
	case theme.ColorNameInputBackground:
		return p.InputBg
	case theme.ColorNameInputBorder:
		return p.InputBorder
	case theme.ColorNameSeparator:
		return p.Divider
	case theme.ColorNameHover:
		return p.HoverBg
	case theme.ColorNameFocus:
		return p.Accent
	case theme.ColorNameSelection:
		return p.SelectionBg
	case theme.ColorNameScrollBar:
		return p.Border
	case theme.ColorNameScrollBarBackground:
		return color.NRGBA{R: 0, G: 0, B: 0, A: 0}
	default:
		return theme.DefaultTheme().Color(name, t.variant())
	}
}

func (t *SplitTripTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *SplitTripTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *SplitTripTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 13.5
	case theme.SizeNameHeadingText:
		return 20
	case theme.SizeNameSubHeadingText:
		return 15.5
	case theme.SizeNameCaptionText:
		return 11.5
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 9
	case theme.SizeNameButtonRadius:
		return 7
	case theme.SizeNameInputRadius:
		return 7
	case theme.SizeNameCardRadius:
		return 10
	case theme.SizeNameDialogRadius:
		return 12
	case theme.SizeNamePopupRadius:
		return 8
	case theme.SizeNameSelectionRadius:
		return 6
	default:
		return theme.DefaultTheme().Size(name)
	}
}
