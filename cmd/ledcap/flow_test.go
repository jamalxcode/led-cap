//go:build uishots

package main

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/protocol"
)

func newTestUI(t *testing.T) *ui {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(newMacTheme())
	u := &ui{a: a, w: test.NewWindow(nil), prefs: a.Preferences()}
	u.build()
	u.w.Resize(fyne.NewSize(900, 800))
	return u
}

func TestWordColoursSaveAndRestore(t *testing.T) {
	u := newTestUI(t)
	u.text.SetText("HI YOU")
	u.colorSel.SetSelected("red")
	u.wordSel.SetSelectedIndex(2)
	u.setColor("#FF8800")
	u.saveMessage()
	m := u.saved[0]
	if m.Color != "red" || len(m.Words) != 2 || m.Words[1] != "#FF8800" || m.Effect != "left" {
		t.Fatalf("saved %+v", m)
	}
	u.wordSel.SetSelectedIndex(0)
	u.colorSel.SetSelected("blue")
	u.text.SetText("X")
	u.useMessage(m)
	if u.text.Text != "HI YOU" || u.colorBase != "red" || u.words[1] != "#FF8800" {
		t.Fatalf("restored %q %s %v", u.text.Text, u.colorBase, u.words)
	}
	if n := len(u.modeSel.Options); n != 3 {
		t.Fatalf("%d effects offered for an iLed cap", n)
	}
}

func TestSearchFavouriteDrawAndPlaylist(t *testing.T) {
	u := newTestUI(t)
	u.party.search.SetText("fireworks")
	if n := len(u.party.shown); n == 0 || n > 20 {
		t.Fatalf("search found %d", n)
	}
	test.Tap(u.party.tiles["nyfireworks"].star)
	if len(u.party.favs) != 1 {
		t.Fatal("not a favourite")
	}

	b := u.draw.board
	b.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(5, 5)}})
	b.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(ledPx*9+3, 5)}})
	b.MouseUp(nil)
	lit := 0
	for _, p := range u.draw.ed.Frame().Px {
		if p != (protocol.RGB{}) {
			lit++
		}
	}
	if lit != 10 || u.drawingSaved() {
		t.Fatalf("drag lit %d LEDs", lit)
	}

	u.list.items = []playItem{{Party: "nyfireworks"}, {Party: "nyball"}}
	u.playlistEdited()
	u.togglePlaylist()
	if !u.stage.State().Playing {
		t.Fatal("not playing")
	}
	u.playlistEdited() // editing stops it
	if u.stage.State().Playing {
		t.Fatal("still playing")
	}
	u.clock.at.SetText("25:00")
	u.toggleClock()
	if u.stage.State().Armed {
		t.Fatal("bad time accepted")
	}
	u.clock.at.SetText("00:00")
	u.toggleClock()
	if st := u.stage.State(); !st.Armed || st.At.Before(time.Now()) {
		t.Fatalf("%+v", st)
	}
	u.toggleClock()
	if u.stage.State().Armed {
		t.Fatal("not cancelled")
	}
}

