package party

import "math"

// 20 more New Year animations (added in 1.7).

var moreNewYearPresets = []Preset{
	{"nydigital", "⏰", "23:59 to 00:00", false, NewYear, nyDigitalShow},
	{"nyslot", "🎰", "Slot machine", false, NewYear, nySlotShow},
	{"nysparkler", "🎇", "Sparkler writes " + newYear, false, NewYear, nySparklerShow},
	{"nybounce", "🏀", "Bouncing digits", false, NewYear, nyBounceShow},
	{"nypixels", "🧩", "Pixels fly together", false, NewYear, nyPixelsShow},
	{"nymatrix", "👾", "Code rain", false, NewYear, nyCodeRainShow},
	{"nytrain", "🚂", "New Year train", false, NewYear, nyTrainShow},
	{"nytow", "🚗", "Tow " + oldYear + " away", false, NewYear, nyTowShow},
	{"nygift", "🎁", "Gift of " + newYear, false, NewYear, nyGiftShow},
	{"nysnow", "❄️", "Snowy " + newYear, false, NewYear, nySnowShow},
	{"nylanterns", "🏮", "Sky lanterns", false, NewYear, nyLanternsShow},
	{"nyshooting", "🌠", "Shooting stars", false, NewYear, nyShootingShow},
	{"nycoins", "🪙", "Lucky coins", false, NewYear, nyCoinsShow},
	{"nyclover", "🍀", "Lucky clover", false, NewYear, nyCloverShow},
	{"nydancers", "🕺", "Dance floor", false, NewYear, nyDancersShow},
	{"nydj", "🎧", "DJ bars " + newYear, false, NewYear, nyDJShow},
	{"nywave", "🌊", "Wavy " + newYear, false, NewYear, nyWaveShow},
	{"nytunnel", "🌀", "Rainbow tunnel", false, NewYear, nyTunnelShow},
	{"nypulse", "💓", "Heartbeat line", false, NewYear, nyPulseShow},
	{"nyhearts", "💞", "Two hearts meet", false, NewYear, nyHeartsShow},
}

var (
	locoArt = sprite{
		"......KK.",
		"RRRR..KK.",
		"RCCR..RR.",
		"RCCRRRRRR",
		"RRRRRRRRR",
		"RRRRRRRRR",
		".W..W..W.",
	}
	carArt = sprite{ // drives right
		"...RRRR...",
		"..RCCRCR..",
		"RRRRRRRRRR",
		"RRRRRRRRRY",
		".KK....KK.",
	}
	lanternArt = sprite{
		".OOO.",
		"OYYYO",
		"OYWYO",
		"OYWYO",
		".OYO.",
	}
	coinArt = []sprite{ // turning
		{".YYYY.", "YYWWYY", "YWYYYY", "YYYYWY", "YYWWYY", ".YYYY."},
		{"..YY..", ".YWWY.", ".YWYY.", ".YYWY.", ".YWWY.", "..YY.."},
		{"..Y...", "..Y...", "..Y...", "..Y...", "..Y...", "..Y..."},
		{"..YY..", ".YWWY.", ".YWYY.", ".YYWY.", ".YWWY.", "..YY.."},
	}
	cloverArt = sprite{
		"..GG.GG..",
		".GGGGGGG.",
		".GGGGGGG.",
		"..GGGGG..",
		".GGGGGGG.",
		".GGGGGGG.",
		"..GG.GG..",
		"....G....",
		"...G.....",
		"...G.....",
	}
	dancerArt = []sprite{
		{"X.WW.X", "X.WW.X", ".XXXX.", "..XX..", "..XX..", ".X..X.", "X...X.", "X...X."},
		{"..WW..", "..WW..", "XXXXXX", "..XX..", "..XX..", "..XX..", "..X.X.", "..X.X."},
		{"..WW.X", "..WW.X", ".XXXX.", "X.XX..", "X.XX..", ".X..X.", ".X...X", ".X...X"},
		{"..WW..", "..WW..", "XXXXXX", "..XX..", "..XX..", "..XX..", ".X.X..", ".X.X.."},
	}
)

