// Package stage runs what happens on the cap over time: a playlist that
// changes the show every so often, and a countdown that reaches zero at a set
// time of day. The Mac and Android apps share it. While the cap is away it
// waits, and carries on after a reconnect.
package stage

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/session"
)

// Track is one thing to show.
type Track struct {
	Title  string
	Show   party.Show
	PanelW int
	Speed  byte
}

// Countdown is what Arm runs.
type Countdown struct {
	At    time.Time    // when it reaches zero
	Panel party.Params // panel size
	Word  string       // shown at zero, e.g. "2027"
	Then  Track        // stays on the cap afterwards

	// A sequence runs from party.Lead before zero to party.Tail after it, instead
	// of the plain 10…1. Before takes turns until it starts, Every apart, unless a
	// playlist is playing.
	Parts  []party.Part
	Before []Track
	Every  time.Duration
}

// State is what the apps show.
type State struct {
	Playing bool
	Index   int // the track on the cap, -1 before the first
	Title   string
	Armed   bool
	At      time.Time
	Warm    string // the show filling the time until a sequence starts
	Note    string // the last thing that happened
}

const (
	digits    = 10
	quiet     = 45 * time.Second // the playlist holds still this long before a countdown
	afterZero = 4 * time.Second  // how long the ending plays before the next show is sent
	forget    = time.Hour        // a countdown missed by this much is dropped
	settle    = 12 * time.Second // nothing else is sent this long before a sequence starts
	yours     = 2 * time.Minute  // how long something you send stays before the warm-up goes on
)

// Cap is the part of a session the stage uses.
type Cap interface {
	Send(t Track) error
	SendTimed(s party.Show, start time.Time) error
	UploadTime(s party.Show) time.Duration
	CanTime() bool // false for caps that can't play animations
	Closed() bool
}

// Stage plays tracks on whichever cap is connected.
type Stage struct {
	onChange func(State)
	mu       sync.Mutex
	cap      Cap
	tracks   []Track
	every    time.Duration
	shuffle  bool
	order    []int
	pos      int // next place in order
	due      time.Time
	st       State
	cd       Countdown
	started  bool // the countdown is on the cap (or its moment was missed)
	seq      seqState
	gen      int // changes whenever Play, Stop, Arm or Disarm is called
	wake     chan struct{}
}

// seqState is how far a sequence has got.
type seqState struct {
	to     time.Duration // the cap has everything up to here, counted from zero
	small  bool          // the cap refused a full-size part
	need   map[int]time.Duration
	failed int // failures in a row
}

func newSeq() seqState { return seqState{to: -party.Lead, need: map[int]time.Duration{}} }

// New starts a stage. onChange is called from the stage's own goroutine or the caller's.
func New(onChange func(State)) *Stage {
	s := &Stage{onChange: onChange, wake: make(chan struct{}, 1)}
	s.st.Index = -1
	go s.loop()
	return s
}

// SetCap gives the stage a connected cap, or nil when it's gone.
func (s *Stage) SetCap(c Cap) {
	s.mu.Lock()
	s.cap = c
	if c != nil {
		s.seq = newSeq() // it may have been switched off and on: send the current part again
	}
	s.mu.Unlock()
	s.poke()
}

// Play starts the playlist: a new track every so often, round and round.
func (s *Stage) Play(tracks []Track, every time.Duration, shuffle bool) error {
	if len(tracks) == 0 {
		return errors.New("the playlist is empty")
	}
	s.mu.Lock()
	s.gen++
	s.tracks, s.every, s.shuffle = tracks, max(every, time.Second), shuffle
	s.order, s.pos, s.due = nil, 0, time.Time{}
	s.st.Playing, s.st.Index, s.st.Title, s.st.Note, s.st.Warm = true, -1, "", "", ""
	s.mu.Unlock()
	s.changed()
	s.poke()
	return nil
}

// Stop ends the playlist; the cap keeps what it's showing.
func (s *Stage) Stop() {
	s.mu.Lock()
	was := s.st.Playing
	s.gen++
	s.st.Playing, s.st.Index = false, -1
	s.order, s.pos, s.due = nil, 0, time.Now().Add(yours)
	s.mu.Unlock()
	if was {
		s.changed()
	}
}

