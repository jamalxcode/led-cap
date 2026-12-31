package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/stage"
)

// realClock is the countdown a test put aside, to be set again afterwards.
type realClock struct {
	at    time.Time
	style int
}

type clockPage struct {
	at        *widget.Entry
	then      *widget.Select
	ids       []string
	style     int // 0 is the plain 10…1, then come the sequences
	tiles     []*showTile
	players   []*ledPlayer
	shown     bool
	testing   bool // the countdown that's running is a test
	testStyle int
	zero      time.Time // of the countdown that's running
	real      *realClock
	start     *widget.Button
	big       *widget.Label
	info      *widget.Label
	about     *widget.Label
	gen       int
	running   bool // the clock is ticking on the page
}

const cancelClock, stopTest = "Cancel Countdown", "Stop Test"

func styleName(i int) string {
	if i == 0 {
		return "Just 10…1"
	}
	return party.Sequences[i-1].Title
}

// buildClockPage is the Count 27 page: the New Year countdowns, timed to the
// clock or as a test right away.
func (u *ui) buildClockPage() fyne.CanvasObject {
	p := &u.clock
	p.at = widget.NewEntry()
	p.at.SetText(u.prefs.StringWithFallback("clockAt", "00:00"))
	var names []string
	for _, pr := range party.Presets {
		names = append(names, pr.Title)
		p.ids = append(p.ids, pr.ID)
	}
	p.then = widget.NewSelect(names, nil)
	then := slices.Index(p.ids, u.prefs.String("clockThen"))
	if then < 0 { // not chosen yet, or a show that's gone
		then = slices.Index(p.ids, "nyfireworks")
	}
	p.then.SetSelectedIndex(then)
	n := len(party.Sequences) + 1
	p.style = min(max(u.prefs.IntWithFallback("clockStyle", 1), 0), n-1)
	p.tiles, p.players = make([]*showTile, n), make([]*ledPlayer, n)
	grid := container.NewGridWrap(tileSize)
	for k := 1; k <= n; k++ {
		i := k % n // the plain one comes last
		t := newShowTile(styleName(i), false, func() { u.chooseStyle(i) }, nil)
		t.star.SetText("")
		t.star.SetIcon(theme.MediaPlayIcon())
		t.star.OnTapped = func() { u.testTile(i) }
		p.tiles[i], p.players[i] = t, &ledPlayer{img: t.img, scale: 5, whole: true}
		grid.Add(t)
	}
	p.about = caption("")
	p.big = widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{Bold: true, Monospace: true})
	p.big.SizeName = theme.SizeNameHeadingText
	p.info = caption("Everything is sent ahead of time, so the cap reaches zero on the clock.")
	p.start = widget.NewButtonWithIcon("", theme.HistoryIcon(), u.toggleClock)
	p.start.Importance = widget.HighImportance
	p.at.OnChanged = func(string) { u.clockTexts() }
	more := widget.NewAccordion(widget.NewAccordionItem("More", form(
		widget.NewLabel("Zero at:"), container.NewHBox(sized(p.at), widget.NewButton("Midnight", func() { p.at.SetText("00:00") }), caption("24-hour time, such as 21:30")),
		widget.NewLabel("Then show:"), container.NewHBox(wide(320, p.then)),
	)))
	u.clockTexts()
	return pageView(countTitle, "Choose a countdown to 2027 and click Start. ▶ on a picture tests it on the cap now.",
		container.NewVBox(grid, p.about, p.big, p.info, more), p.start)
}

func parseClock(s string) (h, m int, err error) {
	a, b, ok := strings.Cut(strings.TrimSpace(s), ":")
	h, e1 := strconv.Atoi(a)
	m, e2 := strconv.Atoi(b)
	if !ok || e1 != nil || e2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, fmt.Errorf("write the time like 21:30 or 00:00")
	}
	return h, m, nil
}

