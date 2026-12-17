package main

import (
	"image/color"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// macTheme makes Fyne look like a Mac app: the system font (SF), the user's
// accent colour, macOS window and control colours, and macOS metrics
// (13 pt text, 6 pt corner radius, tight padding). It follows Light/Dark mode.
type macTheme struct {
	font, mono fyne.Resource
	accent     color.Color
}

func newMacTheme() *macTheme {
	t := &macTheme{accent: systemAccent()}
	// The system font is read from macOS at run time, never bundled.
	if b, err := os.ReadFile("/System/Library/Fonts/SFNS.ttf"); err == nil {
		t.font = fyne.NewStaticResource("SFNS.ttf", b)
	}
	if b, err := os.ReadFile("/System/Library/Fonts/SFNSMono.ttf"); err == nil {
		t.mono = fyne.NewStaticResource("SFNSMono.ttf", b)
	}
	return t
}

// headingStyle marks title text (bold+italic is used nowhere else).
var headingStyle = fyne.TextStyle{Bold: true, Italic: true}

func rgb(r, g, b uint8) color.NRGBA { return color.NRGBA{r, g, b, 255} }

func (t *macTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	dark := v == theme.VariantDark
	pick := func(light, d color.Color) color.Color {
		if dark {
			return d
		}
		return light
	}
	switch n {
	case theme.ColorNamePrimary, theme.ColorNameFocus, theme.ColorNameHyperlink:
		if n == theme.ColorNameFocus {
			r, g, b, _ := t.accent.RGBA()
			return color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), 0x80}
		}
		return t.accent
	case theme.ColorNameSelection:
		r, g, b, _ := t.accent.RGBA()
		return color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), 0x40}
	case theme.ColorNameForegroundOnPrimary:
		return color.White
	case theme.ColorNameBackground:
		return pick(rgb(0xec, 0xec, 0xec), rgb(0x1e, 0x1e, 0x1e)) // windowBackgroundColor
	case theme.ColorNameHeaderBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return pick(rgb(0xf6, 0xf6, 0xf6), rgb(0x2a, 0x2a, 0x2a))
	case theme.ColorNameInputBackground:
		return pick(rgb(0xff, 0xff, 0xff), rgb(0x34, 0x34, 0x36))
	case theme.ColorNameInputBorder:
		return pick(rgb(0xcf, 0xcf, 0xcf), rgb(0x48, 0x48, 0x4a))
	case theme.ColorNameButton:
		return pick(rgb(0xff, 0xff, 0xff), rgb(0x55, 0x55, 0x57))
	case theme.ColorNameDisabledButton:
		return pick(rgb(0xf3, 0xf3, 0xf3), rgb(0x3a, 0x3a, 0x3c))
	case theme.ColorNameForeground:
		return pick(color.NRGBA{0, 0, 0, 0xd9}, color.NRGBA{0xff, 0xff, 0xff, 0xd9}) // labelColor
	case theme.ColorNamePlaceHolder:
		return pick(color.NRGBA{0, 0, 0, 0x40}, color.NRGBA{0xff, 0xff, 0xff, 0x40})
	case theme.ColorNameDisabled:
		return pick(color.NRGBA{0, 0, 0, 0x70}, color.NRGBA{0xff, 0xff, 0xff, 0x70}) // secondaryLabelColor-ish
	case theme.ColorNameSeparator:
		return pick(color.NRGBA{0, 0, 0, 0x1a}, color.NRGBA{0xff, 0xff, 0xff, 0x1a})
	case theme.ColorNameHover:
		return pick(color.NRGBA{0, 0, 0, 0x0d}, color.NRGBA{0xff, 0xff, 0xff, 0x0f})
	case theme.ColorNamePressed:
		return pick(color.NRGBA{0, 0, 0, 0x1a}, color.NRGBA{0xff, 0xff, 0xff, 0x1a})
	case theme.ColorNameScrollBar:
		return pick(color.NRGBA{0, 0, 0, 0x50}, color.NRGBA{0xff, 0xff, 0xff, 0x50})
	case theme.ColorNameShadow:
		return color.NRGBA{0, 0, 0, 0x30}
	case theme.ColorNameSuccess:
		return pick(rgb(0x28, 0xcd, 0x41), rgb(0x32, 0xd7, 0x4b))
	case theme.ColorNameError:
		return pick(rgb(0xff, 0x3b, 0x30), rgb(0xff, 0x45, 0x3a))
	}
	return theme.DefaultTheme().Color(n, v)
}

// groupColor is the fill of a System Settings-style grouped box.
func groupColor(v fyne.ThemeVariant) color.Color {
	if v == theme.VariantDark {
		return color.NRGBA{0xff, 0xff, 0xff, 0x0d}
	}
	return color.NRGBA{0xff, 0xff, 0xff, 0xb3}
}

// sidebarColor is the source-list background.
func sidebarColor(v fyne.ThemeVariant) color.Color {
	if v == theme.VariantDark {
		return rgb(0x26, 0x26, 0x28)
	}
	return rgb(0xe3, 0xe3, 0xe6)
}

func (t *macTheme) Font(s fyne.TextStyle) fyne.Resource {
	if s.Monospace && t.mono != nil {
		return t.mono
	}
	// SF is a variable font and Fyne can't pick its bold weight. Titles and
	// section headings ask for headingStyle and get Fyne's bold sans; all
	// other text, including button labels (which Fyne marks bold), is SF
	// regular, like native Mac controls.
	if s == headingStyle {
		return theme.DefaultTheme().Font(fyne.TextStyle{Bold: true})
	}
	if t.font != nil && !s.Symbol {
		return t.font
	}
	return theme.DefaultTheme().Font(s)
}

func (t *macTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }

func (t *macTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameText:
		return 13
	case theme.SizeNameCaptionText:
		return 11
	case theme.SizeNameHeadingText:
		return 22
	case theme.SizeNameSubHeadingText:
		return 15
	case theme.SizeNamePadding:
		return 4
	case theme.SizeNameInnerPadding:
		return 7
	case theme.SizeNameLineSpacing:
		return 3
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 6
	case theme.SizeNameInputBorder:
		return 1
	case theme.SizeNameScrollBar:
		return 7
	case theme.SizeNameScrollBarSmall:
		return 3
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameInlineIcon:
		return 16
	}
	return theme.DefaultTheme().Size(n)
}
