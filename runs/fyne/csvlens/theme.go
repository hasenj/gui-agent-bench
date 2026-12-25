package main

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// lensTheme wraps Fyne's default theme with an explicit Light/Dark variant
// and refined desktop colors, borders, and typography spacing.
type lensTheme struct {
	base    fyne.Theme
	variant fyne.ThemeVariant
}

func newLensTheme(variant fyne.ThemeVariant) *lensTheme {
	return &lensTheme{
		base:    theme.DefaultTheme(),
		variant: variant,
	}
}

func (t *lensTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	if t.variant == theme.VariantDark {
		switch name {
		case theme.ColorNameBackground:
			return color.NRGBA{R: 19, G: 23, B: 32, A: 255}
		case theme.ColorNameHeaderBackground:
			return color.NRGBA{R: 28, G: 34, B: 48, A: 255}
		case theme.ColorNameInputBackground:
			return color.NRGBA{R: 25, G: 31, B: 44, A: 255}
		case theme.ColorNameInputBorder:
			return color.NRGBA{R: 52, G: 62, B: 84, A: 255}
		case theme.ColorNameButton:
			return color.NRGBA{R: 34, G: 42, B: 58, A: 255}
		case theme.ColorNameHover:
			return color.NRGBA{R: 46, G: 58, B: 80, A: 180}
		case theme.ColorNameSeparator:
			return color.NRGBA{R: 42, G: 50, B: 68, A: 255}
		case theme.ColorNameForeground:
			return color.NRGBA{R: 237, G: 242, B: 247, A: 255}
		case theme.ColorNamePlaceHolder:
			return color.NRGBA{R: 142, G: 155, B: 178, A: 255}
		case theme.ColorNamePrimary:
			return color.NRGBA{R: 59, G: 130, B: 246, A: 255}
		case theme.ColorNameSelection:
			return color.NRGBA{R: 37, G: 99, B: 235, A: 95}
		case theme.ColorNameMenuBackground:
			return color.NRGBA{R: 28, G: 34, B: 48, A: 255}
		case theme.ColorNameOverlayBackground:
			return color.NRGBA{R: 24, G: 30, B: 42, A: 255}
		}
	} else {
		switch name {
		case theme.ColorNameBackground:
			return color.NRGBA{R: 250, G: 251, B: 253, A: 255}
		case theme.ColorNameHeaderBackground:
			return color.NRGBA{R: 241, G: 244, B: 249, A: 255}
		case theme.ColorNameInputBackground:
			return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		case theme.ColorNameInputBorder:
			return color.NRGBA{R: 206, G: 214, B: 226, A: 255}
		case theme.ColorNameButton:
			return color.NRGBA{R: 236, G: 240, B: 246, A: 255}
		case theme.ColorNameHover:
			return color.NRGBA{R: 226, G: 232, B: 244, A: 190}
		case theme.ColorNameSeparator:
			return color.NRGBA{R: 222, G: 228, B: 237, A: 255}
		case theme.ColorNameForeground:
			return color.NRGBA{R: 24, G: 31, B: 44, A: 255}
		case theme.ColorNamePlaceHolder:
			return color.NRGBA{R: 118, G: 129, B: 148, A: 255}
		case theme.ColorNamePrimary:
			return color.NRGBA{R: 37, G: 99, B: 235, A: 255}
		case theme.ColorNameSelection:
			return color.NRGBA{R: 191, G: 219, B: 254, A: 220}
		case theme.ColorNameMenuBackground:
			return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		case theme.ColorNameOverlayBackground:
			return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		}
	}
	return t.base.Color(name, t.variant)
}

func (t *lensTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base.Font(style)
}

func (t *lensTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

func (t *lensTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 4
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameText:
		return 13.5
	case theme.SizeNameCaptionText:
		return 11.5
	case theme.SizeNameHeadingText:
		return 16
	case theme.SizeNameSubHeadingText:
		return 14.5
	case theme.SizeNameInputRadius:
		return 6
	case theme.SizeNameSelectionRadius:
		return 4
	}
	return t.base.Size(name)
}

func (t *lensTheme) SurfaceColor() color.Color {
	if t.variant == theme.VariantDark {
		return color.NRGBA{R: 24, G: 29, B: 41, A: 255}
	}
	return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
}

func (t *lensTheme) ToolbarColor() color.Color {
	if t.variant == theme.VariantDark {
		return color.NRGBA{R: 26, G: 32, B: 45, A: 255}
	}
	return color.NRGBA{R: 244, G: 246, B: 250, A: 255}
}

func (t *lensTheme) ZebraRowColor() color.Color {
	if t.variant == theme.VariantDark {
		return color.NRGBA{R: 24, G: 30, B: 42, A: 255}
	}
	return color.NRGBA{R: 246, G: 248, B: 252, A: 255}
}

func (t *lensTheme) SelectedRowColor() color.Color {
	if t.variant == theme.VariantDark {
		return color.NRGBA{R: 34, G: 66, B: 118, A: 255}
	}
	return color.NRGBA{R: 219, G: 234, B: 254, A: 255}
}

func (t *lensTheme) MutedTextColor() color.Color {
	if t.variant == theme.VariantDark {
		return color.NRGBA{R: 148, G: 163, B: 184, A: 255}
	}
	return color.NRGBA{R: 100, G: 116, B: 139, A: 255}
}

// statusDotColor returns a clean semantic accent color for common status values.
func statusDotColor(val string, variant fyne.ThemeVariant) (color.Color, bool) {
	dark := variant == theme.VariantDark
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "paid", "completed", "active", "approved", "success":
		if dark {
			return color.NRGBA{R: 52, G: 211, B: 153, A: 255}, true
		}
		return color.NRGBA{R: 16, G: 185, B: 129, A: 255}, true
	case "pending", "processing", "in progress", "waiting":
		if dark {
			return color.NRGBA{R: 251, G: 191, B: 36, A: 255}, true
		}
		return color.NRGBA{R: 217, G: 119, B: 6, A: 255}, true
	case "overdue", "failed", "error", "rejected", "cancelled", "canceled":
		if dark {
			return color.NRGBA{R: 248, G: 113, B: 113, A: 255}, true
		}
		return color.NRGBA{R: 220, G: 38, B: 38, A: 255}, true
	case "refunded", "archived":
		if dark {
			return color.NRGBA{R: 167, G: 139, B: 250, A: 255}, true
		}
		return color.NRGBA{R: 124, G: 58, B: 237, A: 255}, true
	case "draft", "open", "new":
		if dark {
			return color.NRGBA{R: 148, G: 163, B: 184, A: 255}, true
		}
		return color.NRGBA{R: 100, G: 116, B: 139, A: 255}, true
	default:
		return nil, false
	}
}