func (u *ui) toggleClock() {
	p := &u.clock
	st := u.stage.State()
	if st.Armed {
		if p.testing {
			p.info.SetText("Test stopped.")
		} else {
			p.info.SetText("Countdown cancelled.")
		}
		u.stage.Disarm()
		return
	}
	hh, mm, err := parseClock(p.at.Text)
	if err != nil {
		p.info.SetText(err.Error())
		return
	}
	if u.armClock(stage.NextTime(time.Now(), hh, mm), p.style, false) {
		u.prefs.SetString("clockAt", p.at.Text)
	}
}

// testTile is the button on a countdown's picture: it tests that one, or stops the test.
func (u *ui) testTile(i int) {
	p := &u.clock
	switch {
	case u.stage.State().Armed && p.testing && p.testStyle == i:
		u.toggleClock()
	case u.currentCap() == nil:
		p.info.SetText("Connect the cap first, then test it.")
	default:
		u.startTest(i)
	}
}

// startTest runs a countdown now. One that's already set comes back afterwards.
func (u *ui) startTest(style int) {
	p := &u.clock
	old, was := p.real, p.testStyle
	if st := u.stage.State(); st.Armed && !p.testing {
		p.real = &realClock{st.At, u.prefs.IntWithFallback("clockStyle", 1)}
	}
	p.testStyle = style
	if !u.armClock(time.Now().Add(testTime(style)).Truncate(time.Second), style, true) {
		p.real, p.testStyle = old, was
	}
}

// testTime leaves room to send the show, and for a sequence's whole first minute.
func testTime(style int) time.Duration {
	if style == 0 {
		return 20 * time.Second
	}
	return 75 * time.Second
}

// chooseStyle picks a countdown, and uses it at once if one is waiting.
func (u *ui) chooseStyle(i int) {
	p := &u.clock
	p.style = i
	if p.testing && p.real != nil {
		p.real.style = i // for when the test is over
	}
	u.clockTexts()
	st := u.stage.State()
	if !st.Armed || p.testing {
		return
	}
	if time.Until(st.At) < party.Lead {
		p.info.SetText("It has started, so the new choice is for next time.")
		return
	}
	u.armClock(st.At, i, false)
}

// clockTexts brings the page up to date with the choices made on it.
func (u *ui) clockTexts() {
	p := &u.clock
	for i, t := range p.tiles {
		t.choose(i == p.style)
	}
	about := "Ten seconds, then the show you choose."
	if p.style > 0 {
		about = party.Sequences[p.style-1].About + " It starts a minute before zero and celebrates for a minute."
	}
	armed := u.stage != nil && u.stage.State().Armed
	testing := armed && p.testing
	switch {
	case testing && p.real != nil:
		about = fmt.Sprintf("The test reaches zero in about %d seconds. Your countdown for %s stays set.", int(testTime(p.testStyle).Seconds()), p.real.at.Format("15:04"))
	case testing:
		about = fmt.Sprintf("The test reaches zero in about %d seconds.", int(testTime(p.testStyle).Seconds()))
	case p.style > 0:
		about += " Until then other shows take turns (or your playlist, if it's playing)."
	}
	p.about.SetText(about)
	for i, t := range p.tiles {
		if testing && i == p.testStyle {
			t.star.SetIcon(theme.MediaStopIcon())
		} else {
			t.star.SetIcon(theme.MediaPlayIcon())
		}
	}
	if p.start != nil {
		p.start.SetText(u.clockAction(armed, testing))
	}
	able := func(d fyne.Disableable, on bool) {
		if on {
			d.Enable()
		} else {
			d.Disable()
		}
	}
	able(p.at, !armed)
	able(p.then, !armed)
}

// clockAction names the page's main button.
func (u *ui) clockAction(armed, testing bool) string {
	if testing {
		return stopTest
	}
	if armed {
		return cancelClock
	}
	h, m, err := parseClock(u.clock.at.Text)
	switch {
	case err != nil:
		return "Start Countdown"
	case h == 0 && m == 0:
		return "Start for Midnight"
	}
	return fmt.Sprintf("Start for %02d:%02d", h, m)
}

