package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/art"
	"github.com/jamalxcode/led-cap/message"
	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/stage"
)

// playItem is one playlist entry: exactly one field is set.
type playItem struct {
	Party   string           `json:"party,omitempty"`   // show ID
	Message *message.Message `json:"message,omitempty"` // a copy, so editing the original changes nothing
	Drawing string           `json:"drawing,omitempty"` // drawing name
}

type listPage struct {
	items    []playItem
	list     *widget.List
	empty    *widget.Label
	box      fyne.CanvasObject
	everySel *widget.Select
	shuffle  *widget.Check
	play     *widget.Button
	next     *widget.Button
	info     *widget.Label
	playing  int // row on the cap, -1 if none
}

var everyNames = []string{"10 seconds", "20 seconds", "30 seconds", "1 minute", "2 minutes", "5 minutes"}
var everySecs = []int{10, 20, 30, 60, 120, 300}

func (u *ui) buildPlaylistPage() fyne.CanvasObject {
	p := &u.list
	p.playing = -1
	json.Unmarshal([]byte(u.prefs.String("playlist")), &p.items)
	p.items = slices.DeleteFunc(p.items, func(it playItem) bool { // shows from before 1.9 that are gone
		return it.Party != "" && !slices.ContainsFunc(party.Presets, func(pr party.Preset) bool { return pr.ID == it.Party })
	})
	p.info = caption("Keep LED Cap open and the cap in range. The Mac stays awake while it plays.")
	p.empty = caption("Nothing here yet. Click Add… to choose shows, saved messages and drawings.")
	p.list = widget.NewList(
		func() int { return len(p.items) },
		func() fyne.CanvasObject {
			b := func(r fyne.Resource) *widget.Button {
				b := widget.NewButtonWithIcon("", r, nil)
				b.Importance = widget.LowImportance
				return b
			}
			l := widget.NewLabel("")
			l.Truncation = fyne.TextTruncateEllipsis
			return container.NewBorder(nil, nil, nil, container.NewHBox(b(theme.MoveUpIcon()), b(theme.MoveDownIcon()), b(theme.DeleteIcon())), l)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			c := o.(*fyne.Container)
			l := c.Objects[0].(*widget.Label)
			l.TextStyle.Bold = i == p.playing
			name := u.itemTitle(p.items[i])
			if i == p.playing {
				name = "▶ " + name
			}
			l.SetText(name)
			bs := c.Objects[1].(*fyne.Container).Objects
			swap := func(a, b int) func() {
				return func() {
					if b >= 0 && b < len(p.items) && a < len(p.items) {
						p.items[a], p.items[b] = p.items[b], p.items[a]
						u.playlistEdited()
					}
				}
			}
			bs[0].(*widget.Button).OnTapped = swap(i, i-1)
			bs[1].(*widget.Button).OnTapped = swap(i, i+1)
			bs[2].(*widget.Button).OnTapped = func() {
				if i < len(p.items) {
					p.items = slices.Delete(p.items, i, i+1)
					u.playlistEdited()
				}
			}
		})
	p.list.OnSelected = func(widget.ListItemID) { p.list.UnselectAll() }
	p.box = group(container.NewGridWrap(fyne.NewSize(540, 300), p.list))

	p.everySel = widget.NewSelect(everyNames, func(string) { u.prefs.SetInt("playEvery", p.everySel.SelectedIndex()) })
	p.everySel.SetSelectedIndex(min(max(u.prefs.IntWithFallback("playEvery", 3), 0), len(everyNames)-1))
	p.shuffle = widget.NewCheck("Shuffle", func(on bool) { u.prefs.SetBool("playShuffle", on) })
	p.shuffle.SetChecked(u.prefs.Bool("playShuffle"))
	p.play = widget.NewButtonWithIcon("Play", theme.MediaPlayIcon(), u.togglePlaylist)
	p.play.Importance = widget.HighImportance
	p.next = widget.NewButtonWithIcon("Next", theme.MediaSkipNextIcon(), func() { u.stage.Next() })
	p.next.Disable()
	add := widget.NewButtonWithIcon("Add…", theme.ContentAddIcon(), u.addToPlaylist)
	u.syncPlaylist()
	return pageView("Playlist", "The cap changes by itself, round and round. Sending something yourself stops it.",
		container.NewVBox(
			group(form(widget.NewLabel("Change every:"), container.NewHBox(p.everySel, p.shuffle))),
			p.empty, p.box, p.info,
		),
		add, p.next, p.play)
}

func (u *ui) syncPlaylist() {
	p := &u.list
	if len(p.items) == 0 {
		p.empty.Show()
		p.box.Hide()
	} else {
		p.empty.Hide()
		p.box.Show()
	}
	p.list.Refresh()
}

// playlistEdited saves the list; a running playlist is stopped, as its rows moved.
func (u *ui) playlistEdited() {
	b, _ := json.Marshal(u.list.items)
	u.prefs.SetString("playlist", string(b))
	if u.stage.State().Playing {
		u.stage.Stop()
		u.list.info.SetText("Stopped because the list changed. Press Play to start it again.")
	}
	u.syncPlaylist()
}

func (u *ui) itemTitle(it playItem) string {
	switch {
	case it.Message != nil:
		return "Message: " + it.Message.Text
	case it.Drawing != "":
		return "Drawing: " + it.Drawing
	}
	for _, pr := range party.Presets {
		if pr.ID == it.Party {
			return pr.Title
		}
	}
	return "(missing show)"
}

