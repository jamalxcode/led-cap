package party

import (
	"math"
	"strconv"
)

// The second set of 20 shows (added in 1.5): 13 animations and 7 banners.

var (
	pinataArt = sprite{
		"...MMMM...",
		"..YYYYYY..",
		".CCCCCCCC.",
		"MMMMMMMMMM",
		"YYYYYYYYYY",
		".CCCCCCCC.",
		"..MMMMMM..",
		"...Y.Y.Y..",
	}
	giftTiny = sprite{
		".Y.Y.",
		"..Y..",
		"XXYXX",
		"XXYXX",
		"XXYXX",
	}
	scoopArt = sprite{
		"..XXX..",
		".XXXXX.",
		"XWXXXXX",
		"XXXXXXX",
	}
	coneArt = sprite{
		"OBOBOBO",
		".BOBOB.",
		".OBOBO.",
		"..BOB..",
		"..OBO..",
		"...B...",
	}
	rocketArt = sprite{
		"....WWW.....",
		"LL.WWWWWW...",
		"LLWWWCCWWWR.",
		"..WWWCCWWWRR",
		"LLWWWWWWWWR.",
		"LL.WWWWWW...",
		"....WWW.....",
	}
	noteArt = sprite{
		"..XXXXX",
		"..XXXXX",
		"..X...X",
		"..X...X",
		"..X...X",
		"XXX.XXX",
		"XXX.XXX",
	}
)

// line draws a straight line of s×s blocks.
func (c *canvas) line(x0, y0, x1, y1, s int, col rgb) {
	n := max(abs(x1-x0), abs(y1-y0), 1)
	for i := 0; i <= n; i++ {
		c.block(x0+(x1-x0)*i/n, y0+(y1-y0)*i/n, s, col)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// disc fills a circle; ring draws just its edge.
func (c *canvas) disc(cx, cy, r float64, col rgb) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if dx*dx+dy*dy <= r*r {
				c.set(x, y, col)
			}
		}
	}
}

func (c *canvas) ring(cx, cy, r float64, col rgb) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if d := math.Sqrt(dx*dx + dy*dy); d <= r+0.5 && d >= r-0.5 {
				c.set(x, y, col)
			}
		}
	}
}

// pieces is a burst of bits flying out from x, y and falling.
type pieces struct {
	x, y   float64
	vx, vy []float64
	cols   []rgb
}

func newPieces(x, y float64, n int, speed float64, seed rng) pieces {
	r := seed
	p := pieces{x: x, y: y}
	for i := 0; i < n; i++ {
		ang := float64(r.n(360)) * math.Pi / 180
		v := speed * (0.4 + float64(r.n(60))/100)
		p.vx = append(p.vx, v*math.Cos(ang))
		p.vy = append(p.vy, v*math.Sin(ang)-speed*0.5)
		p.cols = append(p.cols, bright[r.n(len(bright))])
	}
	return p
}

func (p pieces) draw(c *canvas, t, sc int) {
	ft := float64(t)
	for i := range p.vx {
		x := p.x + p.vx[i]*ft
		y := p.y + p.vy[i]*ft + 0.12*ft*ft*float64(sc)
		c.block(int(x), int(y), sc, p.cols[i])
	}
}

// --- animations ---

func pinataShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	cx := p.W / 2
	top := 3 * sc
	pw := pinataArt.w() * sc
	for t := 0; t < 8; t++ {
		c := a.canvas()
		off := int(math.Round(math.Sin(float64(t)*math.Pi/4) * 2 * float64(sc)))
		c.line(cx, 0, cx+off, top-1, 1, gray)
		c.draw(pinataArt, cx+off-pw/2, top, sc, black)
		if t == 7 { // the hit
			c.draw(sparkleArt, cx+off+pw/2, top+sc, sc, white)
		}
		a.add(c, 110)
	}
	bits := newPieces(float64(cx), float64(top+4*sc), 30, 1.6*float64(sc), 61)
	for t := 0; t < 14; t++ {
		c := a.canvas()
		c.line(cx, 0, cx, top-1, 1, gray)
		if t < 2 {
			c.disc(float64(cx), float64(top+4*sc), float64((t+2)*2*sc), dim(white, 0.6))
		}
		bits.draw(c, t, sc)
		ms := 80
		if t == 13 {
			ms = 700
		}
		a.add(c, ms)
	}
	return a.s
}

func ageCandlesShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	maxN := max(1, (p.W-2*sc)/(3*sc))
	n := min(5, maxN)
	if v, err := strconv.Atoi(p.Age); err == nil && v > 0 {
		n = min(v, maxN)
	}
	band := p.H - 5*sc
	x0 := (p.W - (n*3*sc - 2*sc)) / 2
	for t := 0; t < 10; t++ {
		c := a.canvas()
		c.rect(0, band, p.W, sc, white)
		c.rect(0, band+sc, p.W, p.H-band-sc, pink)
		for x := sc; x < p.W; x += 4 * sc {
			c.block(x, band+2*sc+(x/sc)%2*sc, sc, bright[(x/sc)%len(bright)])
		}
		for i := 0; i < n; i++ {
			x := x0 + i*3*sc
			col := []rgb{cyan, yellow, green, magenta, blue}[i%5]
			c.rect(x, band-4*sc, sc, 4*sc, col)
			sway := []int{0, 0, 1, 0, -1, 0}[(t+i)%6]
			c.block(x, band-5*sc, sc, orange)
			tip := yellow
			if (t+i)%4 == 0 {
				tip = white
			}
			c.block(x+sway*sc, band-6*sc, sc, tip)
		}
		a.add(c, 130)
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

func partyHatShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	coneH := 12 * sc
	cx := float64(p.W) / 2
	stripes := []rgb{magenta, yellow, cyan}
	for t := 0; t < 12; t++ {
		c := a.canvas()
		bounce := []int{0, 0, sc, sc}[t%4]
		y0 := p.H - coneH + bounce
		for y := y0; y < p.H; y++ {
			frac := float64(y-y0+1) / float64(coneH)
			half := frac * 5.5 * float64(sc)
			for x := int(cx - half); x < int(math.Ceil(cx+half)); x++ {
				k := ((y-y0)+(x-int(cx))/2+t*sc)/(2*sc) + 99
				c.set(x, y, stripes[k%3])
			}
		}
		c.rect(int(cx-5.5*float64(sc)), p.H-sc, 11*sc, sc, white)
		c.disc(cx, float64(y0)-float64(sc)*0.5, 1.6*float64(sc), white)
		sideSparkles(c, 12*sc, sc, t, 29)
		a.add(c, 120)
	}
	return a.s
}

func sparklerShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	count := max(1, p.W/24)
	r := rng(77)
	for t := 0; t < 16; t++ {
		c := a.canvas()
		for k := 0; k < count; k++ {
			sx := p.W * (2*k + 1) / (2 * count)
			tipY := p.H*2/5 + t*p.H/80
			c.line(sx, p.H-1, sx, tipY, 1, gray)
			c.block(sx-sc/2, tipY-sc/2, sc, white)
			for i := 0; i < 16; i++ {
				ang := float64(r.n(360)) * math.Pi / 180
				l := float64(3+r.n(6)) * float64(sc)
				ex, ey := sx+int(l*math.Cos(ang)), tipY+int(l*math.Sin(ang))
				col := []rgb{yellow, orange, white}[r.n(3)]
				c.line(sx+int(l*0.4*math.Cos(ang)), tipY+int(l*0.4*math.Sin(ang)), ex, ey, 1, dim(col, 0.8))
				c.set(ex, ey, white)
			}
		}
		a.add(c, 70)
	}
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

func giftRainShow(p Params) Show {
	a := newAnim(p)
	rainFrames(a, giftTiny, []rgb{magenta, cyan, red, green, blue, purple}, 83, 16, 90)
	return a.s
}

