package party

import (
	"fmt"
	"math"
)

// The New Year shows (added in 1.6): 20 animations and 10 banners.
// Next year, change these two.
const (
	oldYear = "2026"
	newYear = "2027"
)

var gold = rgb{255, 170, 0}

var newYearPresets = []Preset{
	{"nycountdown", "🔟", "Countdown 10…1", false, NewYear, nyCountdownShow},
	{"nyflip", "🔄", oldYear + " rolls to " + newYear, false, NewYear, nyFlipShow},
	{"nyball", "🔮", "Midnight ball drop", false, NewYear, nyBallShow},
	{"nyclock", "🕛", "Clock strikes 12", false, NewYear, nyClockShow},
	{"nyfireworks", "🎆", newYear + " fireworks", false, NewYear, nyFireworksShow},
	{"nyskyline", "🏙️", "City skyline", false, NewYear, nySkylineShow},
	{"nytoast", "🥂", "Clinking glasses", false, NewYear, nyToastShow},
	{"nycork", "🍾", "Popping bottle", false, NewYear, nyCorkShow},
	{"nyfizz", "🫧", "Golden fizz", false, NewYear, nyFizzShow},
	{"nygold", "✨", "Gold glitter " + newYear, false, NewYear, nyGoldShow},
	{"nyneon", "💡", "Neon sign " + newYear, false, NewYear, nyNeonShow},
	{"nyconfetti", "🎊", "Confetti " + newYear, false, NewYear, nyConfettiShow},
	{"nyhourglass", "⏳", "Hourglass", false, NewYear, nyHourglassShow},
	{"nycalendar", "📅", "Calendar page", false, NewYear, nyCalendarShow},
	{"nyloading", "🔋", "Loading " + newYear, false, NewYear, nyLoadingShow},
	{"nyrocket", "🚀", "Rocket to " + newYear, false, NewYear, nyRocketShow},
	{"nydisco", "🪩", "Disco ball", false, NewYear, nyDiscoShow},
	{"nyballoons", "🎈", newYear + " balloons", false, NewYear, nyBalloonsShow},
	{"nyblower", "🥳", "Party blower", false, NewYear, nyBlowerShow},
	{"nysunrise", "🌅", "First sunrise", false, NewYear, nySunriseShow},

	{"nyhappy", "🎉", "Happy New Year " + newYear, true, NewYear, nyHappyBanner},
	{"nyname", "💌", "Happy New Year + name", true, NewYear, nyNameBanner},
	{"nybye", "👋", "Bye " + oldYear + ", hello " + newYear, true, NewYear, nyByeBanner},
	{"nycheers", "🥂", "Cheers to " + newYear, true, NewYear, nyCheersBanner},
	{"nymyyear", "👑", newYear + " is my year", true, NewYear, nyMyYearBanner},
	{"nylanguages", "🌍", "New Year in 5 languages", true, NewYear, nyLanguagesBanner},
	{"nyresolution", "🍰", "Resolution: more cake", true, NewYear, nyResolutionBanner},
	{"nyupdate", "💾", newYear + " installed", true, NewYear, nyUpdateBanner},
	{"nykiss", "💋", "Midnight kiss", true, NewYear, nyKissBanner},
	{"nyrock", "🎸", "Let's rock " + newYear, true, NewYear, nyRockBanner},
}

var (
	fluteArt = sprite{ // champagne glass
		"W...W",
		"WYYYW",
		"WYYYW",
		"WYYYW",
		".WYW.",
		"..W..",
		"..W..",
		".WWW.",
	}
	bottleArt = sprite{
		"..YY..",
		"..YY..",
		"..GG..",
		"..GG..",
		".GGGG.",
		"GGGGGG",
		"GWWWWG",
		"GWYYWG",
		"GWWWWG",
		"GGGGGG",
		"GGGGGG",
	}
	lipsArt = sprite{
		"..XX.XX..",
		".XXXXXXX.",
		"XXWWWWWXX",
		".XXXXXXX.",
		"..XXXXX..",
	}
	diskArt = sprite{
		"LLWWWWLL.",
		"LLWWLWLLL",
		"LLWWWWLLL",
		"LLLLLLLLL",
		"LWWWWWWWL",
		"LWKKKKKWL",
		"LWWWWWWWL",
		"LWKKKKKWL",
		"LWWWWWWWL",
	}
)

