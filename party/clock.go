package party

import "fmt"

// ClockCountdown counts n…1, one second each, then plays an ending with the
// given word ("2027", "YAY!") for about 9 seconds. It starts exactly n seconds
// before the moment it counts to. short makes a smaller show, for caps that
// refuse the full one.
func ClockCountdown(p Params, n int, word string, short bool) Show {
	a := newAnim(p)
	for i := n; i >= 1; i-- {
		c := a.canvas()
		s := fmt.Sprint(i)
		k := fitScale(s, p.W, p.H-2*a.sc)
		col := hue(float64(n-i) / 12)
		c.centred(s, (p.H-a.sc-5*k)/2, k, flat(col))
		c.rect(0, p.H-a.sc, p.W*i/n, a.sc, dim(col, 0.5)) // time left
		a.add(c, 1000)
	}
	frames := 20
	if short {
		frames = 5
	}
	r := rng(401)
	k := fitScale(word, p.W, p.H)
	y0 := (p.H - 5*k) / 2
	for f := 0; f < frames; f++ {
		c := a.canvas()
		for i := 0; i < p.W*p.H/14; i++ {
			c.set(r.n(p.W), r.n(p.H), dim(bright[r.n(len(bright))], 0.6))
		}
		mw := miniWidth(word, k)
		m := newCanvas(mw, 5*k)
		m.miniText(word, 0, 0, k, solid(white))
		for y := 0; y < m.h; y++ { // a dark edge keeps the word readable
			for x := 0; x < m.w; x++ {
				if m.get(x, y) != black {
					c.rect((p.W-mw)/2+x-1, y0+y-1, 3, 3, black)
				}
			}
		}
		c.centred(word, y0, k, rainbowAt(p.W, -float64(f)/8))
		a.add(c, 9000/frames)
	}
	return a.s
}
