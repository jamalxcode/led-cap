package party

import (
	"fmt"
	"math"
	"time"

	"github.com/jamalxcode/led-cap/protocol"
)

// Sequence is a two-minute New Year show tied to the clock: it starts a minute
// before zero, shows the new year exactly at zero, and celebrates for a minute.
type Sequence struct {
	ID, Icon, Title string
	About           string
	lead            func(c *canvas, m moment)
	midnight        func(a *anim)
	after           []clip
}

// Lead and Tail are how long a sequence runs before and after zero.
const (
	Lead = 60 * time.Second
	Tail = 60 * time.Second
)

// Part is a piece of a sequence small enough for the cap to hold.
type Part struct {
	At, Dur time.Duration // when it starts, from zero, and how long it's meant to be seen
	Show    Show
	Timed   bool // has to start to the moment; the others loop, so a second doesn't matter
}

type clip struct {
	at int // seconds after zero
	id string
}

// Sequences are the choices.
var Sequences = []Sequence{
	{"square", "🗽", "Times Square", "A glittering ball drops while the seconds count down. Then 2027, fireworks and confetti.",
		squareLead, squareMidnight, []clip{{10, "nyfireworks"}, {25, "nyconfetti"}, {40, "nyhappy"}}},
	{"goodbye", "🌙", "Goodbye " + oldYear, "2026 loses its lights one by one. Then 2027 flashes on in gold, with lanterns and the first sunrise.",
		goodbyeLead, goodbyeMidnight, []clip{{10, "nygold"}, {25, "nylanterns"}, {42, "nysunrise"}}},
	{"dj", "🎧", "DJ drop", "Music bars climb and the beat gets faster. Then the beat drops on 2027 and everyone dances.",
		djLead, djMidnight, []clip{{10, "nydisco"}, {22, "nydancers"}, {34, "nydj"}, {45, "nyrock"}}},
}

// warmUps play while a sequence waits for its time. None of them gives away the new year.
var warmUps = []string{"nyskyline", "nydisco", "nylanterns", "nydancers", "nyblower",
	"fireworks", "confetti", "stars", "rainbow", "music", "bubbles", "lights", "hearts"}

// WarmUps lists the shows that play until a sequence starts.
func WarmUps() []Preset {
	var out []Preset
	for _, id := range warmUps {
		for _, p := range Presets {
			if p.ID == id {
				out = append(out, p)
			}
		}
	}
	return out
}

// moment is one frame before midnight.
type moment struct {
	sec, sub int     // the number showing, and the frame within that second
	fps      int     // frames in this second
	left     float64 // seconds to zero
	n        int     // frames since the start
}

// Parts builds a sequence for the panel.
func (q Sequence) Parts(p Params) ([]Part, error) {
	var parts []Part
	n := 0
	for _, b := range []struct{ from, to, fps int }{{60, 45, 2}, {45, 30, 2}, {30, 20, 3}, {20, 10, 3}} {
		a := newAnim(p)
		for s := b.from; s > b.to; s-- {
			for k := 0; k < b.fps; k++ {
				c := a.canvas()
				q.lead(c, moment{s, k, b.fps, float64(s) - float64(k)/float64(b.fps), n})
				ms := 1000 / b.fps
				if k == 0 {
					ms = 1000 - ms*(b.fps-1) // whole seconds stay whole
				}
				a.add(c, ms)
				n++
			}
		}
		parts = append(parts, Part{-time.Duration(b.from) * time.Second, time.Duration(b.from-b.to) * time.Second, a.s, true})
	}
	a := newAnim(p)
	q.midnight(a)
	parts = append(parts, Part{-10 * time.Second, 20 * time.Second, a.s, true})
	for i, cl := range q.after {
		end := int(Tail / time.Second)
		if i+1 < len(q.after) {
			end = q.after[i+1].at
		}
		s, err := Build(cl.id, p)
		if err != nil {
			return nil, err
		}
		parts = append(parts, Part{time.Duration(cl.at) * time.Second, time.Duration(end-cl.at) * time.Second, s, false})
	}
	return parts, nil
}