// fitScale is the largest whole scale at which s fits in w×h with the 3×5 font.
func fitScale(s string, w, h int) int {
	k := 1
	for miniWidth(s, k+1) <= w && 5*(k+1) <= h {
		k++
	}
	return k
}

// centred draws s in the 3×5 font centred at height y, coloured per pixel; colour black leaves a pixel alone.
func (c *canvas) centred(s string, y, sc int, colour func(x, y int) rgb) {
	m := newCanvas(miniWidth(s, sc), 5*sc)
	m.miniText(s, 0, 0, sc, solid(white))
	x0 := (c.w - m.w) / 2
	for j := 0; j < m.h; j++ {
		for i := 0; i < m.w; i++ {
			if m.get(i, j) != black {
				if col := colour(x0+i, y+j); col != black {
					c.set(x0+i, y+j, col)
				}
			}
		}
	}
}

// year draws the new year as large as fits, in the middle.
func (c *canvas) year(colour func(x, y int) rgb) {
	k := fitScale(newYear, c.w, c.h)
	c.centred(newYear, (c.h-5*k)/2, k, colour)
}

func flat(col rgb) func(x, y int) rgb { return func(int, int) rgb { return col } }

func rainbowAt(w int, shift float64) func(x, y int) rgb {
	return func(x, _ int) rgb { return hue(float64(x)/float64(w) + shift) }
}

// clearYear blacks out everything touching the year's digits, so they read over a busy background.
func (c *canvas) clearYear() {
	k := fitScale(newYear, c.w, c.h)
	y := (c.h - 5*k) / 2
	mw := miniWidth(newYear, k)
	m := newCanvas(mw, 5*k)
	m.miniText(newYear, 0, 0, k, solid(white))
	for j := 0; j < m.h; j++ {
		for i := 0; i < m.w; i++ {
			if m.get(i, j) != black {
				c.rect((c.w-mw)/2+i-1, y+j-1, 3, 3, black)
			}
		}
	}
}

// finale ends a show with the year in moving rainbow colours over sparkles.
func (a *anim) finale(n, ms int, seed rng) {
	r := seed
	for f := 0; f < n; f++ {
		c := a.canvas()
		for i := 0; i < a.p.W*a.p.H/20; i++ {
			c.set(r.n(a.p.W), r.n(a.p.H), bright[r.n(len(bright))])
		}
		c.clearYear()
		c.year(rainbowAt(a.p.W, -float64(f)/float64(n)))
		a.add(c, ms)
	}
}

// --- animations ---

func nyCountdownShow(p Params) Show {
	a := newAnim(p)
	for i := 10; i >= 1; i-- {
		c := a.canvas()
		s := fmt.Sprint(i)
		k := fitScale(s, p.W, p.H-2*a.sc)
		col := hue(float64(10-i) / 12)
		c.centred(s, (p.H-a.sc-5*k)/2, k, flat(col))
		c.rect(0, p.H-a.sc, p.W*i/10, a.sc, dim(col, 0.5)) // time left
		a.add(c, 1000)
	}
	a.finale(12, 180, 201)
	return a.s
}

func nyFlipShow(p Params) Show {
	a := newAnim(p)
	k := fitScale(newYear, p.W, p.H)
	x0, y0 := (p.W-miniWidth(newYear, k))/2, (p.H-5*k)/2
	lastX := x0 + 12*k
	const steps = 8
	travel := 5*k + 2*k
	draw := func(t int) *canvas {
		roll := newCanvas(3*k, 5*k)
		off := travel * t / steps
		roll.miniText(oldYear[3:], 0, -off, k, solid(white))
		roll.miniText(newYear[3:], 0, travel-off, k, solid(yellow))
		c := a.canvas()
		c.miniText(newYear[:3], x0, y0, k, solid(white))
		for y := 0; y < roll.h; y++ {
			for x := 0; x < roll.w; x++ {
				c.set(lastX+x, y0+y, roll.get(x, y))
			}
		}
		return c
	}
	a.add(draw(0), 1200)
	for t := 1; t <= steps; t++ {
		a.add(draw(t), 110)
	}
	a.finale(12, 170, 203)
	return a.s
}

