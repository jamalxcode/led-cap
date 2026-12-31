package stage

import (
	"bytes"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jamalxcode/led-cap/party"
)

type sent struct {
	title string
	at    time.Time
	n     int // digits in a countdown
	show  party.Show
}

type fake struct {
	mu     sync.Mutex
	log    []sent
	closed bool
	fail   bool
	need   time.Duration // upload time, 100 ms if zero
	broken int           // timed uploads that fail before one works
}

func (f *fake) add(s sent) { f.mu.Lock(); f.log = append(f.log, s); f.mu.Unlock() }
func (f *fake) got() []sent {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sent(nil), f.log...)
}
func (f *fake) Send(t Track) error {
	if f.fail {
		return errors.New("no")
	}
	f.add(sent{title: t.Title, at: time.Now()})
	return nil
}
func (f *fake) SendTimed(s party.Show, start time.Time) error {
	f.mu.Lock()
	bad := f.broken > 0
	f.broken--
	f.mu.Unlock()
	if bad {
		return errors.New("lost")
	}
	time.Sleep(max(time.Until(start), f.need))
	n := 0
	for _, d := range s.Delays {
		if d == 1000 {
			n++
		}
	}
	f.add(sent{"countdown", time.Now(), n, s})
	return nil
}
func (f *fake) UploadTime(party.Show) time.Duration { return max(f.need, 100*time.Millisecond) }
func (f *fake) CanTime() bool                       { return true }
func (f *fake) Closed() bool                        { f.mu.Lock(); defer f.mu.Unlock(); return f.closed }

func TestPlaylistOrderReconnectAndStop(t *testing.T) {
	s := New(nil)
	if s.Play(nil, time.Second, false) == nil {
		t.Fatal("an empty playlist should be refused")
	}
	tr := []Track{{Title: "a"}, {Title: "b"}}
	s.Play(tr, time.Second, false)
	time.Sleep(300 * time.Millisecond)
	f := &fake{}
	s.SetCap(f) // connecting starts it
	time.Sleep(2500 * time.Millisecond)
	g := f.got()
	if len(g) != 3 || g[0].title != "a" || g[1].title != "b" || g[2].title != "a" {
		t.Fatalf("sent %v", g)
	}
	f.mu.Lock()
	f.closed = true
	f.mu.Unlock()
	time.Sleep(1200 * time.Millisecond)
	f2 := &fake{}
	s.SetCap(f2)
	time.Sleep(300 * time.Millisecond)
	if g := f2.got(); len(g) != 1 || g[0].title != "b" {
		t.Fatalf("after reconnect: %v", g)
	}
	s.Stop()
	time.Sleep(1300 * time.Millisecond)
	if len(f2.got()) != 1 || s.Active() {
		t.Fatal("still playing after Stop")
	}
}

func TestShuffleCoversEverything(t *testing.T) {
	s := &Stage{}
	last := -1
	for round := 0; round < 20; round++ {
		seen := map[int]bool{}
		for i := 0; i < 5; i++ {
			k := s.next(5, true)
			if k == last {
				t.Fatal("same track twice in a row")
			}
			seen[k], last = true, k
		}
		if len(seen) != 5 {
			t.Fatalf("round missed tracks: %v", seen)
		}
	}
}

func TestCountdownReachesZeroOnTime(t *testing.T) {
	s, f := New(nil), &fake{}
	s.SetCap(f)
	at := time.Now().Add(5500 * time.Millisecond)
	if err := s.Arm(Countdown{At: at, Panel: party.Params{W: 32, H: 16}, Word: "2027", Then: Track{Title: "after"}}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Until(at.Add(afterZero + 700*time.Millisecond)))
	g := f.got()
	if len(g) != 2 || g[0].title != "countdown" || g[1].title != "after" {
		t.Fatalf("sent %v", g)
	}
	zero := g[0].at.Add(time.Duration(g[0].n) * time.Second)
	if d := zero.Sub(at); d.Abs() > 60*time.Millisecond || g[0].n < 3 {
		t.Fatalf("zero is off by %v with %d digits", d, g[0].n)
	}
	if s.Active() {
		t.Fatal("still armed")
	}
}

func TestDisarm(t *testing.T) {
	s, f := New(nil), &fake{}
	s.SetCap(f)
	s.Arm(Countdown{At: time.Now().Add(6 * time.Second), Panel: party.Params{W: 32, H: 16}, Word: "GO"})
	s.Disarm()
	time.Sleep(400 * time.Millisecond)
	if s.Active() || len(f.got()) != 0 {
		t.Fatal("cancelled countdown still ran")
	}
}

func TestNextTimeAndWord(t *testing.T) {
	now := time.Date(2026, 12, 31, 21, 15, 0, 0, time.Local)
	m := NextTime(now, 0, 0)
	if m != time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local) || WordFor(m) != "2027" {
		t.Fatalf("midnight is %v %s", m, WordFor(m))
	}
	if e := NextTime(now, 22, 0); e.Day() != 31 || WordFor(e) != "YAY!" {
		t.Fatalf("22:00 is %v", e)
	}
	if e := NextTime(now, 21, 15); e.Day() != 1 {
		t.Fatalf("the current minute means tomorrow, got %v", e)
	}
}

