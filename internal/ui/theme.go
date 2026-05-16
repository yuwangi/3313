package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type CustomTheme struct{}

func (m *CustomTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if variant == theme.VariantLight {
		switch name {
		case theme.ColorNameBackground:
			return color.NRGBA{R: 248, G: 250, B: 252, A: 255} // Very light Slate
		case theme.ColorNamePrimary:
			return color.NRGBA{R: 139, G: 92, B: 246, A: 255} // Vibrant Violet 500
		case theme.ColorNameInputBackground:
			return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		case theme.ColorNameButton:
			return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		case theme.ColorNameScrollBar:
			return color.NRGBA{R: 209, G: 213, B: 219, A: 150}
		case theme.ColorNameForeground:
			return color.NRGBA{R: 31, G: 41, B: 55, A: 255} // Very dark Gray for text
		}
	} else {
		switch name {
		case theme.ColorNameBackground:
			return color.NRGBA{R: 15, G: 23, B: 42, A: 255} // Slate 900
		case theme.ColorNamePrimary:
			return color.NRGBA{R: 167, G: 139, B: 250, A: 255} // Violet 400 (Brighter for dark mode)
		case theme.ColorNameInputBackground:
			return color.NRGBA{R: 30, G: 41, B: 59, A: 255} // Slate 800
		case theme.ColorNameButton:
			return color.NRGBA{R: 51, G: 65, B: 85, A: 255} // Slate 700
		case theme.ColorNameForeground:
			return color.NRGBA{R: 248, G: 250, B: 252, A: 255} // Very light text
		case theme.ColorNameScrollBar:
			return color.NRGBA{R: 71, G: 85, B: 105, A: 150} // Slate 600
		}
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (m *CustomTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m *CustomTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m *CustomTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 12
	case theme.SizeNameInputRadius:
		return 8
	case theme.SizeNameSelectionRadius:
		return 8
	}
	return theme.DefaultTheme().Size(name)
}