// mirrorBall draws a tiled, glittering ball.
func mirrorBall(c *canvas, cx, cy, r float64, t int, tint func(i int) rgb) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if dx*dx+dy*dy > r*r {
				continue
			}
			i := x*3 + y*5 + t*2
			col := dim(tint(x+y+t), 0.45+0.5*float64(i%4)/3)
			if (x*7+y*11+t*5)%13 == 0 {
				col = white
			}
			c.set(x, y, col)
		}
	}
}

func nyBallShow(p Params) Show {
	a := newAnim(p)
	r := float64(p.H) * 0.2
	const n = 15
	for t := 0; t < n; t++ {
		c := a.canvas()
		c.rect(p.W/2, 0, a.sc, p.H, dim(white, 0.25))
		cy := r + (float64(p.H)-2*r)*float64(t)/(n-1)
		mirrorBall(c, float64(p.W)/2+0.5, cy, r+0.4, t, func(i int) rgb { return []rgb{cyan, magenta, yellow}[i/2%3] })
		if left := (n - 1 - t) / 3; p.W >= 24*a.sc { // seconds left, either side of the pole
			s := fmt.Sprint(left + 1)
			y := (p.H - 10*a.sc) / 2
			c.miniText(s, p.W/8, y, 2*a.sc, solid(yellow))
			c.miniText(s, p.W-p.W/8-6*a.sc, y, 2*a.sc, solid(yellow))
		}
		a.add(c, 320)
	}
	a.finale(14, 150, 207)
	return a.s
}

func nyClockShow(p Params) Show {
	a := newAnim(p)
	r := float64(p.H)/2 - 1
	cx, cy := float64(p.W)/2, float64(p.H)/2
	face := func(min float64, col rgb) *canvas {
		c := a.canvas()
		c.ring(cx, cy, r, col)
		for i := 0; i < 12; i += 3 {
			ang := float64(i) * math.Pi / 6
			c.set(int(cx+(r-1.5)*math.Sin(ang)), int(cy-(r-1.5)*math.Cos(ang)), yellow)
		}
		hand := func(ang, l float64, hc rgb) {
			c.line(int(cx), int(cy), int(math.Floor(cx+l*math.Sin(ang))), int(math.Floor(cy-l*math.Cos(ang))), 1, hc)
		}
		hand((11+min/60)*math.Pi/6, r*0.5, cyan)
		hand(min*math.Pi/30, r*0.8, white)
		return c
	}
	for m := 38; m < 60; m += 2 {
		a.add(face(float64(m), blue), 200)
	}
	for f := 0; f < 6; f++ { // the chimes
		c := face(60, []rgb{yellow, red}[f%2])
		if f%2 == 0 {
			for _, x := range []int{int(cx-r) - 4*a.sc, int(cx+r) + 2*a.sc} {
				for y := 2; y < p.H-1; y += 4 * a.sc {
					c.block(x, y, a.sc, orange)
				}
			}
		}
		a.add(c, 220)
	}
	a.finale(12, 170, 211)
	return a.s
}

// bigFireworks keeps the sky busy: five rockets, one after the other.
func bigFireworks(c *canvas, t, sc int) {
	for i, x := range []int{2, 7, 4, 9, 1} {
		y := c.h * []int{5, 4, 6, 5, 4}[i] / 16
		burst(c, c.w*x/10, y, (t+i*5)%25, sc, []rgb{red, cyan, yellow, magenta, green}[i])
	}
}

func nyFireworksShow(p Params) Show {
	a := newAnim(p)
	for t := 0; t < 25; t++ {
		c := a.canvas()
		bigFireworks(c, t, a.sc)
		y := p.H - 5*a.sc
		w := miniWidth(newYear, a.sc)
		c.rect((p.W-w)/2-1, y-1, w+2, 5*a.sc+1, black)
		c.centred(newYear, y, a.sc, rainbowAt(p.W, float64(t)/25))
		a.add(c, 100)
	}
	return a.s
}

func nySkylineShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	for f := 0; f < 25; f++ {
		c := a.canvas()
		bigFireworks(c, f, sc)
		r := rng(213)
		for x := 0; x < p.W; {
			w := (3 + r.n(3)) * sc
			h := p.H/4 + r.n(p.H/4)
			c.rect(x, p.H-h, w, h, rgb{0, 0, 130})
			if r.n(3) == 0 {
				c.rect(x+w/2, p.H-h-2*sc, sc, 2*sc, dim(red, 0.7))
			}
			for wy := p.H - h + sc; wy < p.H; wy += 2 * sc {
				for wx := x + sc; wx < x+w-sc; wx += 2 * sc {
					if k := r.n(8); k > 2 && (k != 3 || f/6%2 == 0) {
						c.block(wx, wy, sc, dim(yellow, 0.8))
					}
				}
			}
			x += w
		}
		a.add(c, 100)
	}
	return a.s
}

func nyToastShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	gw := fluteArt.w() * sc
	y := p.H - fluteArt.h()*sc - sc
	mid := p.W / 2
	fizz := func(c *canvas, x, t int) {
		for i := 0; i < 3; i++ {
			c.block(x+(1+(i*2+t)%3)*sc, y+sc+(i+3-t%3)%3*sc, sc, white)
		}
	}
	start := max(2*sc, min(9*sc, mid-gw-sc))
	for t := 0; t <= 6; t++ {
		c := a.canvas()
		gap := start * (6 - t) / 6
		c.draw(fluteArt, mid-gw-gap, y, sc, black)
		c.draw(fluteArt, mid+gap, y, sc, black)
		fizz(c, mid-gw-gap, t)
		fizz(c, mid+gap, t)
		a.add(c, 110)
	}
	bits := newPieces(float64(mid), float64(y), 16, 1.3*float64(sc), 217)
	for i := range bits.cols {
		bits.cols[i] = []rgb{gold, white, yellow}[i%3]
	}
	for t := 0; t < 10; t++ {
		c := a.canvas()
		back := min(t, 2) * sc
		c.draw(fluteArt, mid-gw-back, y, sc, black)
		c.draw(fluteArt, mid+back, y, sc, black)
		fizz(c, mid-gw-back, t)
		fizz(c, mid+back, t)
		if t < 2 {
			c.draw(sparkleArt, mid-sc, y-3*sc, sc, white)
		}
		bits.draw(c, t, sc)
		a.add(c, 110)
	}
	a.finale(10, 170, 219)
	return a.s
}

func nyCorkShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	x := (p.W - bottleArt.w()*sc) / 2
	y := p.H - bottleArt.h()*sc
	neck := p.W/2 - sc
	body := bottleArt[2:]
	for t := 0; t < 6; t++ { // shaking
		c := a.canvas()
		c.draw(bottleArt, x+[]int{-1, 1}[t%2]*sc, y, sc, black)
		a.add(c, 90)
	}
	r := rng(223)
	for t := 0; t < 14; t++ {
		c := a.canvas()
		c.draw(body, x, y+2*sc, sc, black)
		cy := y - t*3*sc
		c.rect(neck+t*sc, cy, 2*sc, 2*sc, brown)
		for i := 0; i < 26; i++ { // foam
			h := r.n(max(1, min(t*3+2, 9)))
			spread := h/2 + 1
			dx := r.n(2*spread+1) - spread
			c.block(neck+dx*sc+sc/2, y+sc-h*sc, sc, []rgb{white, yellow, gold}[r.n(3)])
		}
		if t > 5 { // and it runs down
			for i := 0; i < t-5; i++ {
				c.block(x-sc, y+(3+i)*sc, sc, dim(white, 0.8))
				c.block(x+6*sc, y+(3+i)*sc, sc, dim(white, 0.8))
			}
		}
		a.add(c, 100)
	}
	a.finale(10, 170, 227)
	return a.s
}

func nyFizzShow(p Params) Show {
	a := newAnim(p)
	const n = 16
	r := rng(229)
	type bub struct{ x, y, v int }
	bs := make([]bub, p.W*p.H/14)
	for i := range bs {
		bs[i] = bub{r.n(p.W), r.n(p.H), 1 + r.n(2)}
	}
	for t := 0; t < n; t++ {
		c := a.canvas()
		for i, b := range bs {
			y := ((b.y-t*b.v*p.H/n)%p.H + p.H) % p.H
			c.set(b.x+[]int{0, 1, 0, -1}[(t/2+i)%4], y, dim(gold, 0.35+0.2*float64(i%3)))
		}
		c.clearYear()
		c.year(func(x, y int) rgb {
			if (x*5+y*3-t*4+400)%23 == 0 {
				return white
			}
			return yellow
		})
		a.add(c, 90)
	}
	return a.s
}

