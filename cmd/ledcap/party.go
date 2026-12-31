package main

import (
	"fmt"
	"image"
	"image/color"
	"math/rand/v2"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
)

type partyCard struct {
	name      *widget.Entry
	nameBox   fyne.CanvasObject
	search    *widget.Entry
	searchBox fyne.CanvasObject
	picks     *fyne.Container // the row of groups
	pick      int             // 0 is Best, 1 is All, then come the groups
	preview   *ledPlayer
	screen    fyne.CanvasObject // the box around preview
	info      *widget.Label
	tiles     map[string]*showTile
	shown     []party.Preset // what the page lists now, in order
	favs      []string       // show IDs
	results   *fyne.Container
	last      *party.Preset
	busy      atomic.Bool
	quit      chan struct{} // stops the moving pictures
	at        int           // their position
}

const pickBest, pickAll = 0, 1

// buildPartyCard makes the New Year Shows page: one click puts a ready-made show on the cap.
func (u *ui) buildPartyCard() fyne.CanvasObject {
	p := &u.party
	p.name = widget.NewEntry()
	p.name.SetPlaceHolder("Type a name and press Return")
	p.name.SetText(u.prefs.String("partyName"))
	p.name.OnSubmitted = func(string) {
		if p.last != nil {
			u.sendParty(*p.last)
		}
	}
	p.nameBox = group(form(widget.NewLabel("Name:"), p.name))
	p.nameBox.Hide()
	p.info = caption("Click a show to put it on the cap. Without a cap it's previewed here.")
	p.preview = newLEDPlayer()
	p.screen = ledBox(p.preview.img)
	p.screen.Hide() // no empty screen before the first show
	p.favs = u.prefs.StringList("favourites")

	p.tiles = map[string]*showTile{}
	for _, pr := range party.Presets {
		p.tiles[pr.ID] = newShowTile(pr.Title, slices.Contains(p.favs, pr.ID),
			func() { u.showParty(pr) }, func(on bool) { u.setFavourite(pr.ID, on) })
	}

	p.results = container.NewVBox()
	p.search = widget.NewEntry()
	p.search.SetPlaceHolder("Search all shows")
	p.search.OnChanged = func(string) { u.fillParty() }
	p.searchBox = p.search
	p.searchBox.Hide()
	find := widget.NewButtonWithIcon("", theme.SearchIcon(), nil)
	find.Importance = widget.LowImportance
	find.OnTapped = func() {
		if p.searchBox.Visible() {
			p.searchBox.Hide()
			p.search.SetText("")
			find.SetIcon(theme.SearchIcon())
			return
		}
		p.searchBox.Show()
		find.SetIcon(theme.CancelIcon())
		u.w.Canvas().Focus(p.search)
	}
	p.picks = container.NewStack()
	u.pickShows(pickBest)

	surprise := widget.NewButtonWithIcon("Surprise Me", theme.MediaReplayIcon(), func() {
		if len(p.shown) > 0 {
			u.sendParty(p.shown[rand.IntN(len(p.shown))])
		}
	})
	surprise.Importance = widget.HighImportance

	return pageView(showsTitle, "One click and it's on the cap.",
		container.NewVBox(
			p.screen,
			p.info,
			p.nameBox,
			container.NewBorder(nil, nil, nil, find, p.picks),
			p.searchBox,
			p.results,
		),
		surprise)
}

// pickShows chooses what the page lists: the best, all, or one group.
func (u *ui) pickShows(i int) {
	p := &u.party
	p.pick = i
	names := []string{"Best", "All"}
	for _, g := range party.Groups {
		names = append(names, g.Name)
	}
	p.picks.Objects = []fyne.CanvasObject{segments(names, i, func(k int) {
		if p.search.Text != "" {
			p.search.SetText("")
		}
		u.pickShows(k)
	})}
	p.picks.Refresh()
	u.fillParty()
}

// fillParty lists the shows for the search or the chosen group. A favourite
// comes first, and only once.
func (u *ui) fillParty() {
	p := &u.party
	p.shown = nil
	p.results.RemoveAll()
	add := func(title string, shows []party.Preset) {
		if len(shows) == 0 {
			return
		}
		var tiles []fyne.CanvasObject
		for _, pr := range shows {
			tiles = append(tiles, p.tiles[pr.ID])
		}
		p.shown = append(p.shown, shows...)
		p.results.Add(section(title))
		p.results.Add(container.NewGridWrap(tileSize, tiles...))
	}
	rest := func(ids []string) []party.Preset {
		return party.Pick(slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return slices.Contains(p.favs, id) }), nil)
	}
	switch q := strings.TrimSpace(p.search.Text); {
	case q != "":
		add("Found", party.Find(q))
		if len(p.shown) == 0 {
			p.results.Add(caption("No show matches “" + q + "”."))
		}
	case p.pick == pickBest:
		add("★ Favourites", party.Pick(p.favs, nil))
		add("Best of", rest(party.Best))
		p.results.Add(container.NewCenter(widget.NewButton(fmt.Sprintf("See All %d", len(party.Presets)), func() { u.pickShows(pickAll) })))
	case p.pick == pickAll:
		add("★ Favourites", party.Pick(p.favs, nil))
		for _, g := range party.Groups {
			add(g.Name, rest(g.IDs))
		}
	default:
		g := party.Groups[p.pick-2]
		add(g.Name, party.Pick(g.IDs, p.favs))
	}
	u.loadClips()
	u.syncNow()
}