// Next skips to the next track now.
func (s *Stage) Next() {
	s.mu.Lock()
	s.due = time.Time{}
	s.mu.Unlock()
	s.poke()
}

// Arm sets the countdown.
func (s *Stage) Arm(c Countdown) error {
	if time.Until(c.At) < 5*time.Second {
		return errors.New("choose a time at least a few seconds from now")
	}
	s.mu.Lock()
	s.gen++
	s.cd, s.started, s.seq = c, false, newSeq()
	s.st.Armed, s.st.At, s.st.Note, s.st.Warm = true, c.At, "", ""
	if !s.st.Playing {
		s.order, s.pos, s.due = nil, 0, time.Time{}
	}
	s.mu.Unlock()
	s.changed()
	s.poke()
	return nil
}

// Disarm cancels the countdown.
func (s *Stage) Disarm() {
	s.mu.Lock()
	s.gen++
	s.st.Armed, s.st.Warm = false, ""
	s.mu.Unlock()
	s.changed()
}

// State is the current state.
func (s *Stage) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.st
}

// Active reports whether anything is playing or waiting.
func (s *Stage) Active() bool { st := s.State(); return st.Playing || st.Armed }

func (s *Stage) changed() {
	if s.onChange != nil {
		s.onChange(s.State())
	}
}

func (s *Stage) poke() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Stage) loop() {
	for {
		s.mu.Lock()
		active := s.st.Playing || s.st.Armed
		s.mu.Unlock()
		if !active {
			<-s.wake
		} else {
			// Short steps, so a changed clock or a computer waking up is noticed.
			select {
			case <-s.wake:
			case <-time.After(200 * time.Millisecond):
			}
		}
		s.step()
	}
}

// step does at most one thing.
func (s *Stage) step() {
	s.mu.Lock()
	c, cd, gen := s.cap, s.cd, s.gen
	if c != nil && c.Closed() {
		c = nil
	}
	armed, started := s.st.Armed, s.started
	s.mu.Unlock()

	if armed {
		left := time.Until(cd.At)
		if left < -forget {
			s.finish(gen, "The countdown was missed: no cap was connected.")
			return
		}
		if len(cd.Parts) > 0 && c != nil && c.CanTime() {
			if left < party.Lead+settle && left > -party.Tail {
				s.sequence(c, cd, gen)
				return
			}
			if left <= -party.Tail {
				if err := c.Send(cd.Then); err != nil {
					s.failed(gen, cd.Then.Title, err)
					return
				}
				s.finish(gen, "Happy New Year! "+cd.Then.Title+" is on the cap.")
				return
			}
		} else if c != nil {
			if !started && c.CanTime() && left > 0 {
				if s.countdown(c, cd, gen) {
					return
				}
			}
			if left <= -afterZero || (left <= 0 && !started) {
				err := c.Send(cd.Then)
				if err != nil {
					s.failed(gen, cd.Then.Title, err)
					return
				}
				s.finish(gen, cd.Then.Title+" is on the cap")
				return
			}
		}
		if left < quiet {
			return // leave the cap alone around zero
		}
	}

	s.mu.Lock()
	tracks, every, warm := s.tracks, s.every, false
	if !s.st.Playing && s.st.Armed && len(cd.Before) > 0 {
		tracks, every, warm = cd.Before, max(cd.Every, time.Second), true
	}
	if !(s.st.Playing || warm) || c == nil || time.Now().Before(s.due) || gen != s.gen {
		s.mu.Unlock()
		return
	}
	i := s.next(len(tracks), s.shuffle || warm)
	t := tracks[i]
	s.mu.Unlock()
	if err := c.Send(t); err != nil {
		s.failed(gen, t.Title, err)
		return
	}
	s.mu.Lock()
	if gen == s.gen {
		s.due = time.Now().Add(every)
		s.st.Note = ""
		if warm {
			s.st.Warm = t.Title
		} else {
			s.st.Index, s.st.Title = i, t.Title
		}
	}
	s.mu.Unlock()
	s.changed()
}

