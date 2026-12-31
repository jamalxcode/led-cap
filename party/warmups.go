package party

import "math"

// Shows that only play while a sequence waits for its time. They say nothing about the year.
var fillers = []Preset{
	{"fireworks", "🎆", "Fireworks", false, fireworksShow},
	{"confetti", "🎊", "Confetti", false, confettiShow},
	{"stars", "🌟", "Starry night", false, starsShow},
	{"rainbow", "🌈", "Rainbow waves", false, rainbowShow},
	{"music", "🎵", "Dance bars", false, musicShow},
	{"bubbles", "🫧", "Bubbles", false, bubblesShow},
	{"lights", "💡", "Party lights", false, lightsShow},
	{"hearts", "💕", "Raining hearts", false, heartRainShow},
}

func fireworksShow(p Params) Show {
	a := newAnim(p)
	fireworksFrames(a, 24, 90)
	return a.s
}

func fireworksFrames(a *anim, n, ms int) {
	p := a.p
	spots := []struct {
		x, y  int
		start int
		c     rgb
	}{
		{p.W / 4, p.H / 3, 0, red},
		{p.W * 3 / 4, p.H * 2 / 5, 8, cyan},
		{p.W / 2, p.H / 4, 16, yellow},
		{p.W / 8, p.H / 2, 12, magenta},
		{p.W * 7 / 8, p.H / 4, 4, green},
	}
	count := 3
	if p.W >= 64 {
		count = 5
	}
	for t := 0; t < n; t++ {
		c := a.canvas()
		for _, s := range spots[:count] {
			burst(c, s.x, s.y, (t-s.start+24)%24, a.sc, s.c)
		}
		a.add(c, ms)
	}
}

func starsShow(p Params) Show {
	a := newAnim(p)
	r := rng(17)
	type star struct {
		x, y, ph int
		c        rgb
	}
	stars := make([]star, max(8, p.W*p.H/28))
	tints := []rgb{white, white, yellow, cyan}
	for i := range stars {
		stars[i] = star{r.n(p.W), r.n(p.H), r.n(8), tints[r.n(len(tints))]}
	}
	glow := []float64{0.15, 0.3, 0.6, 1, 0.6, 0.3, 0.15, 0.15}
	for f := 0; f < 16; f++ {
		c := a.canvas()
		for _, s := range stars {
			c.set(s.x, s.y, dim(s.c, glow[(f+s.ph)%8]))
		}
		if (f/4)%2 == 0 {
			c.draw(starArt, p.W/5, p.H/6, a.sc, yellow)
		} else {
			c.draw(sparkleArt, p.W/5+a.sc, p.H/6+a.sc, a.sc, yellow)
		}
		if k := f - 7; k >= 0 && k < 6 { // shooting star
			hx := p.W*k/5 - 2
			hy := a.sc + k*a.sc
			for j := 0; j < 4; j++ {
				c.block(hx-j*2*a.sc, hy-j*a.sc/2, a.sc, dim(white, 1-float64(j)/4))
			}
		}
		a.add(c, 120)
	}
	return a.s
}

func rainbowShow(p Params) Show {
	a := newAnim(p)
	for f := 0; f < 12; f++ {
		c := a.canvas()
		for y := 0; y < p.H; y++ {
			for x := 0; x < p.W; x++ {
				if (x+y/a.sc*a.sc+f*a.sc)%(6*a.sc) < a.sc {
					continue
				}
				c.set(x, y, hue((float64(x)+float64(y)*0.6)/float64(max(p.W, 24))-float64(f)/12))
			}
		}
		a.add(c, 80)
	}
	return a.s
}

