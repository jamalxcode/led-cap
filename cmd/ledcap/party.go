package main

import (
	"fmt"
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
	occasion  int // index into party.Occasions
	animGen   atomic.Int64
	busy      atomic.Bool
}

// buildPartyCard makes the party buttons: one click shows a ready-made show on the cap.
func (u *ui) buildPartyCard() fyne.CanvasObject {
	p := &u.party
	p.name = widget.NewEntry()
	p.name.SetPlaceHolder("Optional")
	p.name.SetText(u.prefs.String("partyName"))
	p.age = widget.NewEntry()
	p.age.SetPlaceHolder("Optional")
	p.age.SetText(u.prefs.String("partyAge"))
	p.info = caption("Click a show to put it on the cap. Without a cap it's previewed here.")
	p.preview = newLEDImage()

	// one set of buttons per occasion; the picker shows one set at a time
	sets := container.NewVBox()
	for o := range party.Occasions {
		var anims, banners []fyne.CanvasObject
		for _, pr := range party.For(party.Occasion(o)) {
			b := widget.NewButton(pr.Title, func() { u.showParty(pr) })
			p.buttons = append(p.buttons, b)
			if pr.Banner {
				banners = append(banners, b)
			} else {
				anims = append(anims, b)
			}
		}
		note := "These use the name and age above."
		if party.Occasion(o) == party.NewYear {
			note = "Some of these use the name above."
		}
		sets.Add(container.NewVBox(
			section("Animations"),
			group(container.NewGridWithColumns(3, anims...)),
			section("Scrolling Messages"),
			caption(note),
			group(container.NewGridWithColumns(3, banners...)),
		))
	}
	pick := func(i int) {
		p.occasion = i
		u.prefs.SetInt("partyOccasion", i)
		for k, o := range sets.Objects {
			if k == i {
				o.Show()
			} else {
				o.Hide()
			}
		}
	}
	occasion := widget.NewSelect(party.Occasions, nil)
	occasion.SetSelectedIndex(min(max(u.prefs.Int("partyOccasion"), 0), len(party.Occasions)-1))
	occasion.OnChanged = func(string) { pick(occasion.SelectedIndex()) }
	pick(occasion.SelectedIndex())
	surprise := widget.NewButtonWithIcon("Surprise Me", theme.MediaReplayIcon(), func() {
		shows := party.For(party.Occasion(p.occasion))
		u.showParty(shows[rand.IntN(len(shows))])
	})
	surprise.Importance = widget.HighImportance
	p.buttons = append(p.buttons, surprise)

	return pageView("Party", fmt.Sprintf("%d ready-made shows. One click and it's on the cap.", len(party.Presets)),
		container.NewVBox(
			group(form(
				widget.NewLabel("Occasion:"), container.NewGridWrap(fyne.NewSize(170, occasion.MinSize().Height), occasion),
				widget.NewLabel("Name:"), p.name,
				widget.NewLabel("Age:"), container.NewGridWrap(fyne.NewSize(80, p.age.MinSize().Height), p.age),
			)),
			section("Preview"),
			ledBox(p.preview),
			p.info,
			sets,
		),
		surprise)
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
