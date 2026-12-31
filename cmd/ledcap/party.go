package main

import (
	"fmt"
	"image"
	"image/color"
	"math/rand/v2"
	"slices"
	"strings"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/render"
)

const favourites = "Favourites"

type partyCard struct {
	name, age *widget.Entry
	search    *widget.Entry
	preview   *ledPlayer
	info      *widget.Label
	tiles     map[string]*showTile
	shown     []party.Preset // what the page lists now
	favs      []string       // show IDs
	occasion  int            // index into party.Occasions; len = favourites
	results   *fyne.Container
	last      *party.Preset
	busy      atomic.Bool
}

// buildPartyCard makes the party page: one click puts a ready-made show on the cap.
func (u *ui) buildPartyCard() fyne.CanvasObject {
	p := &u.party
	p.name = widget.NewEntry()
	p.name.SetPlaceHolder("Optional")
	p.name.SetText(u.prefs.String("partyName"))
	p.age = widget.NewEntry()
	p.age.SetPlaceHolder("Optional")
	p.age.SetText(u.prefs.String("partyAge"))
	p.info = caption("Click a show to put it on the cap. Without a cap it's previewed here.")
	p.preview = newLEDPlayer()
	p.favs = u.prefs.StringList("favourites")

	p.tiles = map[string]*showTile{}
	for _, pr := range party.Presets {
		p.tiles[pr.ID] = newShowTile(pr.Title, slices.Contains(p.favs, pr.ID),
			func() { u.showParty(pr) }, func(on bool) { u.setFavourite(pr.ID, on) })
	}
	go func() { // pictures come in as they're drawn
		for _, pr := range party.Presets {
			s, err := party.Build(pr.ID, party.Params{W: 32, H: 16})
			if err != nil {
				continue
			}
			img := render.LEDPreview(s.Thumb(32), 5)
			fyne.Do(func() { p.tiles[pr.ID].setPicture(img) })
		}
	}()

	p.results = container.NewVBox()
	names := append(slices.Clone(party.Occasions), favourites)
	occasion := widget.NewSelect(names, nil)
	occasion.SetSelectedIndex(min(max(u.prefs.Int("partyOccasion"), 0), len(names)-1))
	p.occasion = occasion.SelectedIndex()
	p.search = widget.NewEntry()
	p.search.SetPlaceHolder("Search all shows")
	p.search.OnChanged = func(string) { u.fillParty() }
	occasion.OnChanged = func(string) {
		p.occasion = occasion.SelectedIndex()
		u.prefs.SetInt("partyOccasion", p.occasion)
		if p.search.Text != "" {
			p.search.SetText("") // fills the page
			return
		}
		u.fillParty()
	}
	u.fillParty()

	surprise := widget.NewButtonWithIcon("Surprise Me", theme.MediaReplayIcon(), func() {
		if len(p.shown) > 0 {
			u.showParty(p.shown[rand.IntN(len(p.shown))])
		}
	})
	surprise.Importance = widget.HighImportance

	return pageView("Party", fmt.Sprintf("%d ready-made shows. One click and it's on the cap.", len(party.Presets)),
		container.NewVBox(
			ledBox(p.preview.img),
			p.info,
			group(form(
				widget.NewLabel("Occasion:"), container.NewBorder(nil, nil, container.NewGridWrap(fyne.NewSize(170, occasion.MinSize().Height), occasion), nil, p.search),
				widget.NewLabel("Name:"), container.NewBorder(nil, nil, nil,
					container.NewHBox(widget.NewLabel("Age:"), container.NewGridWrap(fyne.NewSize(80, p.age.MinSize().Height), p.age)), p.name),
			)),
			p.results,
		),
		surprise)
}

// fillParty lists the shows for the search, the occasion or the favourites.
func (u *ui) fillParty() {
	p := &u.party
	empty := ""
	switch {
	case strings.TrimSpace(p.search.Text) != "":
		p.shown = party.Find(p.search.Text)
		empty = "No show matches “" + p.search.Text + "”."
	case p.occasion >= len(party.Occasions):
		p.shown = nil
		for _, pr := range party.Presets {
			if slices.Contains(p.favs, pr.ID) {
				p.shown = append(p.shown, pr)
			}
		}
		empty = "No favourites yet. Click the star on a show to keep it here."
	default:
		p.shown = party.For(party.Occasion(p.occasion))
	}
	var anims, banners []fyne.CanvasObject
	for _, pr := range p.shown {
		if pr.Banner {
			banners = append(banners, p.tiles[pr.ID])
		} else {
			anims = append(anims, p.tiles[pr.ID])
		}
	}
	p.results.RemoveAll()
	if len(p.shown) == 0 {
		p.results.Add(caption(empty))
	}
	add := func(title string, tiles []fyne.CanvasObject) {
		if len(tiles) > 0 {
			p.results.Add(section(title))
			p.results.Add(container.NewGridWrap(tileSize, tiles...))
		}
	}
	add("Animations", anims)
	add("Scrolling Messages", banners)
}