func TestSequenceChoice(t *testing.T) {
	u := newTestUI(t)
	c := &u.clock
	c.at.SetText("00:00")
	test.Tap(c.tiles[3])
	u.toggleClock()
	at := u.stage.State().At
	if !u.stage.State().Armed || u.prefs.Int("clockStyle") != 3 {
		t.Fatal("not started with the chosen style")
	}
	test.Tap(c.tiles[1]) // changing your mind keeps the time
	if st := u.stage.State(); !st.Armed || !st.At.Equal(at) || u.prefs.Int("clockStyle") != 1 {
		t.Fatalf("after changing: %+v", st)
	}
	c.at.SetText("21:30")
	if c.start.Text != cancelClock {
		t.Fatal(c.start.Text)
	}
	c.at.SetText("00:00")
	test.Tap(c.tiles[2].star) // no cap: a test would be pointless
	if c.testing {
		t.Fatal("test started without a cap")
	}
	u.startTest(2)
	u.stageChanged(u.stage.State())
	if left := time.Until(u.stage.State().At); left < 73*time.Second || left > 76*time.Second || !c.testing || c.start.Text != stopTest || c.style != 1 {
		t.Fatalf("test reaches zero in %v, button %q, style %d", left, c.start.Text, c.style)
	}
	if title, stop, next := u.nowState(u.stage.State()); title != "Test: "+styleName(2) || !stop || next || !u.now.box.Visible() {
		t.Fatalf("bar during a test: %q %v %v", title, stop, next)
	}
	test.Tap(c.tiles[3]) // for the countdown that comes back
	test.Tap(u.now.stop)
	u.stageChanged(u.stage.State())
	if st := u.stage.State(); !st.Armed || !st.At.Equal(at) || c.testing || u.prefs.Int("clockStyle") != 3 {
		t.Fatalf("the real countdown didn't come back: %+v", st)
	}
	if u.now.stop.Visible() && u.now.box.Visible() {
		t.Fatal("Stop is offered for the real countdown")
	}
	u.toggleClock()
	u.stageChanged(u.stage.State())
	if u.stage.State().Armed || c.start.Text != "Start for Midnight" {
		t.Fatal("not cancelled")
	}
	c.at.SetText("21:30")
	if c.start.Text != "Start for 21:30" {
		t.Fatal(c.start.Text)
	}
}

func TestShowGroupsAndBar(t *testing.T) {
	u := newTestUI(t)
	p := &u.party
	if len(p.shown) != 6 {
		t.Fatalf("%d best shows", len(p.shown))
	}
	u.setFavourite("nytrain", true)
	u.setFavourite("nytoast", true)
	if len(p.shown) != 7 || p.shown[0].ID != "nytrain" {
		t.Fatalf("with favourites: %d, first %s", len(p.shown), p.shown[0].ID)
	}
	u.pickShows(pickAll)
	if len(p.shown) != len(party.Presets) {
		t.Fatalf("all: %d", len(p.shown))
	}
	u.pickShows(4) // the group with the train
	if p.shown[0].ID != "nytrain" || len(p.shown) != len(party.Groups[2].IDs) {
		t.Fatalf("group: %d, first %s", len(p.shown), p.shown[0].ID)
	}

	u.showPage(showsTitle)
	p.name.SetText("")
	u.showParty(party.Pick([]string{"nyname"}, nil)[0])
	if !p.nameBox.Visible() || u.w.Canvas().Focused() != p.name {
		t.Fatal("didn't ask for the name")
	}
	u.showParty(p.shown[0])
	if p.nameBox.Visible() {
		t.Fatal("name box stays")
	}

	if u.now.box.Visible() {
		t.Fatal("bar without anything on the cap")
	}
	u.setNow(p.shown[1].Title, p.shown[1].ID)
	if n, ok := u.nextShow(); !u.now.box.Visible() || !ok || n.ID != p.shown[2].ID {
		t.Fatal("wrong next show")
	}
	u.setNow("", "")
	if u.now.box.Visible() {
		t.Fatal("bar stays after Stop")
	}

	for _, pg := range u.pages {
		u.showPage(pg.title)
		if u.page != pg.title || (p.quit != nil) != (pg.title == showsTitle) {
			t.Fatalf("%s: page %s", pg.title, u.page)
		}
	}
	u.showPage(drawTitle)
	u.sidebarList.Select(0)
	u.sidebarList.Select(2) // comes back to where it was
	if u.page != drawTitle {
		t.Fatal(u.page)
	}
}

func TestNowBarMakesRoom(t *testing.T) {
	u := newTestUI(t)
	u.setNow("Midnight ball drop", "nyball")
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject
	if bar, msg := pos(u.now.box).Y+u.now.box.Size().Height, pos(u.msg).Y; u.now.box.Size().Height < 20 || bar > msg {
		t.Fatalf("the bar ends at %v, over the status line at %v", bar, msg)
	}
	u.setNow("", "")
	if u.now.box.Visible() {
		t.Fatal("still there")
	}
}
