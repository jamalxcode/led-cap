//go:build uishots

package main

import (
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

type variantTheme struct {
	fyne.Theme
	v fyne.ThemeVariant
}

func (t variantTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return t.Theme.Color(n, t.v)
}

// TestWindowShots renders every page; set UI_SHOTS=dir to write PNGs.
func TestWindowShots(t *testing.T) {
	a := test.NewTempApp(t)
	for _, v := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		a.Settings().SetTheme(variantTheme{newMacTheme(), v})
		w := test.NewWindow(nil)
		u := &ui{a: a, w: w, prefs: a.Preferences()}
		u.build()
		w.Resize(fyne.NewSize(860, 900))
		for i := range u.pages {
			u.showPage(u.pages[i].title)
			dir := os.Getenv("UI_SHOTS")
			if dir == "" {
				continue
			}
			img := w.Canvas().Capture()
			f, _ := os.Create(filepath.Join(dir, map[fyne.ThemeVariant]string{theme.VariantLight: "light", theme.VariantDark: "dark"}[v]+"-"+string(rune('0'+i))+".png"))
			png.Encode(f, img)
			f.Close()
		}
		w.Close()
	}
}