func heartRainShow(p Params) Show {
	a := newAnim(p)
	rainFrames(a, heartSmall, []rgb{red, pink, magenta, purple}, 89, 16, 90)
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

func spotlightShow(p Params) Show {
	a := newAnim(p)
	label := p.Name
	if label == "" {
		label = "PARTY!"
	}
	t := fitText(label, p.H, p.W-2)
	x0 := (p.W - t.W) / 2
	rad := float64(p.H) * 0.55
	n := 14
	for f := 0; f < n; f++ {
		c := a.canvas()
		sx := -rad + (float64(p.W)+2*rad)*float64(f)/float64(n-1)
		sy := float64(p.H) / 2
		c.paste(t, x0, 0, func(x int) rgb { return dim(white, 0.18) })
		for y := 0; y < p.H; y++ {
			for x := 0; x < p.W; x++ {
				dx, dy := float64(x)+0.5-sx, float64(y)+0.5-sy
				d := math.Sqrt(dx*dx + dy*dy)
				if d > rad {
					continue
				}
				if px := c.get(x, y); px != black {
					c.set(x, y, yellow)
				} else if d > rad-1 {
					c.set(x, y, dim(yellow, 0.25))
				}
			}
		}
		a.add(c, 80)
	}
	for f := 0; f < 4; f++ {
		c := a.canvas()
		c.paste(t, x0, 0, func(x int) rgb { return hue(float64(x)/float64(p.W) + float64(f)/4) })
		a.add(c, 300)
	}
	return a.s
}

func iceCreamShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	x := (p.W - coneArt.w()*sc) / 2
	coneY := p.H - coneArt.h()*sc
	s1 := coneY - scoopArt.h()*sc
	s2 := s1 - scoopArt.h()*sc + sc
	draw := func(c *canvas, y1, y2, cherry int) {
		c.draw(coneArt, x, coneY, sc, black)
		if y1 > -99 {
			c.draw(scoopArt, x, y1, sc, pink)
		}
		if y2 > -99 {
			c.draw(scoopArt, x, y2, sc, green)
		}
		if cherry > -99 {
			c.block(x+3*sc, cherry, sc, red)
			c.set(x+3*sc+sc, cherry-1, green)
		}
	}
	for k := 0; k <= 4; k++ {
		c := a.canvas()
		draw(c, -scoopArt.h()*sc+(s1+scoopArt.h()*sc)*k/4, -100, -100)
		a.add(c, 90)
	}
	for k := 0; k <= 4; k++ {
		c := a.canvas()
		draw(c, s1, -scoopArt.h()*sc+(s2+scoopArt.h()*sc)*k/4, -100)
		a.add(c, 90)
	}
	for k := 0; k <= 2; k++ {
		c := a.canvas()
		draw(c, s1, s2, -sc+(s2)*k/2)
		a.add(c, 90)
	}
	for t := 0; t < 6; t++ {
		c := a.canvas()
		draw(c, s1, s2, s2-sc)
		sideSparkles(c, coneArt.w()*sc, sc, t, 91)
		a.add(c, 160)
	}
	return a.s
}

func balloonPopShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	cx, cy := float64(p.W)/2, float64(p.H)*0.42
	maxR := float64(p.H) * 0.4
	for k := 0; k < 8; k++ {
		c := a.canvas()
		r := maxR * float64(k+2) / 9
		wob := math.Sin(float64(k)) * 0.6
		c.line(int(cx), int(cy+r), int(cx), p.H-1, 1, dim(white, 0.6))
		c.disc(cx+wob, cy, r, red)
		c.block(int(cx+wob-r*0.5), int(cy-r*0.5), max(1, int(r/4)), rgb{255, 170, 170})
		ms := 150
		if k == 7 {
			ms = 400
		}
		a.add(c, ms)
	}
	bits := newPieces(cx, cy, 34, 1.8*float64(sc), 97)
	for t := 0; t < 10; t++ {
		c := a.canvas()
		if t < 2 {
			c.ring(cx, cy, maxR+float64(t*3*sc), white)
		}
		bits.draw(c, t, sc)
		if t >= 4 {
			word := "POP!"
			ws := sc
			if miniWidth(word, 2*sc) <= p.W && p.H >= 12*sc {
				ws = 2 * sc
			}
			c.miniText(word, (p.W-miniWidth(word, ws))/2, (p.H-5*ws)/2, ws, func(i int) rgb { return bright[(i+t)%len(bright)] })
		}
		ms := 90
		if t == 9 {
			ms = 900
		}
		a.add(c, ms)
	}
	return a.s
}

func rocketShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	r := rng(101)
	type streak struct{ x, y, v int }
	ss := make([]streak, max(6, p.W*p.H/60))
	for i := range ss {
		ss[i] = streak{r.n(p.W), r.n(p.H), (2 + r.n(3)) * sc}
	}
	rx := (p.W - rocketArt.w()*sc) / 2
	for t := 0; t < 14; t++ {
		c := a.canvas()
		for _, s := range ss {
			x := ((s.x-t*s.v)%p.W + p.W) % p.W
			for j := 0; j < s.v; j++ {
				c.set(x+j, s.y, dim(white, 0.7-float64(j)/float64(s.v)*0.6))
			}
		}
		ry := (p.H-rocketArt.h()*sc)/2 + []int{0, 0, 1, 1, 0, 0, -1, -1}[t%8]*sc/max(1, sc)
		c.draw(rocketArt, rx, ry, sc, black)
		fl := []rgb{orange, yellow, red}
		for j := 0; j < 3; j++ {
			c.block(rx-(j+1)*sc, ry+3*sc+[]int{0, -1, 1}[(t+j)%3]*sc*min(j, 1), sc, fl[(t+j)%3])
		}
		a.add(c, 70)
	}
	return a.s
}

func marqueeShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	word := p.Name
	if word == "" || miniWidth(word, sc) > p.W-4*sc {
		word = "PARTY"
	}
	ws := sc
	if miniWidth(word, 2*sc) <= p.W-4*sc && 10*sc <= p.H-4*sc {
		ws = 2 * sc
	}
	for t := 0; t < 12; t++ {
		c := a.canvas()
		i := 0
		edge := func(x, y int) {
			col := yellow
			if (i+t)%3 != 0 {
				col = dim(yellow, 0.2)
			}
			c.block(x, y, sc, col)
			i++
		}
		for x := 0; x < p.W-sc; x += 2 * sc {
			edge(x, 0)
		}
		for y := 0; y < p.H-sc; y += 2 * sc {
			edge(p.W-sc, y)
		}
		for x := p.W - sc; x > 0; x -= 2 * sc {
			edge(x, p.H-sc)
		}
		for y := p.H - sc; y > 0; y -= 2 * sc {
			edge(0, y)
		}
		c.miniText(word, (p.W-miniWidth(word, ws))/2, (p.H-5*ws)/2, ws, func(k int) rgb { return hue(float64(k)/6 + float64(t)/12) })
		a.add(c, 140)
	}
	return a.s
}

// --- banners ---

func bestDayBanner(p Params) Show {
	return newBanner(p).art(starArt, yellow).text("BEST DAY EVER!", rainbowX).art(starArt, yellow).
		show(func(c *canvas) { sprinkle(c, 20, []rgb{white, yellow}, 103) })
}

func levelUpBanner(p Params) Show {
	msg := "BIRTHDAY UNLOCKED!"
	if p.Age != "" {
		msg = "AGE " + p.Age + " UNLOCKED!"
	}
	return newBanner(p).art(starArt, green).text("LEVEL UP!", solid4(green)).art(starArt, yellow).
		text(msg, solid4(yellow)).art(starArt, green).show(nil)
}

func awesomeBanner(p Params) Show {
	who := ""
	if p.Name != "" {
		who = " " + p.Name
	}
	return newBanner(p).art(sparkleArt, cyan).words("ANOTHER YEAR OF AWESOME"+who+"!", cyan, magenta, yellow, green).
		art(sparkleArt, magenta).show(func(c *canvas) { sprinkle(c, 25, bright, 107) })
}

func noiseBanner(p Params) Show {
	return newBanner(p).art(noteArt, cyan).art(noteArt, magenta).text("MAKE SOME NOISE!", func(x int) rgb {
		if (x/4)%2 == 0 {
			return yellow
		}
		return orange
	}).art(noteArt, green).art(noteArt, cyan).show(nil)
}

func languagesBanner(p Params) Show {
	return newBanner(p).text("HAPPY BIRTHDAY!", solid4(cyan)).art(heartSmall, red).
		text("FELIZ CUMPLEAÑOS!", solid4(yellow)).art(heartSmall, red).
		text("JOYEUX ANNIVERSAIRE!", solid4(magenta)).art(heartSmall, red).
		text("ALLES GUTE!", solid4(green)).art(heartSmall, red).
		text("BUON COMPLEANNO!", solid4(orange)).show(nil)
}

func crewBanner(p Params) Show {
	msg := "PARTY CREW!"
	if p.Name != "" {
		msg = p.Name + "'S PARTY CREW!"
	}
	return newBanner(p).art(popperArt, black).art(balloonArt, magenta).words(msg, cyan, yellow, magenta).
		art(balloonArt, cyan).art(popperArt, black).show(nil)
}

func keepCalmBanner(p Params) Show {
	return newBanner(p).art(crownArt, black).words("KEEP CALM AND EAT CAKE", white, white, pink, yellow, pink).
		cake().show(nil)
}
