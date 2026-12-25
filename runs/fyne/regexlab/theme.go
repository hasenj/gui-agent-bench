package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// regexLabTheme is a custom Fyne theme with crisp developer-tool colors
// and explicit Light / Dark variant toggling.
type regexLabTheme struct {
	base    fyne.Theme
	variant fyne.ThemeVariant
}

func newRegexLabTheme(variant fyne.ThemeVariant) fyne.Theme {
	return &regexLabTheme{
		base:    theme.DefaultTheme(),
		variant: variant,
	}
}

func (t *regexLabTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	if t.variant == theme.VariantDark {
		switch name {
		case theme.ColorNameBackground:
			return color.NRGBA{R: 15, G: 23, B: 42, A: 255} // slate-900
		case theme.ColorNameInputBackground:
			return color.NRGBA{R: 23, G: 33, B: 52, A: 255}
		case theme.ColorNameHeaderBackground:
			return color.NRGBA{R: 20, G: 30, B: 48, A: 255}
		case theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
			return color.NRGBA{R: 26, G: 37, B: 58, A: 255}
		case theme.ColorNameButton:
			return color.NRGBA{R: 38, G: 52, B: 73, A: 255}
		case theme.ColorNameHover:
			return color.NRGBA{R: 51, G: 65, B: 85, A: 180}
		case theme.ColorNameInputBorder:
			return color.NRGBA{R: 56, G: 72, B: 96, A: 255}
		case theme.ColorNameSeparator:
			return color.NRGBA{R: 40, G: 53, B: 74, A: 255}
		case theme.ColorNameForeground:
			return color.NRGBA{R: 241, G: 245, B: 249, A: 255}
		case theme.ColorNameDisabled:
			return color.NRGBA{R: 148, G: 163, B: 184, A: 255}
		case theme.ColorNamePlaceHolder:
			return color.NRGBA{R: 130, G: 148, B: 175, A: 255}
		case theme.ColorNamePrimary:
			return color.NRGBA{R: 59, G: 130, B: 246, A: 255}
		case theme.ColorNameForegroundOnPrimary:
			return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		case theme.ColorNameSelection:
			return color.NRGBA{R: 59, G: 130, B: 246, A: 72}
		case theme.ColorNameError:
			return color.NRGBA{R: 248, G: 113, B: 113, A: 255}
		case theme.ColorNameSuccess:
			return color.NRGBA{R: 52, G: 211, B: 153, A: 255}
		case theme.ColorNameWarning:
			return color.NRGBA{R: 251, G: 191, B: 36, A: 255}
		}
		return t.base.Color(name, theme.VariantDark)
	}

	// Light variant
	switch name {
	case theme.ColorNameBackground:
		return color.NRGBA{R: 244, G: 247, B: 251, A: 255}
	case theme.ColorNameInputBackground:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameHeaderBackground:
		return color.NRGBA{R: 232, G: 238, B: 246, A: 255}
	case theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameButton:
		return color.NRGBA{R: 226, G: 232, B: 240, A: 255}
	case theme.ColorNameHover:
		return color.NRGBA{R: 203, G: 213, B: 225, A: 140}
	case theme.ColorNameInputBorder:
		return color.NRGBA{R: 196, G: 207, B: 222, A: 255}
	case theme.ColorNameSeparator:
		return color.NRGBA{R: 216, G: 224, B: 235, A: 255}
	case theme.ColorNameForeground:
		return color.NRGBA{R: 15, G: 23, B: 42, A: 255}
	case theme.ColorNameDisabled:
		return color.NRGBA{R: 92, G: 108, B: 130, A: 255}
	case theme.ColorNamePlaceHolder:
		return color.NRGBA{R: 115, G: 130, B: 150, A: 255}
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 37, G: 99, B: 235, A: 255}
	case theme.ColorNameForegroundOnPrimary:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameSelection:
		return color.NRGBA{R: 37, G: 99, B: 235, A: 42}
	case theme.ColorNameError:
		return color.NRGBA{R: 220, G: 38, B: 38, A: 255}
	case theme.ColorNameSuccess:
		return color.NRGBA{R: 5, G: 150, B: 105, A: 255}
	case theme.ColorNameWarning:
		return color.NRGBA{R: 217, G: 119, B: 6, A: 255}
	}
	return t.base.Color(name, theme.VariantLight)
}

func (t *regexLabTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base.Font(style)
}

func (t *regexLabTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

func (t *regexLabTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 13
	case theme.SizeNameCaptionText:
		return 11
	case theme.SizeNamePadding:
		return 5
	case theme.SizeNameInnerPadding:
		return 6
	}
	return t.base.Size(name)
}