func musicShow(p Params) Show {
	a := newAnim(p)
	bw := 3 * a.sc
	n := p.W / (bw + a.sc)
	off := (p.W - n*(bw+a.sc) + a.sc) / 2
	for f := 0; f < 16; f++ {
		c := a.canvas()
		for i := 0; i < n; i++ {
			lvl := 0.25 + 0.75*math.Abs(math.Sin(float64(f)*0.55+float64(i)*0.9))*(0.65+0.35*math.Sin(float64(i)*1.7+float64(f)*0.4))
			h := int(lvl * float64(p.H))
			x := off + i*(bw+a.sc)
			for y := p.H - h; y < p.H; y++ {
				k := float64(p.H-y) / float64(p.H)
				col := green
				if k > 0.8 {
					col = red
				} else if k > 0.55 {
					col = yellow
				}
				c.rect(x, y, bw, 1, col)
			}
			c.rect(x, p.H-h-a.sc-a.sc, bw, a.sc, white)
		}
		a.add(c, 100)
	}
	return a.s
}

func bubblesShow(p Params) Show {
	a := newAnim(p)
	r := rng(71)
	type bubble struct {
		x, y, rad, v float64
		c            rgb
	}
	cols := []rgb{cyan, magenta, white, green, yellow, pink}
	bs := make([]bubble, max(5, p.W/5))
	for i := range bs {
		bs[i] = bubble{float64(r.n(p.W)), float64(r.n(p.H * 2)), float64(2+r.n(3)) * float64(a.sc), float64(1+r.n(2)) * float64(a.sc) * 0.8, cols[r.n(len(cols))]}
	}
	n := 20
	for t := 0; t < n; t++ {
		c := a.canvas()
		for i, b := range bs {
			span := float64(p.H) + 2*b.rad + 2
			y := float64(p.H) + b.rad - math.Mod(b.y+float64(t)*b.v, span)
			x := b.x + math.Sin(float64(t)*0.5+float64(i))*float64(a.sc)
			if y < b.rad-1 { // pops at the top
				c.draw(sparkleArt, int(x)-a.sc, 0, a.sc, b.c)
				continue
			}
			c.ring(x, y, b.rad, b.c)
			c.set(int(x-b.rad*0.4), int(y-b.rad*0.4), white)
		}
		a.add(c, 90)
	}
	return a.s
}

func lightsShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	strands := []int{0, p.H / 2}
	sag := float64(p.H) / 6
	for t := 0; t < 12; t++ {
		c := a.canvas()
		for s, top := range strands {
			wire := func(x int) int {
				u := float64(x)/float64(p.W)*2 - 1
				return top + sc + int(sag*(1-u*u))
			}
			for x := 0; x < p.W; x++ {
				c.set(x, wire(x), dim(green, 0.35))
			}
			for i, x := 0, 2*sc+s*2*sc; x < p.W-sc; i, x = i+1, x+4*sc {
				col := bright[(i+s*3)%len(bright)]
				if (i+t+s)%3 == 0 {
					col = dim(col, 0.2)
				}
				c.rect(x, wire(x)+1, sc+1, sc+1, col)
			}
		}
		a.add(c, 150)
	}
	return a.s
}

func heartRainShow(p Params) Show {
	a := newAnim(p)
	rainFrames(a, heartSmall, []rgb{red, pink, magenta, purple}, 89, 16, 90)
	return a.s
}

// rainFrames drops copies of a sprite from the top in the given colours.
func rainFrames(a *anim, sp sprite, cols []rgb, seed rng, n, ms int) {
	p, sc := a.p, a.sc
	r := seed
	lanes := max(3, p.W/(sp.w()*sc+2*sc))
	type drop struct{ y, v int }
	drops := make([]drop, lanes)
	span := p.H + sp.h()*sc
	for i := range drops {
		drops[i] = drop{r.n(span), max(1, span/n) * (1 + r.n(2))}
	}
	for t := 0; t < n; t++ {
		c := a.canvas()
		for i, d := range drops {
			y := (d.y+t*d.v)%span - sp.h()*sc
			x := i*p.W/lanes + (p.W/lanes-sp.w()*sc)/2
			c.draw(sp, x, y, sc, cols[i%len(cols)])
		}
		a.add(c, ms)
	}
}