// Preview is a short version for the screen: moments before zero, midnight in
// full, then a taste of each celebration.
func (q Sequence) Preview(p Params) (Show, error) {
	parts, err := q.Parts(p)
	if err != nil {
		return Show{}, err
	}
	out := Show{Mode: protocol.ModeStatic}
	for i, pt := range parts {
		f, d := pt.Show.Preview(p.W)
		limit := 3000
		switch {
		case !pt.Timed && pt.Show.Scrolls():
			limit = math.MaxInt
		case pt.Timed && pt.At == -10*time.Second:
			limit = 14000
		case i == 0:
			limit = 4000
		}
		for t, k := 0, 0; t < limit && (k < len(f) || limit < 4000); k++ {
			out.Frames = append(out.Frames, f[k%len(f)])
			out.Delays = append(out.Delays, d[k%len(f)])
			t += d[k%len(f)]
		}
	}
	return out, nil
}

// From is the rest of a timed part from the first frame that starts at or after
// t; ok is false if none does.
func (pt Part) From(t time.Duration) (rest Part, ok bool) {
	at := pt.At
	for i, d := range pt.Show.Delays {
		if at >= t {
			rest = pt
			rest.At, rest.Dur = at, pt.At+pt.Dur-at
			rest.Show.Frames, rest.Show.Delays = pt.Show.Frames[i:], pt.Show.Delays[i:]
			return rest, true
		}
		at += time.Duration(d) * time.Millisecond
	}
	return Part{}, false
}

// Small keeps one frame per second, for caps that refuse the full part.
func (pt Part) Small() Part {
	s := Show{Mode: pt.Show.Mode}
	t, last := 0, -1
	for i, d := range pt.Show.Delays {
		if sec := t / 1000; sec != last {
			s.Frames, s.Delays, last = append(s.Frames, pt.Show.Frames[i]), append(s.Delays, 0), sec
		}
		s.Delays[len(s.Delays)-1] += d
		t += d
	}
	pt.Show = s
	return pt
}

// Hold makes the last frame stay a little, so a late next part doesn't make the cap start this one again.
func (pt Part) Hold() Show {
	s := pt.Show
	s.Delays = append([]int(nil), s.Delays...)
	s.Delays[len(s.Delays)-1] += 6000
	return s
}

// boxed draws s at x, y with a dark edge, so it reads over anything.
func (c *canvas) boxed(s string, x, y, k int, colour func(x, y int) rgb) {
	m := newCanvas(miniWidth(s, k), 5*k)
	m.miniText(s, 0, 0, k, solid(white))
	for pass := 0; pass < 2; pass++ {
		for j := 0; j < m.h; j++ {
			for i := 0; i < m.w; i++ {
				if m.get(i, j) == black {
					continue
				}
				if pass == 0 {
					c.rect(x+i-1, y+j-1, 3, 3, black)
				} else {
					c.set(x+i, y+j, colour(x+i, y+j))
				}
			}
		}
	}
}

func (c *canvas) boxedMid(s string, k int, colour func(x, y int) rgb) {
	c.boxed(s, (c.w-miniWidth(s, k))/2, (c.h-5*k)/2, k, colour)
}

// lastTen adds the frames for 10…1: one a second, then two a second from 5.
func (a *anim) lastTen(draw func(c *canvas, m moment)) {
	n := 0
	for s := 10; s >= 1; s-- {
		fps := 1
		if s <= 5 {
			fps = 2
		}
		for k := 0; k < fps; k++ {
			c := a.canvas()
			draw(c, moment{s, k, fps, float64(s) - float64(k)/float64(fps), n})
			a.add(c, 1000/fps)
			n++
		}
	}
}

// arrival adds the 10 seconds after zero: a fast opening, then a calmer rest. Both show the year.
func (a *anim) arrival(fast, ms int, draw func(c *canvas, f int, opening bool)) {
	const slow = 10
	rest := 10000 - fast*ms
	for f := 0; f < fast+slow; f++ {
		c := a.canvas()
		draw(c, f, f < fast)
		d := ms
		if f >= fast {
			d = rest / slow
			if f == fast+slow-1 {
				d = rest - d*(slow-1)
			}
		}
		a.add(c, d)
	}
}

