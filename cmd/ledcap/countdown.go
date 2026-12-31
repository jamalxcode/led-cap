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

type clockPage struct {
	at    *widget.Entry
	then  *widget.Select
	ids   []string
	style *widget.Select
	show  *ledPlayer
	try   *widget.Button
	start *widget.Button
	big   *widget.Label
	info  *widget.Label
	about *widget.Label
	gen   int
}

// buildClockPage is a countdown that reaches zero at a time of day.
func (u *ui) buildClockPage() fyne.CanvasObject {
	p := &u.clock
	p.at = widget.NewEntry()
	p.at.SetText(u.prefs.StringWithFallback("clockAt", "00:00"))
	var names []string
	for o := len(party.Occasions) - 1; o >= 0; o-- {
		for _, pr := range party.For(party.Occasion(o)) {
			names = append(names, pr.Title+"  ·  "+party.Occasions[o])
			p.ids = append(p.ids, pr.ID)
		}
	}
	p.then = widget.NewSelect(names, nil)
	p.then.SetSelectedIndex(max(slices.Index(p.ids, u.prefs.StringWithFallback("clockThen", "nyfireworks")), 0))
	styles := []string{"Just 10…1"}
	for _, q := range party.Sequences {
		styles = append(styles, q.Title+"  ·  2 minutes")
	}
	p.show = newLEDPlayer()
	p.show.whole = true
	p.style = widget.NewSelect(styles, nil)
	p.style.SetSelectedIndex(min(max(u.prefs.IntWithFallback("clockStyle", 1), 0), len(styles)-1))
	p.style.OnChanged = func(string) { u.styleChosen() }
	p.about = caption("")
	p.try = widget.NewButtonWithIcon("Try It Now", theme.MediaPlayIcon(), func() { u.armClock(tryTime()) })
	p.big = widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{Bold: true, Monospace: true})
	p.big.SizeName = theme.SizeNameHeadingText
	p.info = caption("Everything is sent ahead of time, so the cap reaches zero on the clock. Try It Now runs the whole thing, reaching zero in 75 seconds.")
	p.start = widget.NewButtonWithIcon("Start Countdown", theme.HistoryIcon(), u.toggleClock)
	p.start.Importance = widget.HighImportance
	u.previewStyle()
	return pageView("Countdown", "Counts down on the cap, timed to this Mac's clock.",
		container.NewVBox(
			container.NewCenter(p.show.img),
			group(form(
				widget.NewLabel("Style:"), container.NewHBox(wide(320, p.style)),
				widget.NewLabel(""), p.about,
				widget.NewLabel("Zero at:"), container.NewHBox(sized(p.at), widget.NewButton("Midnight", func() { p.at.SetText("00:00") }), caption("24-hour time, such as 21:30")),
				widget.NewLabel("Then show:"), container.NewHBox(wide(320, p.then)),
			)),
			p.big, p.info,
		), p.try, p.start)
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
	if u.stage.State().Armed {
		u.stage.Disarm()
		p.info.SetText("Countdown cancelled.")
		return
	}
	hh, mm, err := parseClock(p.at.Text)
	if err != nil {
		p.info.SetText(err.Error())
		return
	}
	if u.armClock(stage.NextTime(time.Now(), hh, mm)) {
		u.prefs.SetString("clockAt", p.at.Text)
	}
}

// tryTime leaves room for a sequence's whole first minute.
func tryTime() time.Time { return time.Now().Add(75 * time.Second).Truncate(time.Second) }

// styleChosen previews the style, and uses it at once if a countdown is waiting.
func (u *ui) styleChosen() {
	u.previewStyle()
	if st := u.stage.State(); st.Armed {
		if time.Until(st.At) < party.Lead {
			u.clock.info.SetText("It has started, so the new style is for next time.")
			return
		}
		u.armClock(st.At)
	}
}

func (u *ui) previewStyle() {
	p := &u.clock
	h, w, err := u.panel()
	if err != nil {
		return
	}
	pp := party.Params{W: w, H: h}
	show, about := party.ClockCountdown(pp, 10, stage.WordFor(stage.NextTime(time.Now(), 0, 0)), false), "Ten seconds, then the show you choose."
	if i := p.style.SelectedIndex(); i > 0 {
		q := party.Sequences[i-1]
		if show, err = q.Preview(pp); err != nil {
			return
		}
		about = q.About + " It starts a minute before zero and celebrates for a minute. Until then other party shows take turns (or your playlist, if it's playing)."
	}
	p.about.SetText(about)
	p.show.play(show.Frames, show.Delays)
}

// armClock starts the chosen countdown and reports whether that worked.
func (u *ui) armClock(at time.Time) bool {
	p := &u.clock
	id := p.ids[max(p.then.SelectedIndex(), 0)]
	then, err := u.track(playItem{Party: id})
	if err != nil {
		p.info.SetText(err.Error())
		return false
	}
	h, w, _ := u.panel()
	cd := stage.Countdown{At: at, Panel: party.Params{W: w, H: h}, Word: stage.WordFor(at), Then: then}
	style := p.style.SelectedIndex()
	if style > 0 {
		if cd, err = stage.Sequence(style-1, at, cd.Panel, then); err != nil {
			p.info.SetText(err.Error())
			return false
		}
	}
	if err := u.stage.Arm(cd); err != nil {
		p.info.SetText(err.Error())
		return false
	}
	u.prefs.SetInt("clockStyle", style)
	u.prefs.SetString("clockThen", id)
	return true
}

func (u *ui) clockChanged(st stage.State) {
	p := &u.clock
	if !st.Armed {
		if p.start.Text != "Start Countdown" {
			p.gen++
			p.big.SetText("")
			if st.Note != "" {
				p.info.SetText(st.Note)
			}
			p.start.SetText("Start Countdown")
			p.at.Enable()
			p.then.Enable()
			p.try.Enable()
		}
		return
	}
	if st.Note != "" {
		p.info.SetText(st.Note)
	} else if st.Warm != "" {
		p.info.SetText("Until it starts: " + st.Warm + " is on the cap.")
	}
	if p.start.Text == "Cancel Countdown" {
		return
	}
	p.start.SetText("Cancel Countdown")
	p.at.Disable()
	p.then.Disable()
	p.try.Disable()
	p.info.SetText("Zero is at " + st.At.Format("15:04 on Monday 2 January") + ". Keep LED Cap open and the cap connected.")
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
	s := int((max(left, 0) + time.Second - 1) / time.Second)
	if left < -time.Second {
		p.big.SetText("🎉")
	} else {
		p.big.SetText(fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60))
	}
	time.AfterFunc(200*time.Millisecond, func() { fyne.Do(func() { u.tickClock(gen) }) })
}
