package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/config"
)

// catppuccinTheme loads its palette and font size from the shared ~/.config/whisper_queue/ui_design.json.
type catppuccinTheme struct {
	design config.UIDesign
}

var (
	colBase     = color.NRGBA{R: 0x1e, G: 0x1e, B: 0x2e, A: 0xff}
	colMantle   = color.NRGBA{R: 0x18, G: 0x18, B: 0x25, A: 0xff}
	colCrust    = color.NRGBA{R: 0x11, G: 0x11, B: 0x1b, A: 0xff}
	colSurface0 = color.NRGBA{R: 0x31, G: 0x32, B: 0x44, A: 0xff}
	colSurface1 = color.NRGBA{R: 0x45, G: 0x47, B: 0x5a, A: 0xff}
	colText     = color.NRGBA{R: 0xcd, G: 0xd6, B: 0xf4, A: 0xff}
	colSubtext  = color.NRGBA{R: 0xa6, G: 0xad, B: 0xc8, A: 0xff}
	colBlue     = color.NRGBA{R: 0x89, G: 0xb4, B: 0xfa, A: 0xff}
	colGreen    = color.NRGBA{R: 0xa6, G: 0xe3, B: 0xa1, A: 0xff}
	colRed      = color.NRGBA{R: 0xf3, G: 0x8b, B: 0xa8, A: 0xff}
	colPeach    = color.NRGBA{R: 0xfa, G: 0xb3, B: 0x87, A: 0xff}
)

func newSharedTheme() *catppuccinTheme {
	d := config.LoadUIDesign()
	colBase = config.ParseHexColor(d.Colors.Base, colBase)
	colMantle = config.ParseHexColor(d.Colors.Mantle, colMantle)
	colCrust = config.ParseHexColor(d.Colors.Crust, colCrust)
	colSurface0 = config.ParseHexColor(d.Colors.Surface0, colSurface0)
	colSurface1 = config.ParseHexColor(d.Colors.Surface1, colSurface1)
	colText = config.ParseHexColor(d.Colors.Text, colText)
	colSubtext = config.ParseHexColor(d.Colors.Subtext, colSubtext)
	colBlue = config.ParseHexColor(d.Colors.Blue, colBlue)
	colGreen = config.ParseHexColor(d.Colors.Green, colGreen)
	colRed = config.ParseHexColor(d.Colors.Red, colRed)
	colPeach = config.ParseHexColor(d.Colors.Peach, colPeach)
	return &catppuccinTheme{design: d}
}

func (t *catppuccinTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colBase
	case theme.ColorNameButton:
		return colSurface0
	case theme.ColorNameDisabledButton:
		return colMantle
	case theme.ColorNameForeground:
		return colText
	case theme.ColorNameDisabled:
		return colSurface1
	case theme.ColorNamePlaceHolder:
		return colSubtext
	case theme.ColorNameInputBackground:
		return colMantle
	case theme.ColorNameInputBorder:
		return colSurface1
	case theme.ColorNamePrimary:
		return colBlue
	case theme.ColorNameHover:
		return colSurface1
	case theme.ColorNameSelection:
		return colSurface1
	case theme.ColorNameSeparator:
		return colSurface0
	case theme.ColorNameSuccess:
		return colGreen
	case theme.ColorNameWarning:
		return colPeach
	case theme.ColorNameError:
		return colRed
	case theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return colMantle
	default:
		return theme.DefaultTheme().Color(name, theme.VariantDark)
	}
}

func (t *catppuccinTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *catppuccinTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *catppuccinTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		if t.design.FontSize > 0 {
			return float32(t.design.FontSize)
		}
		return 13
	case theme.SizeNamePadding:
		return 5
	case theme.SizeNameInnerPadding:
		return 6
	case theme.SizeNameInputRadius:
		return 6
	default:
		return theme.DefaultTheme().Size(name)
	}
}