func (a *anim) glitter(c *canvas, r *rng, cols []rgb) {
	for i := 0; i < a.p.W*a.p.H/16; i++ {
		c.set(r.n(a.p.W), r.n(a.p.H), dim(cols[r.n(len(cols))], 0.7))
	}
}

// --- Times Square ---

func squareScene(c *canvas, m moment, number func(x, y int) rgb) {
	sc := max(1, c.h/16)
	r := rng(900 + m.n)
	for x := 0; x < c.w; x += sc { // the crowd
		c.rect(x, c.h-sc*(1+r.n(2)), sc, 2*sc, dim(bright[r.n(len(bright))], 0.35))
	}
	s, k := fmt.Sprint(m.sec), 2*sc
	if c.h < 12 {
		k = sc
	}
	x := (c.w - miniWidth(s, k)) / 2
	if c.w >= 28*sc && c.h >= 16 { // room for the ball beside the number
		bx, br := float64(c.w)-5.5*float64(sc), 3.4*float64(sc)
		c.rect(int(bx), 0, max(1, sc), c.h, gray)
		top, bottom := br, float64(c.h)-br
		mirrorBall(c, bx+0.5, top+(bottom-top)*(1-m.left/60), br, m.n, func(i int) rgb { return hue(float64(i) / 9) })
		x = (c.w - 10*sc - miniWidth(s, k)) / 2
	}
	c.boxed(s, x, (c.h-2*sc-5*k)/2, k, number)
}

func squareLead(c *canvas, m moment) {
	col := white
	if m.sec%10 == 0 {
		col = gold
	}
	squareScene(c, m, flat(col))
}

func squareMidnight(a *anim) {
	a.lastTen(func(c *canvas, m moment) {
		col := []rgb{red, orange, yellow, green, cyan, pink, orange, magenta, yellow, green}[10-m.sec] // no dark blue: it's hard to read
		if m.sub == 1 {
			col = white
		}
		squareScene(c, m, flat(col))
	})
	r := rng(77)
	k := fitScale(newYear, a.p.W, a.p.H)
	cx, cy := float64(a.p.W)-5*float64(a.sc), float64(a.p.H)-3*float64(a.sc)
	bits := newPieces(cx, cy, 46, 3.2*float64(a.sc), 31)
	a.arrival(6, 170, func(c *canvas, f int, opening bool) {
		if opening {
			if f == 0 {
				c.rect(0, 0, c.w, c.h, dim(gold, 0.5))
			}
			c.ring(cx, cy, float64((2+f*6)*a.sc), hue(float64(f)/6))
			bits.draw(c, f, a.sc)
			c.boxedMid(newYear, k, flat(white))
			return
		}
		a.glitter(c, &r, bright)
		c.boxedMid(newYear, k, rainbowAt(c.w, -float64(f)/7))
	})
}

// --- Goodbye 2026 ---

// oldLights draws the old year with only the lights that are still on.
func oldLights(c *canvas, m moment, y, k int, fade float64) {
	d := newCanvas(miniWidth(oldYear, k), 5*k)
	d.miniText(oldYear, 0, 0, k, solid(white))
	var dots [][2]int
	for i, p := range d.px {
		if p != black {
			dots = append(dots, [2]int{i % d.w, i / d.w})
		}
	}
	r := rng(5)
	for i := len(dots) - 1; i > 0; i-- {
		j := r.n(i + 1)
		dots[i], dots[j] = dots[j], dots[i]
	}
	// The light at place i goes out when this many seconds are left.
	outAt := func(i int) float64 { return 59 - 58*float64(i)/float64(len(dots)) }
	x0 := (c.w - d.w) / 2
	for i, p := range dots {
		x, py := x0+p[0], y+p[1]
		if out := outAt(i); m.left > out {
			c.set(x, py, dim(rgb{120, 190, 255}, fade*(0.75+0.25*float64((i+m.n)%3)/2)))
		} else if fell := out - m.left; fell < 1.4 { // it drops as a spark
			c.set(x, py+int(fell*8*float64(k)/2)+1, dim(orange, 1-fell/1.6))
		}
	}
}