// digits is where the big year sits: scale, left and top.
func (a *anim) digits() (k, x0, y0 int) {
	k = fitScale(newYear, a.p.W, a.p.H)
	return k, (a.p.W - miniWidth(newYear, k)) / 2, (a.p.H - 5*k) / 2
}

// yearDots lists the lit LEDs of the big year.
func (a *anim) yearDots() [][2]int {
	m := a.canvas()
	m.year(flat(white))
	var dots [][2]int
	for x := 0; x < m.w; x++ {
		for y := 0; y < m.h; y++ {
			if m.get(x, y) != black {
				dots = append(dots, [2]int{x, y})
			}
		}
	}
	return dots
}

func nyDigitalShow(p Params) Show {
	a := newAnim(p)
	k := max(1, min(p.W/16, (p.H-2)/5))
	x0, y0 := (p.W-16*k)/2, (p.H-5*k)/2
	draw := func(h, m string, colon bool, col rgb) *canvas {
		c := a.canvas()
		c.miniText(h, x0, y0, k, solid(col))
		c.miniText(m, x0+9*k, y0, k, solid(col))
		if colon {
			c.block(x0+7*k+k/2, y0+k, k, white)
			c.block(x0+7*k+k/2, y0+3*k, k, white)
		}
		return c
	}
	for i := 0; i < 8; i++ {
		a.add(draw("23", "59", i%2 == 0, red), 500)
	}
	for i := 0; i < 8; i++ {
		a.add(draw("00", "00", true, []rgb{green, dim(green, 0.15)}[i%2]), 250)
	}
	a.finale(14, 170, 401)
	return a.s
}

func nySlotShow(p Params) Show {
	a := newAnim(p)
	k, x0, y0 := a.digits()
	const n = 20
	for t := 0; t < n; t++ {
		c := a.canvas()
		for i := 0; i < 4; i++ {
			x, stop := x0+i*4*k, 4+i*5
			reel := newCanvas(3*k, 5*k)
			if t >= stop {
				reel.miniText(newYear[i:i+1], 0, 0, k, solid(yellow))
			} else {
				off := (t * 5 * k / 2) % (6 * k)
				d := "3816495072"
				j := (t*5/12 + i*3) % 10
				reel.miniText(d[j:j+1], 0, off, k, solid(dim(white, 0.7)))
				reel.miniText(d[(j+1)%10:(j+1)%10+1], 0, off-6*k, k, solid(dim(white, 0.7)))
			}
			for yy := 0; yy < reel.h; yy++ {
				for xx := 0; xx < reel.w; xx++ {
					c.set(x+xx, y0+yy, reel.get(xx, yy))
				}
			}
		}
		for x := 0; x < p.W; x += 2 {
			col := []rgb{red, yellow}[(x/2+t)%2]
			c.set(x, 0, col)
			c.set(x, p.H-1, col)
		}
		a.add(c, 110)
	}
	for f := 0; f < 10; f++ { // jackpot
		c := a.canvas()
		for x := 0; x < p.W; x++ {
			col := bright[(x/2+f)%8]
			c.set(x, 0, col)
			c.set(x, p.H-1, col)
		}
		c.year(flat([]rgb{yellow, white}[f%2]))
		a.add(c, 200)
	}
	return a.s
}

