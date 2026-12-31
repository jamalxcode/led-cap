package party

import (
	"strings"

	"github.com/jamalxcode/led-cap/protocol"
)

// A banner is one wide picture of pixel art and words that the cap scrolls itself.

type piece = protocol.Frame444

type banner struct {
	h, sc int
	parts []piece
}

func newBanner(p Params) *banner { return &banner{h: p.H, sc: max(1, p.H/16)} }

func (b *banner) art(sp sprite, col rgb) *banner {
	c := newCanvas(sp.w()*b.sc, b.h)
	c.draw(sp, 0, (b.h-sp.h()*b.sc)/2, b.sc, col)
	b.parts = append(b.parts, c.frame())
	return b
}

// text adds words; colour gets the x position inside this text.
func (b *banner) text(s string, colour func(x int) rgb) *banner {
	t := bigText(s, b.h, 0)
	c := newCanvas(t.W, b.h)
	c.paste(t, 0, 0, colour)
	b.parts = append(b.parts, c.frame())
	return b
}

// words adds each word in its own colour.
func (b *banner) words(s string, cols ...rgb) *banner {
	for i, w := range strings.Fields(s) {
		b.text(w, solid4(cols[i%len(cols)]))
	}
	return b
}

func solid4(c rgb) func(int) rgb { return func(int) rgb { return c } }

func rainbowX(x int) rgb { return hue(float64(x) / 48) }

func (b *banner) show(decorate func(c *canvas)) Show {
	gap := b.h / 3
	w := gap
	for _, p := range b.parts {
		w += p.W + gap
	}
	c := newCanvas(w+gap, b.h)
	x := gap
	for _, p := range b.parts {
		for y := 0; y < p.H; y++ {
			for i := 0; i < p.W; i++ {
				if px := p.Px[y*p.W+i]; px != black {
					c.set(x+i, y, px)
				}
			}
		}
		x += p.W + gap
	}
	if decorate != nil {
		decorate(c)
	}
	return Show{Frames: []protocol.Frame444{c.frame()}, Delays: []int{0}, Mode: protocol.ModeLeft}
}

// sprinkle scatters dots in the empty space, keeping clear of the drawing.
func sprinkle(c *canvas, every int, cols []rgb, seed rng) {
	r := seed
	for i := 0; i < c.w*c.h/every; i++ {
		x, y := r.n(c.w), r.n(c.h)
		clear := true
		for dy := -1; dy <= 1 && clear; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if c.get(x+dx, y+dy) != black {
					clear = false
					break
				}
			}
		}
		if clear {
			c.set(x, y, cols[r.n(len(cols))])
		}
	}
}