func nyGoldShow(p Params) Show {
	a := newAnim(p)
	const n = 16
	for t := 0; t < n; t++ {
		c := a.canvas()
		span := p.W + p.H + 8*a.sc
		c.year(func(x, y int) rgb { // a gleam sweeps over
			d := x + y - span*t/n + 4*a.sc
			if d >= 0 && d < 3*a.sc {
				return white
			}
			if (x*7+y*13+t)%6 == 0 {
				return rgb{255, 230, 120}
			}
			return gold
		})
		r := rng(233)
		for i := 0; i < p.W*p.H/40; i++ {
			x, y := r.n(p.W), r.n(p.H)
			if c.get(x, y) == black && (t+i)%4 == 0 {
				c.set(x, y, []rgb{white, gold}[i%2])
			}
		}
		a.add(c, 100)
	}
	return a.s
}

func nyNeonShow(p Params) Show {
	a := newAnim(p)
	k := fitScale(newYear, p.W, p.H-4)
	x0, y0 := (p.W-miniWidth(newYear, k))/2, (p.H-5*k)/2
	tubes := []rgb{magenta, cyan, magenta, cyan}
	frame := func(on int, border bool) *canvas {
		c := a.canvas()
		c.miniText(newYear, x0, y0, k, func(i int) rgb {
			if on>>i&1 == 1 {
				return tubes[i]
			}
			return dim(tubes[i], 0.15)
		})
		bc := dim(yellow, 0.12)
		if border {
			bc = yellow
		}
		c.rect(0, 0, p.W, 1, bc)
		c.rect(0, p.H-1, p.W, 1, bc)
		return c
	}
	for _, s := range []struct {
		on, ms int
		b      bool
	}{{0, 500, false}, {1, 70, false}, {0, 90, false}, {1, 250, false}, {3, 70, false}, {1, 90, false}, {3, 250, false},
		{7, 70, false}, {3, 90, false}, {7, 300, false}, {15, 70, false}, {7, 120, false}, {15, 500, false},
		{15, 900, true}, {15, 150, false}, {15, 150, true}, {15, 150, false}, {15, 1200, true}, {11, 80, true}, {15, 900, true}} {
		a.add(frame(s.on, s.b), s.ms)
	}
	return a.s
}

func nyConfettiShow(p Params) Show {
	s := confettiShow(p)
	for f := range s.Frames {
		c := &canvas{p.W, p.H, s.Frames[f].Px}
		c.clearYear()
		c.year(flat([]rgb{white, yellow}[f/4%2]))
	}
	return s
}

func nyHourglassShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	h := p.H - 2*sc
	half := h / 2
	hw := 5 * sc // half width at the ends
	cx := p.W / 2
	width := func(y int) int { // inside half width at row y of the glass
		d := y - half
		if d < 0 {
			d = -d - 1
		}
		return max(0, (hw-sc)*d/max(1, half-1))
	}
	const n = 14
	for t := 0; t < n; t++ {
		c := a.canvas()
		c.rect(cx-hw-sc, 0, 2*hw+2*sc, sc, brown)
		c.rect(cx-hw-sc, p.H-sc, 2*hw+2*sc, sc, brown)
		level := half * t / (n - 1)
		for y := 0; y < h; y++ {
			w := width(y)
			c.set(cx-w-1, sc+y, cyan)
			c.set(cx+w, sc+y, cyan)
			sand := (y < half && y >= level+1) || (y >= half && y >= h-level*3/4)
			if sand {
				c.rect(cx-w, sc+y, 2*w, 1, gold)
			} else if y >= half && t < n-1 && (y+t)%2 == 0 {
				c.set(cx, sc+y, yellow) // falling grains
			}
		}
		if p.W >= 28*sc {
			c.miniText(oldYear[:2], sc, (p.H-5*sc)/2, sc, solid(dim(white, 0.5)))
			c.miniText(oldYear[2:], p.W-8*sc, (p.H-5*sc)/2, sc, solid(dim(white, 0.5)))
		}
		a.add(c, 220)
	}
	a.finale(12, 170, 239)
	return a.s
}

func nyCalendarShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	w := min(p.W, 18*sc)
	x0 := (p.W - w) / 2
	page := func(c *canvas, dx, dy int, month, day string, top rgb) {
		c.rect(x0+dx, dy, w, p.H, white)
		c.rect(x0+dx, dy, w, p.H*7/16, top)
		if p.H >= 16*sc {
			c.miniText(month, x0+dx+(w-miniWidth(month, sc))/2, dy+sc, sc, solid(white))
			c.miniText(day, x0+dx+(w-miniWidth(day, sc))/2, dy+9*sc, sc, solid(black))
		} else {
			c.miniText(day, x0+dx+(w-miniWidth(day, 1))/2, dy+p.H*7/16, 1, solid(black))
		}
	}
	base := func(c *canvas) { page(c, 0, 0, "JAN", "1", green) }
	c := a.canvas()
	page(c, 0, 0, "DEC", "31", red)
	a.add(c, 1500)
	for t := 1; t <= 8; t++ { // torn off and falling
		c := a.canvas()
		base(c)
		page(c, t*t*sc/3, t*t*p.H/50, "DEC", "31", red)
		a.add(c, 90)
	}
	for t := 0; t < 6; t++ {
		c := a.canvas()
		base(c)
		sideSparkles(c, w, sc, t, 241)
		a.add(c, 250)
	}
	a.finale(12, 170, 243)
	return a.s
}

func nyLoadingShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	barH := 5 * sc
	y := p.H - barH - sc
	if p.H < 16*sc {
		barH, y = 2*sc, p.H-2*sc
	}
	for _, pc := range []int{0, 7, 15, 26, 34, 45, 52, 63, 71, 80, 88, 94, 99, 99, 99, 100} {
		c := a.canvas()
		s := fmt.Sprint(pc) + "%"
		if pc == 100 {
			s = "DONE!"
		}
		c.centred(s, max(0, y-7*sc), sc, flat(white))
		c.rect(0, y, p.W, barH, dim(white, 0.6))
		if barH > 2*sc {
			c.rect(sc, y+sc, p.W-2*sc, barH-2*sc, black)
			c.rect(sc, y+sc, (p.W-2*sc)*pc/100, barH-2*sc, hue(float64(pc)/300))
		} else {
			c.rect(0, y, p.W*pc/100, barH, hue(float64(pc)/300))
		}
		ms := 200
		if pc >= 99 {
			ms = 450
		}
		a.add(c, ms)
	}
	a.finale(12, 170, 251)
	return a.s
}

func nyRocketShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	rw := rocketArt.w() * sc
	const n = 20
	for t := 0; t < n; t++ {
		c := a.canvas()
		x := -rw + (p.W+rw+8*sc)*t/(n-1)
		c.year(func(px, _ int) rgb { // revealed behind the rocket
			if px < x {
				return hue(float64(px) / float64(p.W))
			}
			return black
		})
		ry := (p.H - rocketArt.h()*sc) / 2
		for j := 1; j < 8; j++ { // flame trail
			c.block(x-j*sc, ry+(3+[]int{0, 1, 0, -1}[(j+t)%4])*sc, sc, dim([]rgb{yellow, orange, red}[(j-1)/3%3], 1-float64(j)/10))
		}
		c.draw(rocketArt, x, ry, sc, black)
		a.add(c, 90)
	}
	a.finale(10, 170, 257)
	return a.s
}

func nyDiscoShow(p Params) Show {
	a := newAnim(p)
	r := float64(p.H) * 0.34
	cx, cy := float64(p.W)/2, float64(p.H)*0.55
	const n = 16
	for t := 0; t < n; t++ {
		c := a.canvas()
		for b := 0; b < 8; b++ { // light beams
			ang := (float64(b) + float64(t)*2/n) * math.Pi / 4
			for d := r; d < float64(p.W); d++ {
				c.set(int(math.Floor(cx+d*math.Cos(ang))), int(math.Floor(cy+d*math.Sin(ang))), dim(bright[(b+t/2)%8], 0.9))
			}
		}
		c.rect(int(cx), 0, 1, int(cy-r)+1, gray)
		mirrorBall(c, cx, cy, r, t, func(i int) rgb { return []rgb{white, cyan, pink}[i/3%3] })
		a.add(c, 110)
	}
	return a.s
}

func nyBalloonsShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	cols := []rgb{red, blue, purple, {0, 140, 0}}
	bw := 7 * sc
	step := min(8*sc, p.W/4)
	x0 := (p.W - 3*step - bw) / 2
	const rise = 10
	draw := func(ys [4]int) *canvas {
		c := a.canvas()
		for i := range ys {
			x := x0 + i*step
			c.draw(balloonArt[:7], x, ys[i], sc, cols[i])
			c.line(x+3*sc, ys[i]+7*sc, x+3*sc, ys[i]+11*sc, 1, dim(white, 0.5))
			// plain colour behind the digit
			c.rect(x+2*sc, ys[i]+sc, 3*sc, 5*sc, cols[i])
			c.block(x+sc, ys[i]+2*sc, sc, cols[i])
			c.block(x+sc, ys[i]+3*sc, sc, cols[i])
			c.miniText(newYear[i:i+1], x+2*sc, ys[i]+sc, sc, solid(white))
		}
		return c
	}
	rest := max(0, (p.H-11*sc)/2)
	at := func(i, t int) int {
		k := min(max(t-i*2, 0), rise)
		return p.H - (p.H-rest)*k/rise
	}
	for t := 1; t <= rise+6; t++ {
		a.add(draw([4]int{at(0, t), at(1, t), at(2, t), at(3, t)}), 90)
	}
	for t := 0; t < 8; t++ { // bobbing
		var ys [4]int
		for i := range ys {
			ys[i] = rest + []int{0, 1, 0, -1}[(t+i)%4]*sc
		}
		a.add(draw(ys), 220)
	}
	for t := 1; t <= 7; t++ { // and away
		y := rest - (rest+12*sc)*t/7
		a.add(draw([4]int{y, y, y, y}), 90)
	}
	return a.s
}

func nyBlowerShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	r := min(float64(p.H)*0.42, float64(p.W)*0.22)
	cx, cy := r+float64(sc), float64(p.H)/2
	mx, my := int(cx+r*0.75), int(cy+r*0.3)
	full := p.W - mx - 3*sc
	seq := []int{0, 2, 5, 8, 10, 10, 10, 8, 5, 2, 0, 0}
	for t, k := range seq {
		c := a.canvas()
		c.disc(cx, cy, r, yellow)
		s := max(1, sc)
		c.rect(int(cx), int(cy-r*0.4), s, 2*s, black)
		c.rect(int(cx+r*0.5), int(cy-r*0.4), s, 2*s, black)
		if k >= 8 { // cheeks puffed
			c.block(int(cx+r*0.3), int(cy+r*0.2), 2*s, pink)
		}
		l := full * k / 10
		for x := 0; x < l+2*sc; x++ {
			c.rect(mx+x, my-sc/2, 1, 2*sc, []rgb{magenta, cyan}[x/(2*sc)%2])
		}
		if k < 10 { // the curl
			c.ring(float64(mx+l+2*sc), float64(my)-1.2*float64(sc), 1.8*float64(sc), magenta)
		} else {
			for i := 0; i < 5; i++ {
				c.block(p.W-(2+(i*3+t)%8)*sc, (i*3+t*2)%max(1, my-sc), sc, bright[(i+t)%8])
			}
		}
		ms := 90
		if k == 0 {
			ms = 350
		} else if k == 10 {
			ms = 200
		}
		a.add(c, ms)
	}
	return a.s
}

func nySunriseShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	horizon := p.H * 3 / 4
	r := float64(p.H) * 0.26
	cx := float64(p.W) / 2
	const n = 22
	for t := 0; t < n; t++ {
		c := a.canvas()
		up := math.Min(1, float64(t)/14)
		cy := float64(horizon) + r - up*(r*2+float64(p.H)*0.1)
		for y := 0; y < horizon; y++ {
			k := float64(y) / float64(horizon)
			sky := rgb{uint8(110 * up * k), uint8(35 * up * k), uint8(60 * (1 - up*k))}
			c.rect(0, y, p.W, 1, sky)
		}
		if up > 0.5 {
			for i := 0; i < 12; i++ {
				ang := (float64(i) + float64(t%2)/2) * math.Pi / 6
				for d := r + 1.5; d < r+1.5+(up-0.4)*r*3; d++ {
					x, y := int(math.Floor(cx+d*math.Cos(ang))), int(math.Floor(cy+d*math.Sin(ang)))
					if y < horizon {
						c.set(x, y, orange)
					}
				}
			}
		}
		c.disc(cx, cy, r, yellow)
		c.rect(0, horizon, p.W, p.H-horizon, rgb{0, 30, 130})
		for y := horizon; y < p.H; y += sc { // glitter on the sea
			w := int(up*r) + (y+t)%3
			for x := int(cx) - w; x <= int(cx)+w; x++ {
				if (x+y*2+t)%3 == 0 {
					c.set(x, y, gold)
				}
			}
		}
		ms := 130
		if t == n-1 {
			ms = 900
		}
		a.add(c, ms)
	}
	return a.s
}

// --- banners ---

func nyHappyBanner(p Params) Show {
	return newBanner(p).art(popperArt, black).text("HAPPY NEW YEAR", rainbowX).text(newYear+"!", solid4(yellow)).
		art(starArt, yellow).show(func(c *canvas) { sprinkle(c, 14, bright, 301) })
}

func nyNameBanner(p Params) Show {
	who := "EVERYONE!"
	if p.Name != "" {
		who = p.Name + "!"
	}
	return newBanner(p).art(balloonArt, magenta).words("HAPPY NEW YEAR", cyan, magenta, green).text(who, rainbowX).
		art(balloonArt, cyan).show(nil)
}

func nyByeBanner(p Params) Show {
	return newBanner(p).text("BYE BYE "+oldYear, solid4(rgb{90, 90, 140})).art(heartSmall, red).
		text("HELLO "+newYear+"!", rainbowX).art(starArt, yellow).show(nil)
}

func nyCheersBanner(p Params) Show {
	return newBanner(p).art(fluteArt, black).text("CHEERS TO "+newYear+"!", solid4(gold)).art(fluteArt, black).
		show(func(c *canvas) { sprinkle(c, 16, []rgb{gold, white, yellow}, 303) })
}

func nyMyYearBanner(p Params) Show {
	msg := newYear + " IS MY YEAR!"
	if p.Name != "" {
		msg = newYear + " IS " + p.Name + "'S YEAR!"
	}
	return newBanner(p).art(crownArt, black).words(msg, yellow, white, magenta, cyan).art(crownArt, black).show(nil)
}

func nyLanguagesBanner(p Params) Show {
	return newBanner(p).text("HAPPY NEW YEAR!", solid4(cyan)).art(starArt, yellow).
		text("FELIZ AÑO NUEVO!", solid4(orange)).art(starArt, yellow).
		text("BONNE ANNÉE!", solid4(magenta)).art(starArt, yellow).
		text("FROHES NEUES JAHR!", solid4(green)).art(starArt, yellow).
		text("BUON ANNO!", solid4(red)).show(nil)
}

func nyResolutionBanner(p Params) Show {
	return newBanner(p).text("MY "+newYear+" RESOLUTION:", solid4(cyan)).text("MORE CAKE!", solid4(pink)).cake().show(nil)
}

func nyUpdateBanner(p Params) Show {
	return newBanner(p).art(diskArt, black).text(newYear+" INSTALLED!", solid4(green)).
		text("NO BUGS FOUND", solid4(yellow)).art(diskArt, black).show(nil)
}

func nyKissBanner(p Params) Show {
	return newBanner(p).art(lipsArt, red).text("MIDNIGHT KISS?", solid4(pink)).art(lipsArt, red).
		show(func(c *canvas) { sprinkle(c, 35, []rgb{pink, red}, 307) })
}

func nyRockBanner(p Params) Show {
	return newBanner(p).art(noteArt, yellow).words("LET'S ROCK "+newYear+"!", red, orange, yellow).art(noteArt, red).
		show(nil)
}
