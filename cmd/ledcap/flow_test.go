//go:build uishots

package main

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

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
	u.party.search.SetText("cake")
	if n := len(u.party.shown); n == 0 || n > 20 {
		t.Fatalf("search found %d", n)
	}
	test.Tap(u.party.tiles["cake"].star)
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

	u.list.items = []playItem{{Party: "cake"}, {Party: "nyball"}}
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
	c.style.SetSelectedIndex(3)
	u.toggleClock()
	at := u.stage.State().At
	if !u.stage.State().Armed || u.prefs.Int("clockStyle") != 3 {
		t.Fatal("not started with the chosen style")
	}
	c.style.SetSelectedIndex(1) // changing your mind keeps the time
	if st := u.stage.State(); !st.Armed || !st.At.Equal(at) || u.prefs.Int("clockStyle") != 1 {
		t.Fatalf("after changing: %+v", st)
	}
	u.toggleClock()
	test.Tap(c.try)
	if left := time.Until(u.stage.State().At); left < 73*time.Second || left > 76*time.Second {
		t.Fatalf("rehearsal reaches zero in %v", left)
	}
	u.toggleClock()
}