func nySparklerShow(p Params) Show {
	a := newAnim(p)
	k, x0, y0 := a.digits()
	// pen strokes for 2, 0, 2, 7 on the 3×5 grid
	two := [][2]int{{0, 0}, {1, 0}, {2, 1}, {1, 2}, {0, 3}, {0, 4}, {1, 4}, {2, 4}}
	zero := [][2]int{{0, 0}, {1, 0}, {2, 0}, {2, 1}, {2, 2}, {2, 3}, {2, 4}, {1, 4}, {0, 4}, {0, 3}, {0, 2}, {0, 1}}
	seven := [][2]int{{0, 0}, {1, 0}, {2, 0}, {2, 1}, {1, 2}, {1, 3}, {1, 4}}
	var path [][2]int
	for i, d := range newYear {
		stroke := two
		switch d {
		case '0':
			stroke = zero
		case '7':
			stroke = seven
		case '2':
		default: // another year: go through the digit's cells in reading order
			stroke = nil
			for y, row := range mini[d] {
				for x := range row {
					if row[x] == 'X' {
						stroke = append(stroke, [2]int{x, y})
					}
				}
			}
		}
		for _, q := range stroke {
			path = append(path, [2]int{x0 + (i*4+q[0])*k, y0 + q[1]*k})
		}
	}
	r := rng(409)
	const n = 22
	for t := 1; t <= n; t++ {
		c := a.canvas()
		done := len(path) * t / n
		for i, q := range path[:done] {
			c.block(q[0], q[1], k, []rgb{gold, yellow}[(i+t)%2])
		}
		tip := path[done-1]
		for i := 0; i < 12; i++ {
			ang := float64(r.n(360)) * math.Pi / 180
			l := float64(1+r.n(5)) * float64(a.sc)
			c.set(tip[0]+int(l*math.Cos(ang)), tip[1]+int(l*math.Sin(ang)), []rgb{white, yellow, orange}[r.n(3)])
		}
		c.block(tip[0], tip[1], k, white)
		a.add(c, 100)
	}
	for f := 0; f < 8; f++ {
		c := a.canvas()
		c.year(func(x, y int) rgb {
			if r.n(6) == 0 {
				return white
			}
			return gold
		})
		a.add(c, 160)
	}
	return a.s
}

func nyBounceShow(p Params) Show {
	a := newAnim(p)
	k, x0, y0 := a.digits()
	cols := []rgb{red, yellow, green, cyan}
	fall := float64(y0 + 5*k)
	height := func(t int) float64 { // above the resting place
		switch {
		case t < 0:
			return fall
		case t <= 4:
			return fall * (1 - float64(t*t)/16)
		case t <= 10:
			u := float64(t-7) / 3
			return fall * 0.4 * (1 - u*u)
		case t <= 14:
			u := float64(t-12) / 2
			return fall * 0.15 * (1 - u*u)
		}
		return 0
	}
	for t := 0; t < 27; t++ {
		c := a.canvas()
		for i := 0; i < 4; i++ {
			c.miniText(newYear[i:i+1], x0+i*4*k, y0-int(math.Round(height(t-i*4))), k, solid(cols[i]))
		}
		ms := 70
		if t == 26 {
			ms = 1200
		}
		a.add(c, ms)
	}
	return a.s
}

func nyPixelsShow(p Params) Show {
	a := newAnim(p)
	dots := a.yearDots()
	r := rng(419)
	from := make([][2]int, len(dots))
	for i := range from {
		from[i] = [2]int{r.n(p.W), r.n(p.H)}
	}
	frame := func(u float64) *canvas {
		u = u * u * (3 - 2*u)
		c := a.canvas()
		for i, d := range dots {
			x := float64(from[i][0]) + float64(d[0]-from[i][0])*u
			y := float64(from[i][1]) + float64(d[1]-from[i][1])*u
			c.set(int(math.Round(x)), int(math.Round(y)), hue(float64(d[0])/float64(p.W)))
		}
		return c
	}
	const n = 13
	for t := 0; t <= n; t++ {
		a.add(frame(float64(t)/n), 90)
	}
	a.s.Delays[n] = 1500
	for t := n - 1; t > 0; t-- {
		a.add(frame(float64(t)/n), 70)
	}
	return a.s
}

func nyCodeRainShow(p Params) Show {
	a := newAnim(p)
	r := rng(421)
	type col struct{ off, v, l int }
	cs := make([]col, p.W)
	for i := range cs {
		cs[i] = col{r.n(p.H * 2), 1 + r.n(2), p.H/4 + r.n(p.H/3)}
	}
	const n = 28
	span := p.H * 7 / 4
	for t := 0; t < n; t++ {
		c := a.canvas()
		for x, d := range cs {
			head := (d.off + t*d.v*span/n*2) % span
			for j := 0; j < d.l; j++ {
				if (x*7+(head-j)*5)%4 == 0 {
					continue
				}
				gc := dim(green, 0.8*(1-float64(j)/float64(d.l)))
				if j == 0 {
					gc = rgb{200, 255, 200}
				}
				c.set(x, head-j, gc)
			}
		}
		if t >= 8 { // the year comes through
			u := math.Min(1, float64(t-8)/8)
			if u == 1 {
				c.clearYear()
			}
			c.year(func(x, y int) rgb {
				if float64((x*13+y*29)%17)/17 < u {
					return rgb{140, 255, 140}
				}
				return black
			})
		}
		ms := 90
		if t == n-1 {
			ms = 1000
		}
		a.add(c, ms)
	}
	return a.s
}

func nyTrainShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	base := p.H - 2*sc
	wagon := 7 * sc
	cols := []rgb{blue, purple, {0, 130, 0}, magenta}
	total := locoArt.w()*sc + 4*(wagon+sc)
	const n = 32
	for t := 0; t < n; t++ {
		c := a.canvas()
		for x := 0; x < p.W; x++ { // track
			c.rect(x, p.H-sc, 1, sc, dim(brown, []float64{1, 0.4}[x/sc%2]))
		}
		nose := (p.W + total + 2*sc) * (t + 1) / n
		lx := nose - locoArt.w()*sc
		ly := base - locoArt.h()*sc + sc
		c.draw(locoArt, lx, ly, sc, black)
		for j := 0; j < 3; j++ { // smoke
			c.block(lx+(6-j*2-t%2)*sc, ly-(j+1)*sc, sc, dim(white, 0.7-0.2*float64(j)))
		}
		for i := 0; i < 4; i++ { // the digits ride in order, so the last one is next to the engine
			x := lx - (4-i)*(wagon+sc)
			top := base - 7*sc
			c.rect(x, top, wagon, 7*sc, cols[i])
			c.rect(x+wagon, base-2*sc, sc, sc, gray)
			c.miniText(newYear[i:i+1], x+2*sc, top+sc, sc, solid(white))
			c.block(x+sc, base, sc, white)
			c.block(x+5*sc, base, sc, white)
		}
		a.add(c, 130)
	}
	return a.s
}

func nyTowShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	tw := miniWidth(oldYear, sc)
	y := p.H - 6*sc
	cw := carArt.w() * sc
	const n = 20
	road := func(c *canvas, t int) {
		for x := 0; x < p.W; x++ {
			if (x/sc+t*2)%6 < 3 {
				c.rect(x, p.H-sc, 1, sc, gray)
			}
		}
	}
	for t := 0; t < n; t++ {
		c := a.canvas()
		road(c, max(0, t-9))
		x := max(0, p.W-tw-3*sc-cw)/2 + max(0, t-9)*(p.W+sc)/(n-10) // the old year, moving once hitched
		cx := x + tw + 3*sc
		if t < 7 { // the car backs in from the right
			cx += (p.W - cx) * (7 - t) / 7
		} else {
			c.line(x+tw, y+3*sc, cx-1, y+3*sc, 1, white)
		}
		c.draw(carArt, cx, y, sc, black)
		c.miniText(oldYear, x, y, sc, solid(dim(white, 0.6)))
		a.add(c, 110)
	}
	a.finale(12, 170, 431)
	return a.s
}

func nyGiftShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	bx, by := (p.W-giftBox.w()*sc)/2, p.H-giftBox.h()*sc
	ly := by - giftLid.h()*sc
	for t := 0; t < 6; t++ {
		c := a.canvas()
		dx := []int{0, -1, 0, 1}[t%4] * sc
		c.draw(giftBox, bx+dx, by, sc, blue)
		c.draw(giftLid, bx+dx, ly, sc, blue)
		a.add(c, 120)
	}
	k, x0, y0 := a.digits()
	r := rng(433)
	for t := 1; t <= 10; t++ {
		c := a.canvas()
		c.draw(giftBox, bx, by+t*sc, sc, blue)
		c.draw(giftLid, bx+t*2*sc, ly-t*2*sc, sc, blue)
		u := float64(t) / 10
		for i := 0; i < 4; i++ { // digits fan out of the box
			x := float64(p.W)/2 - 1.5*float64(k) + (float64(x0+i*4*k)-float64(p.W)/2+1.5*float64(k))*u
			y := float64(by) + float64(y0-by)*u - 3*float64(sc)*math.Sin(u*math.Pi)
			c.miniText(newYear[i:i+1], int(math.Round(x)), int(math.Round(y)), k, solid([]rgb{red, yellow, green, cyan}[i]))
		}
		for i := 0; i < 5; i++ {
			c.set(r.n(p.W), r.n(p.H), bright[r.n(8)])
		}
		a.add(c, 100)
	}
	a.finale(12, 170, 439)
	return a.s
}

