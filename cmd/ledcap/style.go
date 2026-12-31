package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2/dialog"

	"github.com/jamalxcode/led-cap/message"
	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
)

const (
	customColor = "Custom…"
	allWords    = "whole message"
)

// fillWords lists the message's words, so one can be given its own colour.
func (u *ui) fillWords() {
	if u.wordSel == nil {
		return
	}
	i := u.wordSel.SelectedIndex()
	opts := []string{allWords}
	for k, w := range strings.Fields(u.text.Text) {
		opts = append(opts, fmt.Sprintf("%d. %s", k+1, w))
	}
	for len(u.words) < len(opts)-1 {
		u.words = append(u.words, "")
	}
	u.words = u.words[:len(opts)-1]
	u.wordSel.SetOptions(opts)
	if i < 0 || i >= len(opts) {
		i = 0
	}
	u.wordSel.SetSelectedIndex(i)
}

// showWordColor puts the chosen word's colour in the colour menu.
func (u *ui) showWordColor() {
	c := u.colorBase
	if i := u.wordSel.SelectedIndex(); i > 0 && u.words[i-1] != "" {
		c = u.words[i-1]
	}
	u.setting = true
	if !slices.Contains(colorNames, c) { // a custom colour is listed by its code
		u.colorSel.SetOptions(append(append([]string{}, colorNames...), c, customColor))
	}
	u.colorSel.SetSelected(c)
	u.setting = false
}

func (u *ui) colorPicked(c string) {
	if u.setting {
		return
	}
	if c != customColor {
		u.setColor(c)
		return
	}
	u.showWordColor() // until one is picked
	u.pickColor(func(hex string) { u.setColor(hex); u.showWordColor() })
}

func (u *ui) pickColor(done func(hex string)) {
	d := dialog.NewColorPicker("Custom Colour", "The cap shows 4096 colours, so it uses the nearest one.", func(c color.Color) {
		r, g, b, _ := c.RGBA()
		done(fmt.Sprintf("#%02X%02X%02X", r>>8, g>>8, b>>8))
	}, u.w)
	d.Advanced = true
	d.Show()
}

func (u *ui) setColor(c string) {
	if i := u.wordSel.SelectedIndex(); i > 0 {
		u.words[i-1] = c
	} else {
		u.colorBase = c
		clear(u.words) // choosing for the whole message replaces the words' own colours
	}
	u.refreshPreview()
}

func (u *ui) modeKey() string {
	for k, m := range protocol.Modes {
		if m == modeValues[u.modeSel.Selected] {
			return k
		}
	}
	return "left"
}

func effectName(key string) string {
	for n, m := range modeValues {
		if m == protocol.Modes[key] {
			return n
		}
	}
	return ""
}

// describe is a saved message in a list.
func describe(m message.Message) string {
	s := m.Text + "  ·  " + m.Color
	if len(m.Words) > 0 {
		s += " + word colours"
	}
	if e := effectName(m.Effect); m.Effect != "" && e != "" {
		s += "  ·  " + strings.ToLower(e)
	}
	return s
}

// useMessage puts a saved message on the Message page.
func (u *ui) useMessage(m message.Message) {
	u.colorBase = m.Color
	u.text.SetText(m.Text)
	copy(u.words, m.Words)
	u.wordSel.SetSelectedIndex(0)
	u.showWordColor()
	if e := effectName(m.Effect); m.Effect != "" && slices.Contains(u.modeSel.Options, e) {
		u.modeSel.SetSelected(e)
	}
	u.thin.SetChecked(m.Thin)
	u.refreshPreview()
}

func (u *ui) storeSaved() {
	l := make([]string, len(u.saved))
	for i, m := range u.saved {
		l[i] = m.String()
	}
	u.prefs.SetStringList("saved", l)
}

// renderMessage makes a saved message a show for a playlist.
func renderMessage(m message.Message, h, w int) (party.Show, error) {
	f, _, err := render.Frame(m.Text, render.Options{Height: h, MinWidth: w, Color: m.Color, Words: m.Words, Bold: !m.Thin})
	if err != nil {
		return party.Show{}, err
	}
	return messageShow(f, m.Effect, w), nil
}
