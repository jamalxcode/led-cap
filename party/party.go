// Package party has ready-made New Year shows for the cap: animations drawn
// frame by frame, and scrolling banners mixing pixel art with text. Each one is
// built for the panel's size and sent with one tap.
package party

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/session"
)

// Params personalise the shows. Name may be empty.
type Params struct {
	Name string
	W, H int // panel size in LEDs
}

// Show is what gets sent: several frames make an animation; one frame is a
// banner the cap scrolls (Mode left) or shows still.
type Show struct {
	Frames []protocol.Frame444
	Delays []int // ms per frame
	Mode   protocol.Mode
}

// Scrolls reports whether the cap scrolls this show itself.
func (s Show) Scrolls() bool { return len(s.Frames) == 1 && s.Mode != protocol.ModeStatic }

// Send shows it on the cap.
func (s Show) Send(c *session.Session, panelW int, speed byte, progress func(i, n int)) error {
	if s.Scrolls() {
		return c.SendFrame(s.Frames[0], 20, s.Mode, panelW, speed, progress)
	}
	return c.SendPicture(s.Frames, s.Delays, protocol.ModeStatic, speed, progress)
}

// Preview gives frames for an on-screen preview; banners are shown scrolling by.
func (s Show) Preview(panelW int) ([]protocol.Frame444, []int) {
	if !s.Scrolls() {
		return s.Frames, s.Delays
	}
	f := s.Frames[0]
	step := max(1, f.H/16)
	var frames []protocol.Frame444
	add := func(fr protocol.Frame444) { frames = append(frames, fr) }
	switch s.Mode {
	case protocol.ModeRight:
		for x := f.W; x > -panelW; x -= step {
			add(f.Crop(x, panelW))
		}
	case protocol.ModeUp, protocol.ModeDown:
		still := f.Crop((f.W-panelW)/2, panelW)
		for y := -f.H; y < f.H; y += step {
			dy := y
			if s.Mode == protocol.ModeDown {
				dy = -y
			}
			c := newCanvas(panelW, f.H)
			for i, px := range still.Px {
				c.set(i%panelW, i/panelW-dy, px)
			}
			add(c.frame())
		}
	case protocol.ModeLeft:
		for x := -panelW; x < f.W; x += step {
			add(f.Crop(x, panelW))
		}
	default: // the cap's own effect; show the middle of the picture
		add(f.Crop((f.W-panelW)/2, panelW))
	}
	delays := make([]int, len(frames))
	for i := range delays {
		delays[i] = 40
	}
	return frames, delays
}

// Thumb is one picture that stands for the show in a list: its fullest moment.
func (s Show) Thumb(panelW int) protocol.Frame444 {
	if s.Scrolls() {
		return s.Frames[0].Crop(0, panelW)
	}
	best, most := s.Frames[0], 0
	for _, f := range s.Frames {
		lit := map[protocol.RGB]bool{}
		light := 0
		for _, p := range f.Px {
			if m := max(p[0], p[1], p[2]); m > 120 { // fading sparks don't count
				lit[p] = true
				light += int(m)
			}
		}
		score := light/255 + 20*min(len(lit), 8) // colourful beats a plain flash
		if light > 0 && score > most {
			best, most = f, score
		}
	}
	return best
}

// Preset is one button.
type Preset struct {
	ID, Icon, Title string
	Banner          bool // scrolling message rather than an animation
	build           func(p Params) Show
}

// Find lists the shows whose title contains every word of query.
func Find(query string) []Preset {
	var out []Preset
	words := strings.Fields(strings.ToLower(query))
	for _, p := range Presets {
		t := strings.ToLower(p.Title + " " + p.ID)
		ok := true
		for _, w := range words {
			ok = ok && strings.Contains(t, w)
		}
		if ok {
			out = append(out, p)
		}
	}
	return out
}

// Presets are all the shows.
var Presets = slices.Concat(newYearPresets, moreNewYearPresets)

// Build makes the show with the given ID.
func Build(id string, p Params) (Show, error) {
	if p.H < 8 || p.H%8 != 0 || p.W < 8 {
		return Show{}, fmt.Errorf("panel %d×%d: height must be 8, 16, 24… and width at least 8", p.W, p.H)
	}
	p.Name = strings.ToUpper(strings.TrimSpace(p.Name))
	for _, s := range slices.Concat(Presets, fillers) {
		if s.ID == id {
			return s.build(p), nil
		}
	}
	return Show{}, fmt.Errorf("no party show %q", id)
}