// HighlightPalette holds curated surface and match/capture-group highlight colors
// for either Light or Dark mode.
type HighlightPalette struct {
	SurfaceBg     color.NRGBA
	SurfaceBorder color.NRGBA
	HeaderBarBg   color.NRGBA
	StatusBarBg   color.NRGBA
	ErrorBg       color.NRGBA
	ErrorBorder   color.NRGBA
	ErrorFg       color.NRGBA
	MutedFg       color.NRGBA
	AccentFg      color.NRGBA
	SuccessFg     color.NRGBA
	WarnFg        color.NRGBA
	ZebraRowBg    color.NRGBA
	SelectedRowBg color.NRGBA

	NormalStyle   *widget.CustomTextGridStyle
	FullMatch     *widget.CustomTextGridStyle
	SelectedMatch *widget.CustomTextGridStyle
	Groups        []*widget.CustomTextGridStyle
	SelectedGroup []*widget.CustomTextGridStyle
}

func paletteForVariant(v fyne.ThemeVariant) HighlightPalette {
	mono := fyne.TextStyle{Monospace: true}
	monoBold := fyne.TextStyle{Monospace: true, Bold: true}

	if v == theme.VariantDark {
		fg := color.NRGBA{R: 226, G: 232, B: 240, A: 255}
		return HighlightPalette{
			SurfaceBg:     color.NRGBA{R: 19, G: 28, B: 46, A: 255},
			SurfaceBorder: color.NRGBA{R: 47, G: 62, B: 88, A: 255},
			HeaderBarBg:   color.NRGBA{R: 22, G: 33, B: 54, A: 255},
			StatusBarBg:   color.NRGBA{R: 13, G: 20, B: 36, A: 255},
			ErrorBg:       color.NRGBA{R: 69, G: 18, B: 26, A: 255},
			ErrorBorder:   color.NRGBA{R: 220, G: 38, B: 38, A: 255},
			ErrorFg:       color.NRGBA{R: 254, G: 202, B: 202, A: 255},
			MutedFg:       color.NRGBA{R: 148, G: 163, B: 184, A: 255},
			AccentFg:      color.NRGBA{R: 96, G: 165, B: 250, A: 255},
			SuccessFg:     color.NRGBA{R: 52, G: 211, B: 153, A: 255},
			WarnFg:        color.NRGBA{R: 251, G: 191, B: 36, A: 255},
			ZebraRowBg:    color.NRGBA{R: 24, G: 35, B: 56, A: 255},
			SelectedRowBg: color.NRGBA{R: 37, G: 78, B: 148, A: 255},

			NormalStyle: &widget.CustomTextGridStyle{
				TextStyle: mono,
				FGColor:   fg,
			},
			FullMatch: &widget.CustomTextGridStyle{
				TextStyle: mono,
				FGColor:   color.NRGBA{R: 219, G: 234, B: 254, A: 255},
				BGColor:   color.NRGBA{R: 30, G: 58, B: 108, A: 255},
			},
			SelectedMatch: &widget.CustomTextGridStyle{
				TextStyle: monoBold,
				FGColor:   color.NRGBA{R: 15, G: 23, B: 42, A: 255},
				BGColor:   color.NRGBA{R: 250, G: 204, B: 21, A: 255}, // bright gold selection
			},
			Groups: []*widget.CustomTextGridStyle{
				// $1 emerald
				{TextStyle: mono, FGColor: color.NRGBA{R: 167, G: 243, B: 208, A: 255}, BGColor: color.NRGBA{R: 16, G: 78, B: 62, A: 255}},
				// $2 amber
				{TextStyle: mono, FGColor: color.NRGBA{R: 253, G: 230, B: 138, A: 255}, BGColor: color.NRGBA{R: 112, G: 66, B: 18, A: 255}},
				// $3 violet
				{TextStyle: mono, FGColor: color.NRGBA{R: 221, G: 214, B: 254, A: 255}, BGColor: color.NRGBA{R: 82, G: 45, B: 134, A: 255}},
				// $4 rose
				{TextStyle: mono, FGColor: color.NRGBA{R: 254, G: 205, B: 211, A: 255}, BGColor: color.NRGBA{R: 126, G: 34, B: 66, A: 255}},
				// $5 cyan
				{TextStyle: mono, FGColor: color.NRGBA{R: 165, G: 243, B: 252, A: 255}, BGColor: color.NRGBA{R: 18, G: 84, B: 106, A: 255}},
				// $6 orange
				{TextStyle: mono, FGColor: color.NRGBA{R: 254, G: 215, B: 170, A: 255}, BGColor: color.NRGBA{R: 124, G: 52, B: 20, A: 255}},
			},
			SelectedGroup: []*widget.CustomTextGridStyle{
				// Selected capture groups keep distinct hues with bold high-contrast ink
				{TextStyle: monoBold, FGColor: color.NRGBA{R: 6, G: 42, B: 32, A: 255}, BGColor: color.NRGBA{R: 52, G: 211, B: 153, A: 255}},
				{TextStyle: monoBold, FGColor: color.NRGBA{R: 54, G: 28, B: 4, A: 255}, BGColor: color.NRGBA{R: 251, G: 191, B: 36, A: 255}},
				{TextStyle: monoBold, FGColor: color.NRGBA{R: 34, G: 16, B: 68, A: 255}, BGColor: color.NRGBA{R: 196, G: 181, B: 253, A: 255}},
				{TextStyle: monoBold, FGColor: color.NRGBA{R: 68, G: 10, B: 28, A: 255}, BGColor: color.NRGBA{R: 251, G: 113, B: 133, A: 255}},
				{TextStyle: monoBold, FGColor: color.NRGBA{R: 8, G: 47, B: 60, A: 255}, BGColor: color.NRGBA{R: 56, G: 189, B: 248, A: 255}},
				{TextStyle: monoBold, FGColor: color.NRGBA{R: 62, G: 24, B: 6, A: 255}, BGColor: color.NRGBA{R: 251, G: 146, B: 60, A: 255}},
			},
		}
	}

	// Light mode palette
	fg := color.NRGBA{R: 15, G: 23, B: 42, A: 255}
	return HighlightPalette{
		SurfaceBg:     color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		SurfaceBorder: color.NRGBA{R: 203, G: 213, B: 225, A: 255},
		HeaderBarBg:   color.NRGBA{R: 236, G: 241, B: 248, A: 255},
		StatusBarBg:   color.NRGBA{R: 232, G: 238, B: 246, A: 255},
		ErrorBg:       color.NRGBA{R: 254, G: 226, B: 226, A: 255},
		ErrorBorder:   color.NRGBA{R: 220, G: 38, B: 38, A: 255},
		ErrorFg:       color.NRGBA{R: 153, G: 27, B: 27, A: 255},
		MutedFg:       color.NRGBA{R: 100, G: 116, B: 139, A: 255},
		AccentFg:      color.NRGBA{R: 37, G: 99, B: 235, A: 255},
		SuccessFg:     color.NRGBA{R: 5, G: 150, B: 105, A: 255},
		WarnFg:        color.NRGBA{R: 180, G: 83, B: 9, A: 255},
		ZebraRowBg:    color.NRGBA{R: 246, G: 249, B: 253, A: 255},
		SelectedRowBg: color.NRGBA{R: 219, G: 234, B: 254, A: 255},

		NormalStyle: &widget.CustomTextGridStyle{
			TextStyle: mono,
			FGColor:   fg,
		},
		FullMatch: &widget.CustomTextGridStyle{
			TextStyle: mono,
			FGColor:   color.NRGBA{R: 30, G: 58, B: 138, A: 255},
			BGColor:   color.NRGBA{R: 219, G: 234, B: 254, A: 255},
		},
		SelectedMatch: &widget.CustomTextGridStyle{
			TextStyle: monoBold,
			FGColor:   color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			BGColor:   color.NRGBA{R: 37, G: 99, B: 235, A: 255}, // bold cobalt selection
		},
		Groups: []*widget.CustomTextGridStyle{
			// $1 emerald
			{TextStyle: mono, FGColor: color.NRGBA{R: 6, G: 95, B: 70, A: 255}, BGColor: color.NRGBA{R: 209, G: 250, B: 229, A: 255}},
			// $2 amber
			{TextStyle: mono, FGColor: color.NRGBA{R: 146, G: 64, B: 14, A: 255}, BGColor: color.NRGBA{R: 254, G: 243, B: 199, A: 255}},
			// $3 violet
			{TextStyle: mono, FGColor: color.NRGBA{R: 91, G: 33, B: 182, A: 255}, BGColor: color.NRGBA{R: 237, G: 233, B: 254, A: 255}},
			// $4 rose
			{TextStyle: mono, FGColor: color.NRGBA{R: 159, G: 18, B: 57, A: 255}, BGColor: color.NRGBA{R: 255, G: 228, B: 230, A: 255}},
			// $5 cyan
			{TextStyle: mono, FGColor: color.NRGBA{R: 21, G: 94, B: 117, A: 255}, BGColor: color.NRGBA{R: 207, G: 250, B: 254, A: 255}},
			// $6 orange
			{TextStyle: mono, FGColor: color.NRGBA{R: 154, G: 52, B: 18, A: 255}, BGColor: color.NRGBA{R: 255, G: 237, B: 213, A: 255}},
		},
		SelectedGroup: []*widget.CustomTextGridStyle{
			{TextStyle: monoBold, FGColor: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, BGColor: color.NRGBA{R: 5, G: 150, B: 105, A: 255}},
			{TextStyle: monoBold, FGColor: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, BGColor: color.NRGBA{R: 217, G: 119, B: 6, A: 255}},
			{TextStyle: monoBold, FGColor: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, BGColor: color.NRGBA{R: 124, G: 58, B: 237, A: 255}},
			{TextStyle: monoBold, FGColor: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, BGColor: color.NRGBA{R: 225, G: 29, B: 72, A: 255}},
			{TextStyle: monoBold, FGColor: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, BGColor: color.NRGBA{R: 8, G: 145, B: 178, A: 255}},
			{TextStyle: monoBold, FGColor: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, BGColor: color.NRGBA{R: 234, G: 88, B: 12, A: 255}},
		},
	}
}