// next picks the next of n tracks. Caller holds s.mu.
func (s *Stage) next(n int, shuffle bool) int {
	if s.pos >= len(s.order) {
		last := -1
		if len(s.order) > 0 {
			last = s.order[len(s.order)-1]
		}
		s.order = make([]int, n)
		for i := range s.order {
			s.order[i] = i
		}
		if shuffle {
			rand.Shuffle(n, func(i, j int) { s.order[i], s.order[j] = s.order[j], s.order[i] })
			if n > 1 && s.order[0] == last { // not the same one twice in a row
				s.order[0], s.order[n-1] = s.order[n-1], s.order[0]
			}
		}
		s.pos = 0
	}
	i := s.order[s.pos]
	s.pos++
	return i
}

func (s *Stage) failed(gen int, title string, err error) {
	s.mu.Lock()
	if gen == s.gen {
		s.due = time.Now().Add(5 * time.Second)
		s.st.Note = fmt.Sprintf("%s: %v", title, err)
	}
	s.mu.Unlock()
	s.changed()
	time.Sleep(time.Second) // don't hammer a cap that is in trouble
}

// finish ends the countdown and lets the show after it stay for a full turn.
func (s *Stage) finish(gen int, note string) {
	s.mu.Lock()
	if gen == s.gen {
		s.st.Armed, s.st.Warm = false, ""
		s.st.Note = note
		s.due = time.Now().Add(max(s.every, 30*time.Second))
	}
	s.mu.Unlock()
	s.changed()
}

// countdown sends the digits when it's nearly time. It reports whether it did anything.
func (s *Stage) countdown(c Cap, cd Countdown, gen int) bool {
	if time.Until(cd.At) > (digits+20)*time.Second {
		return false
	}
	for _, short := range []bool{false, true} {
		show := party.ClockCountdown(cd.Panel, digits, cd.Word, short)
		need := c.UploadTime(show)*5/4 + 700*time.Millisecond
		if time.Until(cd.At) > digits*time.Second+need {
			return false
		}
		n := min(digits, int((time.Until(cd.At)-need)/time.Second))
		if n < 1 {
			return false // too late to count; the next show comes at zero
		}
		if n < digits {
			show = party.ClockCountdown(cd.Panel, n, cd.Word, short)
		}
		s.mu.Lock()
		if gen != s.gen {
			s.mu.Unlock()
			return true
		}
		s.st.Note = "Counting down"
		s.mu.Unlock()
		s.changed()
		err := c.SendTimed(show, cd.At.Add(-time.Duration(n)*time.Second))
		if session.Rejected(err) {
			continue
		}
		if err != nil {
			s.failed(gen, "Countdown", err)
			return true
		}
		break
	}
	s.mu.Lock()
	if gen == s.gen {
		s.started = true
	}
	s.mu.Unlock()
	return true
}

// sequence sends the next part of a sequence when its time comes. If the cap was
// away it joins in at the right second. It sends at most one part.
func (s *Stage) sequence(c Cap, cd Countdown, gen int) {
	s.mu.Lock()
	q := s.seq
	s.mu.Unlock()
	now := -time.Until(cd.At)
	need := func(i int) time.Duration {
		if n, ok := q.need[i]; ok {
			return n
		}
		n := c.UploadTime(sized(cd.Parts[i], q.small).Hold())*5/4 + 700*time.Millisecond
		q.need[i] = n
		return n
	}
	for i, p := range cd.Parts {
		end := p.At + p.Dur
		if end <= q.to || end <= now {
			continue
		}
		if !p.Timed {
			if now < max(p.At-need(i), time.Second) {
				return
			}
			s.note(gen, "Celebrating")
			s.sentPart(gen, end, "The celebration", c.Send(Track{Show: p.Show, PanelW: cd.Panel.W, Speed: cd.Then.Speed}))
			return
		}
		p = sized(p, q.small)
		start := max(p.At, q.to)
		if start-need(i) > now {
			return // not yet
		}
		if start-now < need(i)-450*time.Millisecond { // too late for all of it
			start = now + need(i)
		}
		rest, ok := p.From(start)
		if !ok || rest.Dur < time.Second {
			continue
		}
		// Midnight matters most: leave this part out if it would make that late.
		if z := midnight(cd.Parts); i < z && rest.At+need(z) > cd.Parts[z].At {
			continue
		}
		if now < 0 {
			s.note(gen, "Counting down")
		}
		err := c.SendTimed(rest.Hold(), cd.At.Add(rest.At))
		if session.Rejected(err) && !q.small {
			s.mu.Lock()
			if gen == s.gen {
				s.seq.small, s.seq.need = true, map[int]time.Duration{}
			}
			s.mu.Unlock()
			return
		}
		s.sentPart(gen, end, "The sequence", err)
		return
	}
}