// clockShown plays the previews only while the page is on screen.
func (u *ui) clockShown(on bool) {
	u.clock.shown = on
	u.previewClock()
}

func (u *ui) previewClock() {
	p := &u.clock
	h, w, err := u.panel()
	if err != nil {
		return
	}
	pp := party.Params{W: w, H: h}
	for i, pl := range p.players {
		if !p.shown {
			pl.play(nil, nil)
			continue
		}
		show := party.ClockCountdown(pp, 10, stage.WordFor(stage.NextTime(time.Now(), 0, 0)), false)
		if i > 0 {
			if show, err = party.Sequences[i-1].Preview(pp); err != nil {
				continue
			}
		}
		pl.play(show.Frames, show.Delays)
	}
}

// armClock starts a countdown and reports whether that worked.
func (u *ui) armClock(at time.Time, style int, test bool) bool {
	p := &u.clock
	id := p.ids[max(p.then.SelectedIndex(), 0)]
	then, err := u.track(playItem{Party: id})
	if err != nil {
		p.info.SetText(err.Error())
		return false
	}
	h, w, _ := u.panel()
	cd := stage.Countdown{At: at, Panel: party.Params{W: w, H: h}, Word: stage.WordFor(at), Then: then}
	if style > 0 {
		if cd, err = stage.Sequence(style-1, at, cd.Panel, then); err != nil {
			p.info.SetText(err.Error())
			return false
		}
	}
	was := p.testing
	p.testing = test
	if err := u.stage.Arm(cd); err != nil {
		p.testing = was
		p.info.SetText(err.Error())
		return false
	}
	if !test {
		p.real = nil
		u.prefs.SetInt("clockStyle", style)
	}
	u.prefs.SetString("clockThen", id)
	return true
}

func (u *ui) clockChanged(st stage.State) {
	p := &u.clock
	defer u.clockTexts()
	if !st.Armed {
		if !p.running {
			return
		}
		p.running = false
		if time.Now().After(p.zero) { // it ended by itself, so the show after it is on the cap
			i := max(p.then.SelectedIndex(), 0)
			u.setNow(p.then.Selected, p.ids[i])
		}
		p.gen++
		p.big.SetText("")
		if st.Note != "" {
			p.info.SetText(st.Note)
		}
		if p.testing {
			p.testing = false
			if back := p.real; back != nil && time.Until(back.at) > 6*time.Second && u.armClock(back.at, back.style, false) {
				p.info.SetText("The test is over. Your countdown for " + back.at.Format("15:04") + " is set again.")
			}
			p.real = nil
		}
		return
	}
	if st.Note != "" {
		p.info.SetText(st.Note)
	} else if st.Warm != "" {
		p.info.SetText("Until it starts: " + st.Warm + " is on the cap.")
	}
	p.zero = st.At
	if p.running {
		return
	}
	p.running = true
	if !p.testing {
		p.info.SetText("Zero is at " + st.At.Format("15:04 on Monday 2 January") + ". Keep LED Cap open and the cap connected.")
	}
	p.gen++
	u.tickClock(p.gen)
}

func (u *ui) tickClock(gen int) {
	p := &u.clock
	st := u.stage.State()
	if gen != p.gen || !st.Armed {
		return
	}
	left := time.Until(st.At)
	if left < party.Lead && !p.testing && !strings.HasPrefix(u.now.title.Text, "On the cap now: Countdown") {
		u.syncNow() // takes Stop away in the last minute
	}
	s := int((max(left, 0) + time.Second - 1) / time.Second)
	if left < -time.Second {
		p.big.SetText("🎉")
	} else {
		what := ""
		if p.testing {
			what = "Test "
		}
		p.big.SetText(what + fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60))
	}
	time.AfterFunc(200*time.Millisecond, func() { fyne.Do(func() { u.tickClock(gen) }) })
}
