package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
)

var fitNames = []string{"Fit whole picture", "Fill screen (crop)", "Fit height (wide, for scrolling)"}

type picture struct {
	pic      *render.Picture
	name     string
	frames   []protocol.Frame444
	delays   []int
	preview  *ledPlayer
	info     *widget.Label
	fitSel   *widget.Select
	modeSel  *widget.Select
	sendBtn  *widget.Button
	pickPath string
}

func (u *ui) buildPictureCard() fyne.CanvasObject {
	p := &u.picture
	p.info = caption("No picture chosen. Choose one, or drop a PNG, JPEG or GIF on this window.")
	choose := widget.NewButtonWithIcon("Choose…", theme.FolderOpenIcon(), u.choosePicture)
	p.fitSel = widget.NewSelect(fitNames, func(string) { u.renderPicture() })
	p.fitSel.SetSelectedIndex(u.prefs.IntWithFallback("fit", 0))
	p.modeSel = widget.NewSelect(modeNames, nil)
	p.modeSel.SetSelected("Static")

	p.preview = newLEDPlayer()
	p.sendBtn = widget.NewButtonWithIcon("Send to Cap", theme.MailSendIcon(), u.sendPicture)
	p.sendBtn.Importance = widget.HighImportance

	u.w.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		if len(uris) > 0 && isPicture(uris[0].Path()) {
			u.loadPicture(uris[0].Path())
		}
	})

	return pageView("Picture", "PNG, JPEG or animated GIF, scaled to the cap's screen.",
		container.NewVBox(
			group(form(
				widget.NewLabel("Picture:"), container.NewHBox(choose),
				widget.NewLabel("Size:"), container.NewHBox(p.fitSel),
				widget.NewLabel("Effect:"), container.NewHBox(p.modeSel, caption("for still pictures")),
			)),
			section("Preview"),
			ledBox(p.preview.img),
			p.info,
		),
		p.sendBtn)
}

func (u *ui) choosePicture() {
	d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil || r == nil {
			return
		}
		path := r.URI().Path()
		r.Close()
		u.loadPicture(path)
	}, u.w)
	d.SetFilter(storage.NewExtensionFileFilter([]string{".png", ".jpg", ".jpeg", ".gif", ".PNG", ".JPG", ".JPEG", ".GIF"}))
	if dir := u.prefs.String("pictureDir"); dir != "" {
		if l, err := storage.ListerForURI(storage.NewFileURI(dir)); err == nil {
			d.SetLocation(l)
		}
	}
	d.Resize(fyne.NewSize(760, 520))
	d.Show()
}

func (u *ui) loadPicture(path string) {
	p := &u.picture
	pic, err := render.LoadPicture(path)
	if err != nil {
		p.info.SetText("Couldn't open " + filepath.Base(path) + ": " + err.Error())
		return
	}
	u.prefs.SetString("pictureDir", filepath.Dir(path))
	p.pic, p.name = pic, filepath.Base(path)
	u.renderPicture()
}

// renderPicture scales the loaded picture to the panel and starts the preview.
func (u *ui) renderPicture() {
	p := &u.picture
	if p.pic == nil || p.info == nil {
		return
	}
	h, w, err := u.panel()
	if err != nil {
		p.info.SetText(err.Error())
		return
	}
	fit := render.Fit(p.fitSel.SelectedIndex())
	u.prefs.SetInt("fit", int(fit))
	p.frames = p.pic.Render(h, w, fit, 512)
	p.delays = append([]int(nil), p.pic.Delays...)
	desc := fmt.Sprintf("%s: %d×%d", p.name, p.frames[0].W, p.frames[0].H)
	if p.pic.Animated() {
		desc += fmt.Sprintf(", %d frames (animation)", len(p.frames))
		if len(p.frames) == render.MaxFrames {
			desc += ", thinned to fit the cap's memory"
		}
	} else if p.frames[0].W > w {
		desc += " (wider than the screen: pick a scroll effect)"
		if p.modeSel.Selected == "Static" {
			p.modeSel.SetSelected("Scroll left")
		}
	}
	p.info.SetText(desc)

	p.preview.play(p.frames, p.delays)
}

func (u *ui) sendPicture() {
	p := &u.picture
	c := u.currentCap()
	if c == nil {
		return
	}
	if len(p.frames) == 0 {
		p.info.SetText("Choose a picture first.")
		return
	}
	u.stage.Stop()
	mode := modeValues[p.modeSel.Selected]
	frames, delays := p.frames, p.delays
	speed := byte(u.speed.Value)
	u.upload("Picture", "Picture", p.sendBtn, func(prog func(i, n int)) error {
		return c.SendPicture(frames, delays, mode, speed, prog)
	})
}

// isPicture is used for drag-and-drop filtering.
func isPicture(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return true
	}
	return false
}