// track builds an entry for the panel as it is now.
func (u *ui) track(it playItem) (stage.Track, error) {
	h, w, err := u.panel()
	if err != nil {
		return stage.Track{}, err
	}
	t := stage.Track{Title: u.itemTitle(it), PanelW: w, Speed: byte(u.speed.Value)}
	switch {
	case it.Message != nil:
		t.Show, err = renderMessage(*it.Message, h, w)
	case it.Drawing != "":
		i := slices.IndexFunc(u.draw.saved, func(d art.Drawing) bool { return d.Name == it.Drawing })
		if i < 0 {
			return t, errors.New("the drawing “" + it.Drawing + "” was deleted")
		}
		t.Show = u.draw.saved[i].Show(w, h)
	default:
		t.Show, err = u.buildShow(it.Party, h, w)
	}
	return t, err
}

func (u *ui) togglePlaylist() {
	p := &u.list
	if u.stage.State().Playing {
		u.stage.Stop()
		return
	}
	var tracks []stage.Track
	for _, it := range p.items {
		t, err := u.track(it)
		if err != nil {
			p.info.SetText(u.itemTitle(it) + ": " + err.Error())
			return
		}
		tracks = append(tracks, t)
	}
	if err := u.stage.Play(tracks, time.Duration(everySecs[p.everySel.SelectedIndex()])*time.Second, p.shuffle.Checked); err != nil {
		p.info.SetText("Add something first.")
	}
}

// stageChanged shows what the playlist and countdown are doing.
func (u *ui) stageChanged(st stage.State) {
	p := &u.list
	p.playing = -1
	if st.Playing {
		p.playing = st.Index
		p.play.SetText("Stop")
		p.play.SetIcon(theme.MediaStopIcon())
		p.next.Enable()
		switch {
		case st.Note != "":
			p.info.SetText(st.Note)
		case u.currentCap() == nil:
			p.info.SetText("Waiting for the cap. It starts when the cap is connected.")
		case st.Index >= 0:
			p.info.SetText("On the cap: " + st.Title)
		default:
			p.info.SetText("Starting…")
		}
	} else {
		if p.next.Disabled() == false {
			p.info.SetText("Stopped. The cap keeps the last one.")
		}
		p.play.SetText("Play")
		p.play.SetIcon(theme.MediaPlayIcon())
		p.next.Disable()
	}
	p.list.Refresh()
	u.clockChanged(st)
	u.syncNow()
}

type choice struct {
	title string
	item  playItem
}

func (u *ui) choices(query string) []choice {
	var out []choice
	q := strings.ToLower(strings.TrimSpace(query))
	for _, m := range u.saved {
		out = append(out, choice{"Message: " + m.Text, playItem{Message: &m}})
	}
	for _, d := range u.draw.saved {
		out = append(out, choice{"Drawing: " + d.Name, playItem{Drawing: d.Name}})
	}
	out = slices.DeleteFunc(out, func(c choice) bool { return !strings.Contains(strings.ToLower(c.title), q) })
	shows := party.Find(q)
	slices.SortStableFunc(shows, func(a, b party.Preset) int { // favourites first
		fa, fb := slices.Contains(u.party.favs, a.ID), slices.Contains(u.party.favs, b.ID)
		switch {
		case fa && !fb:
			return -1
		case fb && !fa:
			return 1
		}
		return 0
	})
	for _, pr := range shows {
		t := pr.Title
		if slices.Contains(u.party.favs, pr.ID) {
			t = "★ " + t
		}
		out = append(out, choice{t, playItem{Party: pr.ID}})
	}
	return out
}

// addToPlaylist picks any number of shows, saved messages and drawings.
func (u *ui) addToPlaylist() {
	key := func(it playItem) string { b, _ := json.Marshal(it); return string(b) }
	var picked []playItem
	all := u.choices("")
	var d *dialog.ConfirmDialog
	count := caption("Nothing chosen")
	list := widget.NewList(
		func() int { return len(all) },
		func() fyne.CanvasObject { return widget.NewCheck("Message: Happy New Year to everyone here", nil) },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			c, it := o.(*widget.Check), all[i].item
			c.OnChanged = nil
			c.Text = all[i].title
			c.SetChecked(slices.ContainsFunc(picked, func(x playItem) bool { return key(x) == key(it) }))
			c.Refresh()
			c.OnChanged = func(on bool) {
				picked = slices.DeleteFunc(picked, func(x playItem) bool { return key(x) == key(it) })
				if on {
					picked = append(picked, it)
				}
				count.SetText(fmt.Sprintf("%d chosen", len(picked)))
			}
		})
	search := widget.NewEntry()
	search.SetPlaceHolder("Search")
	search.OnChanged = func(s string) { all = u.choices(s); list.ScrollToTop(); list.Refresh() }
	d = dialog.NewCustomConfirm("Add to Playlist", "Add", "Cancel",
		container.NewBorder(search, count, nil, nil, list), func(ok bool) {
			if ok && len(picked) > 0 {
				u.list.items = append(u.list.items, picked...)
				u.playlistEdited()
			}
		}, u.w)
	d.Resize(fyne.NewSize(480, 520))
	d.Show()
}