func goodbyeLead(c *canvas, m moment) {
	sc := max(1, c.h/16)
	s := fmt.Sprint(m.sec)
	if c.h < 12 {
		c.boxedMid(s, sc, flat(gold))
		return
	}
	k := fitScale(oldYear, c.w, c.h-6*sc)
	oldLights(c, m, 0, k, 1)
	c.boxed(s, (c.w-miniWidth(s, sc))/2, c.h-5*sc, sc, flat(gold))
}

func goodbyeMidnight(a *anim) {
	a.lastTen(func(c *canvas, m moment) {
		if m.sec == 1 && m.sub == 1 {
			return // dark for a blink
		}
		k := fitScale(oldYear, c.w, c.h)
		oldLights(c, m, (c.h-5*k)/2, k, 0.45)
		s := fmt.Sprint(m.sec)
		c.boxedMid(s, fitScale(s, c.w, c.h-2*a.sc), flat(gold))
	})
	r := rng(78)
	k := fitScale(newYear, a.p.W, a.p.H)
	warm := []rgb{gold, yellow, white, orange}
	a.arrival(6, 170, func(c *canvas, f int, opening bool) {
		if opening {
			c.rect(0, 0, c.w, c.h, dim(gold, 0.7-0.14*float64(f)))
			c.boxedMid(newYear, k, flat(white))
			return
		}
		a.glitter(c, &r, warm)
		c.boxedMid(newYear, k, func(x, y int) rgb { // a shine moves across
			if (x+y+f*5)%20 < 4 {
				return white
			}
			return gold
		})
	})
}

// --- DJ drop ---

func djBars(c *canvas, n int, level float64) {
	sc := max(1, c.h/16)
	r := rng(300 + n*7)
	r.next()
	for x := 0; x < c.w; x += 3 * sc {
		h := int(float64(c.h) * level * (0.45 + 0.55*float64(r.n(100))/100))
		for y := 0; y < h; y++ {
			col := green
			if y > c.h/2 {
				col = yellow
			}
			if y > c.h*3/4 {
				col = red
			}
			if level > 0.95 {
				col = hue(float64(x)/float64(c.w) + float64(n)/9)
			}
			c.rect(x, c.h-1-y, 2*sc, 1, dim(col, 0.8))
		}
	}
}

func djLead(c *canvas, m moment) {
	level := 0.2 + 0.7*(60-m.left)/50
	if m.sub > 0 {
		level *= 0.75
	}
	djBars(c, m.n, level)
	col := white
	if m.sub > 0 {
		col = cyan
	}
	k := 2 * max(1, c.h/16)
	if c.h < 12 {
		k = 1
	}
	c.boxedMid(fmt.Sprint(m.sec), k, flat(col))
}

func djMidnight(a *anim) {
	a.lastTen(func(c *canvas, m moment) {
		s := fmt.Sprint(m.sec)
		k := fitScale(s, c.w, c.h)
		if m.sub == 0 {
			djBars(c, m.n, 1)
			w := miniWidth(s, k) + 2
			c.rect((c.w-w)/2, 0, w, c.h, black) // no stray lights inside the number
			c.boxedMid(s, k, flat(white))
			return
		}
		djBars(c, m.n, 0.35)
		c.boxedMid(s, max(1, k-1), flat(magenta)) // the pulse
	})
	k := fitScale(newYear, a.p.W, a.p.H)
	a.arrival(6, 170, func(c *canvas, f int, opening bool) {
		if opening {
			if f%2 == 0 {
				c.rect(0, 0, c.w, c.h, dim(hue(float64(f)/6), 0.7))
			}
			c.boxedMid(newYear, k, flat(white))
			return
		}
		djBars(c, f, 1)
		c.boxedMid(newYear, k, flat([]rgb{white, yellow, cyan, pink}[f%4]))
	})
}