// --- animation helpers ---

type anim struct {
	p  Params
	sc int // pixel-art scale: 1 on 16-high panels, 2 on 32-high…
	s  Show
}

func newAnim(p Params) *anim {
	return &anim{p: p, sc: max(1, p.H/16), s: Show{Mode: protocol.ModeStatic}}
}

func (a *anim) canvas() *canvas { return newCanvas(a.p.W, a.p.H) }

func (a *anim) add(c *canvas, ms int) {
	a.s.Frames = append(a.s.Frames, c.frame())
	a.s.Delays = append(a.s.Delays, ms)
}

// sideSparkles twinkles little stars in the margins left and right of a centred picture of width w.
func sideSparkles(c *canvas, w, sc, t int, seed rng) {
	margin := (c.w - w) / 2
	if margin < 3*sc {
		return
	}
	r := seed
	for i := 0; i < 6; i++ {
		x := r.n(max(1, margin-3*sc))
		if i%2 == 1 {
			x = c.w - margin + 1 + x
		}
		y := r.n(max(1, c.h-3*sc))
		switch (t + i*3) % 6 {
		case 0:
			c.draw(sparkleArt, x, y, sc, bright[(i*3)%len(bright)])
		case 1, 5:
			c.block(x+sc, y+sc, sc, dim(white, 0.6))
		}
	}
}

func confettiShow(p Params) Show {
	a := newAnim(p)
	n := min(p.H, 32)
	r := rng(11)
	type bit struct {
		x, y, v int
		c       rgb
	}
	bits := make([]bit, p.W*p.H/10)
	for i := range bits {
		bits[i] = bit{r.n(p.W), r.n(p.H), 1 + r.n(2), bright[r.n(len(bright))]}
	}
	for t := 0; t < n; t++ {
		c := a.canvas()
		for i, b := range bits {
			y := (b.y + t*b.v*p.H/n) % p.H
			x := b.x + []int{0, 1, 1, 0, -1, -1}[(t/2+i)%6]
			c.set(x, y, b.c)
			c.set(x, y-1, dim(b.c, 0.35))
		}
		a.add(c, 80)
	}
	return a.s
}

// burst draws firework number k of a show at its local time lt (launch 0-3, burst 4-11).
func burst(c *canvas, cx, cy, lt, sc int, col rgb) {
	switch {
	case lt < 4:
		y := c.h - 1 - (c.h-1-cy)*lt/4
		c.block(cx, y, sc, dim(white, 0.9))
		c.block(cx, y+sc, sc, dim(orange, 0.5))
	case lt < 12:
		k := lt - 4
		r := float64(k+1) * 1.1 * float64(sc)
		fade := 1 - float64(k)/9
		for i := 0; i < 12; i++ {
			ang := float64(i) * math.Pi / 6
			x := cx + int(math.Round(r*math.Cos(ang)))
			y := cy + int(math.Round(r*math.Sin(ang))) + k*k/12
			c.block(x, y, sc, dim(col, fade))
			if k > 1 {
				x2 := cx + int(math.Round((r-1.2*float64(sc))*math.Cos(ang)))
				y2 := cy + int(math.Round((r-1.2*float64(sc))*math.Sin(ang))) + k*k/12
				c.set(x2, y2, dim(col, fade*0.4))
			}
		}
		if k < 2 {
			c.block(cx, cy, sc, white)
		}
	}
}

// drawHeart fills a mathematical heart of the given size, centred at cx, cy.
func drawHeart(c *canvas, cx, cy, size float64, col rgb) {
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			u := (float64(x) + 0.5 - cx) / size
			v := -(float64(y) + 0.5 - cy) / size
			q := u*u + v*v - 1
			if q*q*q-u*u*v*v*v <= 0 {
				col := col
				if u < -0.45 && u > -0.85 && v > 0.35 && v < 0.75 {
					col = rgb{255, 180, 180}
				}
				c.set(x, y, col)
			}
		}
	}
}