// frameAt is the picture that should be on the cap at t.
func frameAt(cd Countdown, t time.Duration) []byte {
	for _, p := range cd.Parts {
		if !p.Timed || t < p.At || t >= p.At+p.Dur {
			continue
		}
		at := p.At
		for i, d := range p.Show.Delays {
			at += time.Duration(d) * time.Millisecond
			if t < at {
				return flat(p.Show, i)
			}
		}
	}
	return nil
}

func flat(s party.Show, i int) []byte {
	var b []byte
	for _, p := range s.Frames[i].Px {
		b = append(b, p[0], p[1], p[2])
	}
	return b
}

// checkOnTime checks that every timed upload shows the right picture for its moment.
func checkOnTime(t *testing.T, cd Countdown, log []sent) (midnight bool) {
	t.Helper()
	for _, g := range log {
		if g.title != "countdown" {
			continue
		}
		off := g.at.Sub(cd.At)
		at := off.Round(500 * time.Millisecond / 3)
		if (off-at).Abs() > 90*time.Millisecond || !bytes.Equal(flat(g.show, 0), frameAt(cd, off+90*time.Millisecond)) {
			t.Errorf("the upload at %v shows the wrong moment", off)
		}
		if off < 0 && off > -11*time.Second {
			midnight = true
		}
	}
	return
}

func seq(t *testing.T, i int, in time.Duration) Countdown {
	cd, err := Sequence(i, time.Now().Add(in), party.Params{W: 32, H: 16}, Track{Title: "after"})
	if err != nil {
		t.Fatal(err)
	}
	return cd
}

func TestSequenceWarmsUpThenStartsOnTheMinute(t *testing.T) {
	t.Parallel()
	s, f := New(nil), &fake{}
	s.SetCap(f)
	cd := seq(t, 0, 60*time.Second+settle+3500*time.Millisecond)
	cd.Every = time.Second
	s.Arm(cd)
	time.Sleep(time.Until(cd.At.Add(-party.Lead + 700*time.Millisecond)))
	g := f.got()
	if n := len(g); n < 4 || g[n-1].title != "countdown" || g[0].title == g[1].title {
		t.Fatalf("sent %d things", n)
	}
	if off := g[len(g)-1].at.Sub(cd.At) + party.Lead; off.Abs() > 90*time.Millisecond {
		t.Fatalf("started %v off", off)
	}
	s.Disarm()
}

func TestSequenceJoinsLateAndHitsMidnight(t *testing.T) {
	t.Parallel()
	s, f := New(nil), &fake{need: 2 * time.Second, broken: 1} // connects late, and the first upload fails
	cd := seq(t, 1, 27*time.Second)
	s.Arm(cd)
	s.SetCap(f)
	time.Sleep(time.Until(cd.At.Add(12 * time.Second)))
	g := f.got()
	if !checkOnTime(t, cd, g) {
		t.Error("midnight was missed")
	}
	if g[len(g)-1].title == "countdown" || g[len(g)-1].at.Before(cd.At) {
		t.Error("no celebration after midnight")
	}
	s.Disarm()
}

func TestSlowCapStillGetsMidnightOnTime(t *testing.T) {
	t.Parallel()
	s, f := New(nil), &fake{need: 8 * time.Second}
	cd := seq(t, 2, 33*time.Second)
	s.Arm(cd)
	s.SetCap(f)
	time.Sleep(time.Until(cd.At.Add(time.Second)))
	ok := false
	for _, g := range f.got() {
		ok = ok || g.at.Sub(cd.At.Add(-10*time.Second)).Abs() < 90*time.Millisecond
	}
	if !ok || !checkOnTime(t, cd, f.got()) {
		t.Errorf("the last ten seconds came late: %d uploads", len(f.got()))
	}
	s.Disarm()
}

func TestReconnectNearMidnightAndTheEnd(t *testing.T) {
	t.Parallel()
	s := New(nil)
	cd := seq(t, 0, 6*time.Second)
	s.Arm(cd)
	f := &fake{need: time.Second}
	s.SetCap(f)
	time.Sleep(time.Until(cd.At.Add(300 * time.Millisecond)))
	if g := f.got(); len(g) != 1 || !checkOnTime(t, cd, g) {
		t.Error("didn't join the last ten seconds")
	}
	s.Disarm()

	s2, f2 := New(nil), &fake{}
	cd = seq(t, 0, time.Hour)
	cd.At = time.Now().Add(-57 * time.Second)
	s2.mu.Lock()
	s2.cap, s2.cd, s2.seq, s2.st.Armed = f2, cd, newSeq(), true
	s2.mu.Unlock()
	s2.poke()
	time.Sleep(4 * time.Second)
	if g := f2.got(); len(g) != 2 || g[1].title != "after" || s2.Active() {
		t.Errorf("the end sent %d things", len(g))
	}
}