func nySnowShow(p Params) Show {
	a := newAnim(p)
	k, x0, y0 := a.digits()
	r := rng(443)
	type flake struct{ x, y, v int }
	fs := make([]flake, p.W*p.H/16)
	for i := range fs {
		fs[i] = flake{r.n(p.W), r.n(p.H), 1 + r.n(2)}
	}
	const n = 32
	for t := 0; t < n; t++ {
		c := a.canvas()
		for i, f := range fs {
			c.set(f.x+[]int{0, 1, 1, 0}[(t/3+i)%4], (f.y+t*f.v*p.H/n)%p.H, dim(white, 0.45+0.25*float64(f.v)))
		}
		c.clearYear()
		c.year(flat(rgb{0, 120, 255}))
		if t >= 8 { // snow settles on top of the digits
			for i, d := range newYear {
				for gx := 0; gx < 3; gx++ {
					for gy := 0; gy < 5; gy++ {
						if mini[d][gy][gx] == 'X' {
							for j := 0; j < k; j++ {
								if (gx*5+j*3+i)%8 < t-8 {
									c.set(x0+(i*4+gx)*k+j, y0+gy*k, white)
								}
							}
							break
						}
					}
				}
			}
			c.rect(0, p.H-1, min(p.W, p.W*(t-7)/16), 1, white)
		}
		a.add(c, 110)
	}
	return a.s
}

func nyLanternsShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	count := max(3, p.W/8)
	cycle := p.H + 6*sc
	const n = 24
	r := rng(449)
	type st struct{ x, y int }
	stars := make([]st, p.W*p.H/50)
	for i := range stars {
		stars[i] = st{r.n(p.W), r.n(p.H)}
	}
	for t := 0; t < n; t++ {
		c := a.canvas()
		for i, s := range stars {
			c.set(s.x, s.y, dim(white, []float64{0.2, 0.4, 0.7, 0.4}[(t/2+i)%4]))
		}
		for i := 0; i < count; i++ {
			y := p.H - (t*cycle/n+i*cycle*3/(count+1))%cycle
			x := i*p.W/count + (p.W/count-5*sc)/2 + int(math.Round(math.Sin(float64(t)*2*math.Pi/n+float64(i)*2)))*sc
			c.draw(lanternArt, x, y, sc, black)
			if (t+i)%2 == 0 {
				c.block(x+2*sc, y+3*sc, sc, orange)
			}
		}
		a.add(c, 130)
	}
	return a.s
}

func nyShootingShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	r := rng(457)
	type st struct{ x, y int }
	stars := make([]st, p.W*p.H/30)
	for i := range stars {
		stars[i] = st{r.n(p.W), r.n(p.H)}
	}
	const n = 24
	for t := 0; t < n; t++ {
		c := a.canvas()
		for i, s := range stars {
			c.set(s.x, s.y, dim([]rgb{white, cyan, yellow}[i%3], []float64{0.15, 0.3, 0.6, 0.3}[(t/2+i)%4]))
		}
		for m := 0; m < 4; m++ {
			lt := (t + m*6) % n
			if lt > 11 {
				continue
			}
			hx := p.W*(m*3%5)/6 + lt*3*sc
			hy := lt*3*sc/2 - 2*sc
			for j := 7; j >= 0; j-- {
				c.block(hx-j*sc, hy-j*sc/2, sc+1, dim([]rgb{yellow, cyan, white, pink}[m], 1-float64(j)/8))
			}
			c.block(hx, hy, sc+1, white)
		}
		a.add(c, 80)
	}
	a.finale(8, 180, 461)
	return a.s
}

func nyCoinsShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	lanes := max(2, p.W/(8*sc))
	cycle := p.H + 6*sc
	const n = 20
	for t := 0; t < n; t++ {
		c := a.canvas()
		for i := 0; i < lanes; i++ {
			for h := 0; h < 2; h++ {
				y := (t*cycle/n+i*cycle*3/7+h*cycle/2)%cycle - 6*sc
				c.draw(coinArt[(t/2+i+h)%4], i*p.W/lanes+(p.W/lanes-6*sc)/2, y, sc, black)
			}
		}
		a.add(c, 90)
	}
	for f := 0; f < 10; f++ {
		c := a.canvas()
		c.year(func(x, y int) rgb {
			if (x+y+f*3)%12 < 2 {
				return white
			}
			return gold
		})
		a.add(c, 150)
	}
	return a.s
}

func nyCloverShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	cx, cy := (p.W-cloverArt.w()*sc)/2, (p.H-cloverArt.h()*sc)/2
	for t := 1; t <= 10; t++ { // grows from the stem up
		c := a.canvas()
		rows := cloverArt.h() * t / 10
		c.draw(cloverArt[cloverArt.h()-rows:], cx, cy+(cloverArt.h()-rows)*sc, sc, black)
		a.add(c, 100)
	}
	for t := 0; t < 10; t++ {
		c := a.canvas()
		c.draw(cloverArt, cx, cy, sc, black)
		for y := 0; y < p.H; y++ { // a glint
			x := cx + t*2*sc - (y-cy)/2
			if c.get(x, y) == green {
				c.set(x, y, rgb{200, 255, 120})
			}
		}
		if p.W >= 30*sc {
			c.miniText("GO", (cx-7*sc)/2, cy, sc, solid(yellow))
			c.miniText("OD", (cx-7*sc)/2, cy+6*sc, sc, solid(yellow))
			rx := cx + cloverArt.w()*sc + (p.W-cx-cloverArt.w()*sc-7*sc)/2
			c.miniText("LU", rx, cy, sc, solid(yellow))
			c.miniText("CK", rx, cy+6*sc, sc, solid(yellow))
		}
		a.add(c, 150)
	}
	a.finale(10, 170, 463)
	return a.s
}

func nyDancersShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	count := max(1, p.W/(8*sc))
	cols := []rgb{magenta, cyan, yellow, green, orange, pink}
	for t := 0; t < 16; t++ {
		c := a.canvas()
		floor := p.H - 2*sc
		for x := 0; x < p.W; x += 2 * sc {
			c.rect(x, floor, 2*sc, 2*sc, dim(bright[(x/(2*sc)*3+t/2)%8], 0.6))
		}
		for i := 0; i < count; i++ {
			pose := (t/2 + i) % 4
			hop := 0
			if pose%2 == 0 {
				hop = sc
			}
			c.draw(dancerArt[pose], i*p.W/count+(p.W/count-6*sc)/2, floor-8*sc-hop, sc, cols[(i+t/8)%len(cols)])
		}
		for i := 0; i < p.W/6; i++ { // lights overhead
			x := (i*6 + t*3) % p.W
			c.rect(x, 0, sc, sc, bright[(i+t/2)%8])
		}
		a.add(c, 140)
	}
	return a.s
}

func nyDJShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	room := p.H - 6*sc // the bars dance under the year
	for t := 0; t < 24; t++ {
		c := a.canvas()
		for x := 0; x < p.W; x += 3 * sc {
			i := float64(x / (3 * sc))
			lvl := 0.15 + 0.85*math.Abs(math.Sin(float64(t)*math.Pi/6+i*0.8))*(0.7+0.3*math.Sin(i*2.1+float64(t)*math.Pi/12))
			for y := p.H - int(lvl*float64(room)); y < p.H; y++ {
				c.rect(x, y, 2*sc, 1, hue(float64(p.H-y)/float64(room)*0.8+0.33))
			}
		}
		c.centred(newYear, 0, sc, flat([]rgb{yellow, white, white}[t%6/2])) // yellow on the beat
		a.add(c, 90)
	}
	return a.s
}

