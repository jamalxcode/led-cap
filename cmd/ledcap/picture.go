package main

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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
	preview  *canvas.Image
	info     *widget.Label
	fitSel   *widget.Select
	modeSel  *widget.Select
	sendBtn  *widget.Button
	animGen  atomic.Int64
	pickPath string
}

func (u *ui) buildPictureCard() fyne.CanvasObject {
	p := &u.picture
	p.info = widget.NewLabel("Choose a PNG, JPEG or GIF, or drop one on this window.")
	p.info.Wrapping = fyne.TextWrapWord
	choose := widget.NewButtonWithIcon("Choose picture…", theme.FolderOpenIcon(), u.choosePicture)
	p.fitSel = widget.NewSelect(fitNames, func(string) { u.renderPicture() })
	p.fitSel.SetSelectedIndex(u.prefs.IntWithFallback("fit", 0))
	p.modeSel = widget.NewSelect(modeNames, nil)
	p.modeSel.SetSelected("Static")

	p.preview = canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	p.preview.FillMode = canvas.ImageFillOriginal
	p.preview.ScaleMode = canvas.ImageScalePixels
	box := container.NewHScroll(container.NewStack(canvas.NewRectangle(color.Black), p.preview))
	box.SetMinSize(fyne.NewSize(560, 140))

	p.sendBtn = widget.NewButtonWithIcon("Send picture", theme.MailSendIcon(), u.sendPicture)
	p.sendBtn.Importance = widget.HighImportance

	u.w.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		if len(uris) > 0 && isPicture(uris[0].Path()) {
			u.loadPicture(uris[0].Path())
		}
	})

	return widget.NewCard("Picture", "PNG, JPEG or animated GIF, scaled to the cap's screen", container.NewVBox(
		container.NewHBox(choose, widget.NewLabel("Size"), p.fitSel),
		p.info,
		box,
		container.NewHBox(p.sendBtn, widget.NewLabel("Effect (still pictures)"), p.modeSel),
	))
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

	gen := p.animGen.Add(1)
	frames, delays := p.frames, p.delays
	p.setPreview(frames[0])
	if len(frames) > 1 {
		go func() {
			for i := 1; ; i = (i + 1) % len(frames) {
				time.Sleep(time.Duration(max(delays[(i+len(frames)-1)%len(frames)], 20)) * time.Millisecond)
				if p.animGen.Load() != gen {
					return
				}
				f := frames[i]
				fyne.Do(func() {
					if p.animGen.Load() == gen {
						p.setPreview(f)
					}
				})
			}
		}()
	}
}

func (p *picture) setPreview(f protocol.Frame444) {
	p.preview.Image = ledImage(f.W, f.H, func(x, y int) (color.RGBA, bool) {
		c := f.Px[y*f.W+x]
		// show what the cap can show: 4 bits per channel
		r, g, b := protocol.RGB444(c[0])*17, protocol.RGB444(c[1])*17, protocol.RGB444(c[2])*17
		return color.RGBA{r, g, b, 255}, r|g|b != 0
	})
	p.preview.SetMinSize(fyne.NewSize(float32(f.W*8), float32(f.H*8)))
	p.preview.Refresh()
}

// ledImage draws a w×h panel as round LEDs, 8 px each.
func ledImage(w, h int, at func(x, y int) (color.RGBA, bool)) image.Image {
	const s = 8
	img := image.NewRGBA(image.Rect(0, 0, w*s, h*s))
	off := color.RGBA{24, 24, 24, 255}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c, on := at(x, y)
			if !on {
				c = off
			}
			for dy := 1; dy < s-1; dy++ {
				for dx := 1; dx < s-1; dx++ {
					if (dx*2-s+1)*(dx*2-s+1)+(dy*2-s+1)*(dy*2-s+1) <= (s-2)*(s-2) {
						img.SetRGBA(x*s+dx, y*s+dy, c)
					}
				}
			}
		}
	}
	return img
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
	mode := modeValues[p.modeSel.Selected]
	frames, delays := p.frames, p.delays
	speed := byte(u.speed.Value)
	p.sendBtn.Disable()
	u.progress.SetValue(0)
	u.progress.Show()
	u.msg.SetText("Sending picture…")
	go func() {
		err := c.SendPicture(frames, delays, mode, speed, func(i, n int) {
			fyne.Do(func() { u.progress.SetValue(float64(i) / float64(n)) })
		})
		fyne.Do(func() {
			u.progress.Hide()
			p.sendBtn.Enable()
			if err != nil {
				u.addLog("picture failed: " + err.Error())
				u.msg.SetText("Picture failed: " + err.Error())
				return
			}
			u.msg.SetText("Picture sent ✓")
		})
	}()
}

// isPicture is used for drag-and-drop filtering.
func isPicture(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return true
	}
	return false
}