func (u *ui) setFavourite(id string, on bool) {
	p := &u.party
	p.favs = slices.DeleteFunc(p.favs, func(s string) bool { return s == id })
	if on {
		p.favs = append(p.favs, id)
	}
	u.prefs.SetStringList("favourites", p.favs)
	if p.occasion >= len(party.Occasions) && p.search.Text == "" {
		u.fillParty()
	}
}

func (u *ui) showParty(pr party.Preset) {
	p := &u.party
	h, w, err := u.panel()
	if err != nil {
		p.info.SetText(err.Error())
		return
	}
	show, err := u.buildShow(pr.ID, h, w)
	if err != nil {
		p.info.SetText(err.Error())
		return
	}
	p.last = &pr
	p.preview.play(show.Preview(w))

	c := u.currentCap()
	if c == nil {
		p.info.SetText(pr.Title + ": preview only. Connect the cap to show it.")
		return
	}
	if !p.busy.CompareAndSwap(false, true) {
		p.info.SetText("Still sending the last one…")
		return
	}
	u.stage.Stop()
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
				u.checkAlive()
				return
			}
			p.info.SetText(pr.Title + " is on the cap ✓")
		})
	}()
}

// buildShow builds a show with the name and age from the Party page.
func (u *ui) buildShow(id string, h, w int) (party.Show, error) {
	p := &u.party
	u.prefs.SetString("partyName", p.name.Text)
	u.prefs.SetString("partyAge", p.age.Text)
	return party.Build(id, party.Params{Name: p.name.Text, Age: p.age.Text, W: w, H: h})
}

var tileSize = fyne.NewSize(180, 126)

// showTile is one show in the grid: its picture, its name and a star.
type showTile struct {
	widget.BaseWidget
	img    *canvas.Image
	bg     *canvas.Rectangle
	title  *widget.Label
	star   *widget.Button
	fav    bool
	onTap  func()
	onStar func(bool)
}

var _ desktop.Hoverable = (*showTile)(nil)

func newShowTile(title string, fav bool, onTap func(), onStar func(bool)) *showTile {
	t := &showTile{fav: fav, onTap: onTap, onStar: onStar}
	t.img = canvas.NewImageFromImage(nil)
	t.img.FillMode = canvas.ImageFillContain
	t.bg = canvas.NewRectangle(color.Transparent)
	t.bg.CornerRadius = 8
	t.title = widget.NewLabel(title)
	t.title.Truncation = fyne.TextTruncateEllipsis
	t.star = widget.NewButton("☆", func() {
		t.fav = !t.fav
		t.showStar()
		t.onStar(t.fav)
	})
	t.star.Importance = widget.LowImportance
	t.showStar()
	t.ExtendBaseWidget(t)
	return t
}

func (t *showTile) showStar() {
	if t.fav {
		t.star.SetText("★")
	} else {
		t.star.SetText("☆")
	}
}

func (t *showTile) CreateRenderer() fyne.WidgetRenderer {
	black := canvas.NewRectangle(color.Black)
	black.CornerRadius = 6
	pic := container.NewStack(black, container.NewPadded(t.img))
	body := container.NewBorder(nil, container.NewBorder(nil, nil, nil, t.star, t.title), nil, nil, pic)
	return widget.NewSimpleRenderer(container.NewStack(t.bg, container.New(layout.NewCustomPaddedLayout(5, 0, 5, 5), body)))
}

func (t *showTile) setPicture(img image.Image) {
	t.img.Image = img
	t.img.Refresh()
}

func (t *showTile) Tapped(*fyne.PointEvent)        { t.onTap() }
func (t *showTile) MouseIn(*desktop.MouseEvent)    { t.hover(theme.Color(theme.ColorNameHover)) }
func (t *showTile) MouseMoved(*desktop.MouseEvent) {}
func (t *showTile) MouseOut()                      { t.hover(color.Transparent) }
func (t *showTile) hover(c color.Color)            { t.bg.FillColor = c; t.bg.Refresh() }