func nyWaveShow(p Params) Show {
	a := newAnim(p)
	dots := a.yearDots()
	const n = 20
	amp := float64(p.H) / 7
	for t := 0; t < n; t++ {
		c := a.canvas()
		for _, d := range dots {
			ph := 2 * math.Pi * (float64(d[0])/float64(p.W) - float64(t)/n)
			c.set(d[0], d[1]+int(math.Round(amp*math.Sin(ph))), hue(float64(d[0])/float64(p.W)+float64(t)/n))
		}
		a.add(c, 90)
	}
	return a.s
}

func nyTunnelShow(p Params) Show {
	a := newAnim(p)
	const n = 20
	ring := 5 * float64(a.sc)
	for t := 0; t < n; t++ {
		c := a.canvas()
		for y := 0; y < p.H; y++ {
			for x := 0; x < p.W; x++ {
				dx, dy := float64(x)+0.5-float64(p.W)/2, (float64(y)+0.5-float64(p.H)/2)*1.4
				d := math.Sqrt(dx*dx+dy*dy)/ring - float64(t)*4/n
				if d-math.Floor(d) < 0.45 {
					c.set(x, y, dim(hue(math.Floor(d)/4), 0.8))
				}
			}
		}
		if t >= n/2 {
			c.clearYear()
			c.year(flat(white))
		}
		a.add(c, 90)
	}
	return a.s
}

func nyPulseShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	mid := p.H / 2
	line := func(x int) int { // two beats across the panel
		u := math.Mod(float64(x)/float64(p.W)*2, 1)
		h := float64(p.H) * 0.45
		switch {
		case u > 0.40 && u <= 0.50:
			return mid - int(h*(u-0.40)/0.10)
		case u > 0.50 && u <= 0.65:
			return mid - int(h-(h*1.7)*(u-0.50)/0.15)
		case u > 0.65 && u <= 0.72:
			return mid + int(h*0.7*(0.72-u)/0.07)
		}
		return mid
	}
	const n = 16
	for t := 1; t <= n; t++ {
		c := a.canvas()
		head := p.W * t / n
		for x := 0; x < head; x++ {
			c.line(x, line(max(0, x-1)), x, line(x), 1, green)
		}
		c.block(head-1, line(head-1), sc, white)
		a.add(c, 90)
	}
	for f := 0; f < 8; f++ {
		c := a.canvas()
		if f < 4 {
			drawHeart(c, float64(p.W)/2, float64(p.H)*0.47, float64(p.H)*[]float64{0.3, 0.44}[f%2], red)
		} else {
			c.year(flat([]rgb{red, pink}[f%2]))
		}
		a.add(c, 260)
	}
	return a.s
}

func nyHeartsShow(p Params) Show {
	a := newAnim(p)
	cx, cy := float64(p.W)/2, float64(p.H)*0.47
	small := float64(p.H) * 0.26
	start := float64(p.W)/2 - small
	const n = 10
	for t := 0; t <= n; t++ {
		c := a.canvas()
		d := start * (1 - float64(t)/n)
		bob := math.Sin(float64(t)*1.5) * float64(a.sc)
		drawHeart(c, cx-d, cy+bob, small, red)
		drawHeart(c, cx+d, cy-bob, small, magenta)
		a.add(c, 110)
	}
	bits := newPieces(cx, cy, 22, 1.7*float64(a.sc), 467)
	for i := range bits.cols {
		bits.cols[i] = []rgb{pink, white, red}[i%3]
	}
	for t := 0; t < 10; t++ {
		c := a.canvas()
		bits.draw(c, t, a.sc)
		drawHeart(c, cx, cy, float64(p.H)*[]float64{0.44, 0.38}[t/2%2], red)
		a.add(c, 110)
	}
	for f := 0; f < 8; f++ {
		c := a.canvas()
		c.year(func(x, _ int) rgb { return []rgb{red, pink, magenta}[(x/3+f)%3] })
		a.add(c, 170)
	}
	return a.s
}