// loadClips draws the moving pictures of the listed shows, once each.
func (u *ui) loadClips() {
	var need []string
	for _, pr := range u.party.shown {
		if t := u.party.tiles[pr.ID]; !t.loading {
			t.loading = true
			need = append(need, pr.ID)
		}
	}
	if len(need) == 0 {
		return
	}
	tiles := u.party.tiles
	go func() {
		for _, id := range need {
			s, err := party.Build(id, party.Params{W: 32, H: 16})
			if err != nil {
				continue
			}
			clip, still := s.Clip(32), render.LEDPreview(s.Thumb(32), 5)
			t := tiles[id]
			fyne.Do(func() { t.clip = clip; t.setPicture(still) })
		}
	}()
}

// showsShown moves the pictures only while the page is on screen.
func (u *ui) showsShown(on bool) {
	p := &u.party
	if on == (p.quit != nil) {
		return
	}
	if !on {
		close(p.quit)
		p.quit = nil
		return
	}
	quit := make(chan struct{})
	p.quit = quit
	go func() {
		tick := time.NewTicker(party.ClipDelay * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-quit:
				return
			case <-tick.C:
				fyne.DoAndWait(func() {
					if p.quit == quit {
						u.moveClips()
					}
				})
			}
		}
	}()
}

// moveClips shows the next picture on every tile that isn't scrolled away.
func (u *ui) moveClips() {
	p := &u.party
	p.at++
	d, high := fyne.CurrentApp().Driver(), u.w.Canvas().Size().Height
	for _, pr := range p.shown {
		t := p.tiles[pr.ID]
		if len(t.clip) < 2 {
			continue
		}
		if y := d.AbsolutePositionForObject(t).Y; y > -tileSize.Height && y < high {
			t.setPicture(render.LEDPreview(t.clip[p.at%len(t.clip)], 5))
		}
	}
}

func (u *ui) setFavourite(id string, on bool) {
	p := &u.party
	p.favs = slices.DeleteFunc(p.favs, func(s string) bool { return s == id })
	if on {
		p.favs = append(p.favs, id)
	}
	u.prefs.SetStringList("favourites", p.favs)
	u.fillParty()
}

// showParty is a click on a show. One with a name in it asks for the name first.
func (u *ui) showParty(pr party.Preset) {
	p := &u.party
	if !party.UsesName(pr.ID) || strings.TrimSpace(p.name.Text) != "" {
		u.sendParty(pr)
		return
	}
	if u.previewParty(pr) {
		p.info.SetText("Whose name goes in it? Press Return to show it.")
		u.w.Canvas().Focus(p.name)
	}
}

// previewParty plays a show on the page.
func (u *ui) previewParty(pr party.Preset) bool {
	p := &u.party
	h, w, err := u.panel()
	var show party.Show
	if err == nil {
		show, err = u.buildShow(pr.ID, h, w)
	}
	if err != nil {
		p.info.SetText(err.Error())
		return false
	}
	p.last = &pr
	if party.UsesName(pr.ID) {
		p.nameBox.Show()
	} else {
		p.nameBox.Hide()
	}
	u.reveal(p.screen, true)
	p.preview.play(show.Preview(w))
	return true
}

func (u *ui) sendParty(pr party.Preset) {
	p := &u.party
	if !u.previewParty(pr) {
		return
	}
	h, w, _ := u.panel()
	show, err := u.buildShow(pr.ID, h, w)
	if err != nil {
		p.info.SetText(err.Error())
		return
	}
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
			u.setNow(pr.Title, pr.ID)
		})
	}()
}

// buildShow builds a show with the name from the New Year Shows page.
func (u *ui) buildShow(id string, h, w int) (party.Show, error) {
	p := &u.party
	u.prefs.SetString("partyName", p.name.Text)
	return party.Build(id, party.Params{Name: p.name.Text, W: w, H: h})
}

var tileSize = fyne.NewSize(180, 126)

// showTile is one show in the grid: its picture, its name and a star.
type showTile struct {
	widget.BaseWidget
	img     *canvas.Image
	bg      *canvas.Rectangle
	title   *widget.Label
	star    *widget.Button
	fav     bool
	chosen  bool
	loading bool // its clip is made or on its way
	clip    []protocol.Frame444
	onTap   func()
	onStar  func(bool)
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
func (t *showTile) hover(c color.Color) {
	if t.chosen {
		c = theme.Color(theme.ColorNameSelection)
	}
	t.bg.FillColor = c
	t.bg.Refresh()
}

// choose marks the tile as the one that's selected.
func (t *showTile) choose(on bool) { t.chosen = on; t.hover(color.Transparent) }
