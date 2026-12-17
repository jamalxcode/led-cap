package main

import (
	"image"
	"image/color"
	"math/rand/v2"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/protocol"
)

type partyCard struct {
	name, age *widget.Entry
	preview   *canvas.Image
	info      *widget.Label
	buttons   []*widget.Button
	animGen   atomic.Int64
	busy      atomic.Bool
}

// buildPartyCard makes the birthday buttons: one tap shows a ready-made show on the cap.
func (u *ui) buildPartyCard() fyne.CanvasObject {
	p := &u.party
	p.name = widget.NewEntry()
	p.name.SetPlaceHolder("Name (optional)")
	p.name.SetText(u.prefs.String("partyName"))
	p.age = widget.NewEntry()
	p.age.SetPlaceHolder("Age")
	p.age.SetText(u.prefs.String("partyAge"))
	p.info = widget.NewLabel("Tap a show to put it on the cap. Not connected? Tapping still previews it here.")
	p.info.Wrapping = fyne.TextWrapWord

	p.preview = canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	p.preview.FillMode = canvas.ImageFillOriginal
	p.preview.ScaleMode = canvas.ImageScalePixels
	box := container.NewHScroll(container.NewStack(canvas.NewRectangle(color.Black), p.preview))
	box.SetMinSize(fyne.NewSize(560, 140))

	var anims, banners []fyne.CanvasObject
	for _, pr := range party.Presets {
		b := widget.NewButton(pr.Title, func() { u.showParty(pr) })
		p.buttons = append(p.buttons, b)
		if pr.Banner {
			banners = append(banners, b)
		} else {
			anims = append(anims, b)
		}
	}
	surprise := widget.NewButtonWithIcon("Surprise me", theme.MediaReplayIcon(), func() {
		u.showParty(party.Presets[rand.IntN(len(party.Presets))])
	})
	surprise.Importance = widget.HighImportance
	p.buttons = append(p.buttons, surprise)

	return widget.NewCard("Birthday party", "25 ready-made shows: one tap and it's on the cap", container.NewVBox(
		container.NewGridWithColumns(3, p.name, p.age, surprise),
		box,
		p.info,
		widget.NewLabelWithStyle("Animations", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewGridWithColumns(3, anims...),
		widget.NewLabelWithStyle("Scrolling messages (use the name and age above)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewGridWithColumns(3, banners...),
	))
}

func (u *ui) showParty(pr party.Preset) {
	p := &u.party
	h, w, err := u.panel()
	if err != nil {
		p.info.SetText(err.Error())
		return
	}
	u.prefs.SetString("partyName", p.name.Text)
	u.prefs.SetString("partyAge", p.age.Text)
	show, err := party.Build(pr.ID, party.Params{Name: p.name.Text, Age: p.age.Text, W: w, H: h})
	if err != nil {
		p.info.SetText(err.Error())
		return
	}
	u.animateParty(show.Preview(w))

	c := u.currentCap()
	if c == nil {
		p.info.SetText(pr.Title + ": preview only. Connect the cap to show it.")
		return
	}
	if !p.busy.CompareAndSwap(false, true) {
		p.info.SetText("Still sending the last one…")
		return
	}
	p.info.SetText("Sending " + pr.Title + "…")
	u.progress.SetValue(0)
	u.progress.Show()
	speed := byte(u.speed.Value)
	go func() {
		err := show.Send(c.Session, w, speed, func(i, n int) {
			fyne.Do(func() { u.progress.SetValue(float64(i) / float64(n)) })
		})
		p.busy.Store(false)
		fyne.Do(func() {
			u.progress.Hide()
			if err != nil {
				u.addLog(pr.Title + " failed: " + err.Error())
				p.info.SetText(pr.Title + " failed: " + err.Error())
				return
			}
			p.info.SetText(pr.Title + " is on the cap ✓")
		})
	}()
}

func (u *ui) animateParty(frames []protocol.Frame444, delays []int) {
	p := &u.party
	gen := p.animGen.Add(1)
	set := func(f protocol.Frame444) {
		p.preview.Image = ledImage(f.W, f.H, func(x, y int) (color.RGBA, bool) {
			c := f.Px[y*f.W+x]
			r, g, b := protocol.RGB444(c[0])*17, protocol.RGB444(c[1])*17, protocol.RGB444(c[2])*17
			return color.RGBA{r, g, b, 255}, r|g|b != 0
		})
		p.preview.SetMinSize(fyne.NewSize(float32(f.W*8), float32(f.H*8)))
		p.preview.Refresh()
	}
	set(frames[0])
	if len(frames) < 2 {
		return
	}
	go func() {
		for i := 1; ; i = (i + 1) % len(frames) {
			time.Sleep(time.Duration(max(delays[(i+len(frames)-1)%len(frames)], 20)) * time.Millisecond)
			if p.animGen.Load() != gen {
				return
			}
			f := frames[i]
			fyne.Do(func() {
				if p.animGen.Load() == gen {
					set(f)
				}
			})
		}
	}()
}