func sized(p party.Part, small bool) party.Part {
	if small && p.Timed {
		return p.Small()
	}
	return p
}

// midnight is the part that contains zero.
func midnight(parts []party.Part) int {
	for i, p := range parts {
		if p.At <= 0 && p.At+p.Dur > 0 {
			return i
		}
	}
	return -1
}

func (s *Stage) note(gen int, text string) {
	s.mu.Lock()
	same := gen != s.gen || (s.st.Note == text && s.st.Warm == "")
	if !same {
		s.st.Note, s.st.Warm = text, ""
	}
	s.mu.Unlock()
	if !same {
		s.changed()
	}
}

// sentPart notes that the cap has everything up to end, or that sending failed.
// After three failures the part is skipped, so one bad part can't stop the rest.
func (s *Stage) sentPart(gen int, end time.Duration, what string, err error) {
	s.mu.Lock()
	if gen == s.gen {
		if err != nil {
			s.seq.failed++
		}
		if err == nil || s.seq.failed >= 3 {
			s.seq.to, s.seq.failed = end, 0
		}
		s.seq.need = map[int]time.Duration{} // the upload speed is better known now
	}
	s.mu.Unlock()
	if err != nil {
		s.failed(gen, what, err)
	}
}

// NextTime is the next moment the clock shows hour:minute.
func NextTime(now time.Time, hour, minute int) time.Time {
	t := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
	if !t.After(now) {
		t = time.Date(now.Year(), now.Month(), now.Day()+1, hour, minute, 0, 0, now.Location())
	}
	return t
}

// WordFor is what a countdown shows at zero: the year at New Year, otherwise YAY!
func WordFor(t time.Time) string {
	if t.Month() == time.January && t.Day() == 1 && t.Hour() == 0 && t.Minute() == 0 {
		return fmt.Sprint(t.Year())
	}
	return "YAY!"
}

// sessionCap drives a real session.
type sessionCap struct{ s *session.Session }

// ForSession wraps a connected cap's session.
func ForSession(s *session.Session) Cap { return sessionCap{s} }

func (c sessionCap) Send(t Track) error { return t.Show.Send(c.s, t.PanelW, t.Speed, nil) }
func (c sessionCap) SendTimed(s party.Show, start time.Time) error {
	return c.s.SendTimed(s.Frames, s.Delays, start, nil)
}
func (c sessionCap) UploadTime(s party.Show) time.Duration { return c.s.UploadTime(s.Frames, s.Delays) }
func (c sessionCap) CanTime() bool                         { return c.s.Dialect() == session.DialectILed }
func (c sessionCap) Closed() bool                          { return c.s.Closed() }

// Sequence makes the countdown for party.Sequences[i] reaching zero at the given time.
func Sequence(i int, at time.Time, p party.Params, then Track) (Countdown, error) {
	cd := Countdown{At: at, Panel: p, Word: WordFor(at), Then: then, Every: 30 * time.Second}
	if i < 0 || i >= len(party.Sequences) {
		return cd, errors.New("no such sequence")
	}
	parts, err := party.Sequences[i].Parts(p)
	if err != nil {
		return cd, err
	}
	cd.Parts = parts
	for _, pr := range party.WarmUps() {
		s, err := party.Build(pr.ID, p)
		if err != nil {
			return cd, err
		}
		cd.Before = append(cd.Before, Track{Title: pr.Title, Show: s, PanelW: p.W, Speed: then.Speed})
	}
	return cd, nil
}
