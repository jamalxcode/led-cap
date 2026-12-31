package main

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/stage"
)

// nowBar says what's on the cap, with Stop and Next.
type nowBar struct {
	box   *fyne.Container
	title *widget.Label
	stop  *widget.Button
	next  *widget.Button

	sent string // what was sent last, if it's still on the cap
	show string // its ID if it's one of the shows
	warm string // the last warm-up seen
}

func (u *ui) buildNowBar() fyne.CanvasObject {
	n := &u.now
	n.title = widget.NewLabel("")
	n.title.Truncation = fyne.TextTruncateEllipsis
	n.title.TextStyle.Bold = true
	n.stop = widget.NewButtonWithIcon("Stop", theme.MediaStopIcon(), u.stopNow)
	n.next = widget.NewButtonWithIcon("Next", theme.MediaSkipNextIcon(), u.nextNow)
	n.box = container.NewVBox(widget.NewSeparator(),
		container.NewPadded(container.NewBorder(nil, nil, nil, container.NewHBox(n.next, n.stop), n.title)))
	u.syncNow()
	return n.box
}

// setNow notes what was just sent; "" means the cap is dark.
func (u *ui) setNow(title, show string) {
	u.now.sent, u.now.show = title, show
	u.syncNow()
}

// nowState works out the bar from what the stage does and what was sent last.
func (u *ui) nowState(st stage.State) (title string, stop, next bool) {
	n := &u.now
	on := u.currentCap() != nil
	switch {
	case st.Armed && u.clock.testing:
		return "Test: " + styleName(u.clock.testStyle), true, false
	case st.Playing && !on:
		return "Playlist: waiting for the cap", true, false
	case st.Playing && st.Index < 0:
		return "Playlist: starting…", true, true
	case st.Playing:
		return st.Title, true, true
	case st.Armed && time.Until(st.At) < party.Lead: // nothing may interrupt it now
		return "Countdown: " + styleName(u.prefs.IntWithFallback("clockStyle", 1)), false, false
	case n.sent != "":
		return n.sent, on, on && n.show != "" && len(u.party.shown) > 1
	case st.Armed && st.Warm != "" && on:
		return st.Warm + ", until the countdown", false, false
	}
	return "", false, false
}

func (u *ui) syncNow() {
	n := &u.now
	if n.box == nil {
		return
	}
	st := u.stage.State()
	if st.Warm != n.warm {
		n.warm = st.Warm
		if st.Warm != "" { // it replaced what was sent
			n.sent, n.show = "", ""
		}
	}
	if st.Playing || st.Armed && (u.clock.testing || time.Until(st.At) < party.Lead) {
		n.sent, n.show = "", ""
	}
	title, stop, next := u.nowState(st)
	if title == "" {
		u.reveal(n.box, false)
		return
	}
	n.title.SetText("On the cap now: " + title)
	for b, on := range map[*widget.Button]bool{n.stop: stop, n.next: next} {
		if on {
			b.Show()
		} else {
			b.Hide()
		}
	}
	u.reveal(n.box, true)
}

// reveal shows or hides part of the window and makes room for it: Fyne
// doesn't lay out the parents again by itself.
func (u *ui) reveal(o fyne.CanvasObject, on bool) {
	if o.Visible() == on {
		return
	}
	if on {
		o.Show()
	} else {
		o.Hide()
	}
	if c := u.w.Content(); c != nil {
		c.Refresh()
	}
}

func (u *ui) stopNow() {
	st := u.stage.State()
	switch {
	case st.Armed && u.clock.testing:
		u.toggleClock()
	case st.Playing:
		u.stage.Stop()
	default:
		c := u.currentCap()
		h, w, err := u.panel()
		if c == nil || err != nil {
			return
		}
		u.stage.Stop()
		u.upload("Dark screen", "", u.now.stop, func(prog func(i, n int)) error {
			return party.Blank(w, h).Send(c.Session, w, 128, prog)
		})
	}
}

func (u *ui) nextNow() {
	if u.stage.State().Playing {
		u.stage.Next()
		return
	}
	if pr, ok := u.nextShow(); ok {
		u.sendParty(pr)
	}
}

// nextShow is the one after the current show in the list on the Shows page.
func (u *ui) nextShow() (party.Preset, bool) {
	l := u.party.shown
	if len(l) == 0 {
		return party.Preset{}, false
	}
	for i, pr := range l {
		if pr.ID == u.now.show {
			return l[(i+1)%len(l)], true
		}
	}
	return l[0], true
}
