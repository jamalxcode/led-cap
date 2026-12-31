// Package party has ready-made birthday and New Year shows for the cap: animations drawn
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

// Params personalise the shows. Name and Age may be empty.
type Params struct {
	Name, Age string
	W, H      int // panel size in LEDs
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
	Occasion        Occasion
	build           func(p Params) Show
}

// Occasion groups the shows in the apps.
type Occasion int

const (
	Birthday Occasion = iota
	NewYear
)

// Occasions are their names, in order.
var Occasions = []string{"Birthday", "New Year " + newYear}

// For lists the shows for one occasion.
func For(o Occasion) []Preset {
	var out []Preset
	for _, p := range Presets {
		if p.Occasion == o {
			out = append(out, p)
		}
	}
	return out
}

// Find lists the shows whose title contains every word of query, in any occasion.
func Find(query string) []Preset {
	var out []Preset
	words := strings.Fields(strings.ToLower(query))
	for _, p := range Presets {
		t := strings.ToLower(p.Title + " " + p.ID + " " + Occasions[p.Occasion])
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

// Presets are all the shows: 45 for birthdays, then 50 for New Year.
var Presets = slices.Concat(birthdayPresets, newYearPresets, moreNewYearPresets)

var birthdayPresets = []Preset{
	{"cake", "🎂", "Birthday cake", false, Birthday, cakeShow},
	{"blowout", "🕯️", "Blow out the candles", false, Birthday, blowoutShow},
	{"balloons", "🎈", "Balloons", false, Birthday, balloonsShow},
	{"confetti", "🎊", "Confetti", false, Birthday, confettiShow},
	{"fireworks", "🎆", "Fireworks", false, Birthday, fireworksShow},
	{"gift", "🎁", "Surprise gift", false, Birthday, giftShow},
	{"heart", "❤️", "Heartbeat", false, Birthday, heartShow},
	{"age", "✨", "Age in lights", false, Birthday, ageShow},
	{"countdown", "⏱️", "Countdown 5…1", false, Birthday, countdownShow},
	{"rainbow", "🌈", "Rainbow waves", false, Birthday, rainbowShow},
	{"popper", "🎉", "Party popper", false, Birthday, popperShow},
	{"stars", "🌟", "Starry night", false, Birthday, starsShow},
	{"disco", "🪩", "Disco floor", false, Birthday, discoShow},
	{"smiley", "😉", "Winking smiley", false, Birthday, smileyShow},
	{"cupcake", "🧁", "Cupcake", false, Birthday, cupcakeShow},
	{"music", "🎵", "Dance bars", false, Birthday, musicShow},
	{"card", "💌", "Happy Birthday card", false, Birthday, cardShow},
	{"pinata", "🪅", "Piñata", false, Birthday, pinataShow},
	{"candles", "🔢", "Age candles", false, Birthday, ageCandlesShow},
	{"bubbles", "🫧", "Bubbles", false, Birthday, bubblesShow},
	{"hat", "🥳", "Party hat", false, Birthday, partyHatShow},
	{"sparkler", "🎇", "Sparklers", false, Birthday, sparklerShow},
	{"giftrain", "🎀", "Raining presents", false, Birthday, giftRainShow},
	{"lights", "💡", "Party lights", false, Birthday, lightsShow},
	{"spotlight", "🔦", "Spotlight on name", false, Birthday, spotlightShow},
	{"icecream", "🍦", "Ice cream stack", false, Birthday, iceCreamShow},
	{"pop", "💥", "Balloon pop", false, Birthday, balloonPopShow},
	{"hearts", "💕", "Raining hearts", false, Birthday, heartRainShow},
	{"rocket", "🚀", "Rocket ride", false, Birthday, rocketShow},
	{"marquee", "🎪", "Name in lights", false, Birthday, marqueeShow},
	{"hbd", "🎂", "Happy Birthday + name", true, Birthday, hbdBanner},
	{"turning", "🎈", "Name is age!", true, Birthday, turningBanner},
	{"wish", "⭐", "Make a wish", true, Birthday, wishBanner},
	{"party", "🎉", "Let's party!", true, Birthday, partyBanner},
	{"hooray", "🙌", "Hip hip hooray!", true, Birthday, hoorayBanner},
	{"royal", "👑", "Birthday royalty", true, Birthday, royalBanner},
	{"caketime", "🧁", "Cake time!", true, Birthday, cakeTimeBanner},
	{"thanks", "💖", "Thanks for coming", true, Birthday, thanksBanner},
	{"bestday", "🏆", "Best day ever!", true, Birthday, bestDayBanner},
	{"levelup", "🎮", "Level up!", true, Birthday, levelUpBanner},
	{"awesome", "😎", "Another year of awesome", true, Birthday, awesomeBanner},
	{"noise", "📣", "Make some noise!", true, Birthday, noiseBanner},
	{"languages", "🌍", "Happy Birthday in 5 languages", true, Birthday, languagesBanner},
	{"crew", "👯", "Party crew", true, Birthday, crewBanner},
	{"keepcalm", "🍰", "Keep calm and eat cake", true, Birthday, keepCalmBanner},
}

// Build makes the show with the given ID.
func Build(id string, p Params) (Show, error) {
	if p.H < 8 || p.H%8 != 0 || p.W < 8 {
		return Show{}, fmt.Errorf("panel %d×%d: height must be 8, 16, 24… and width at least 8", p.W, p.H)
	}
	p.Name = strings.ToUpper(strings.TrimSpace(p.Name))
	p.Age = strings.TrimSpace(p.Age)
	for _, s := range Presets {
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

// drawCake draws the cake standing on the bottom edge, centred at cx.
// t animates the flames; lit=false leaves smoking wicks (smoke = frames since blown out).
func drawCake(c *canvas, cx, sc, t int, lit bool, smoke int) {
	x := cx - cakeArt.w()*sc/2
	y := c.h - cakeArt.h()*sc
	c.draw(cakeArt, x, y, sc, black)
	for i, k := range candleX {
		fx := x + k*sc
		if lit {
			sway := []int{0, 0, -1, 0, 1, 0}[(t+i*2)%6]
			tip := yellow
			if (t+i)%3 == 0 {
				tip = white
			}
			c.block(fx, y-sc, sc, orange)
			c.block(fx+sway*sc, y-2*sc, sc, tip)
			continue
		}
		for j := 1; j <= smoke && j <= 4; j++ {
			wob := []int{0, 1, 0, -1}[(j+i+smoke)%4]
			c.block(fx+wob*sc, y-j*sc, sc, dim(gray, 1-float64(smoke-j)/5))
		}
	}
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

func cakeShow(p Params) Show {
	a := newAnim(p)
	for t := 0; t < 12; t++ {
		c := a.canvas()
		drawCake(c, p.W/2, a.sc, t, true, 0)
		sideSparkles(c, cakeArt.w()*a.sc, a.sc, t, 7)
		a.add(c, 140)
	}
	return a.s
}

func blowoutShow(p Params) Show {
	a := newAnim(p)
	for t := 0; t < 8; t++ {
		c := a.canvas()
		drawCake(c, p.W/2, a.sc, t, true, 0)
		a.add(c, 150)
	}
	for s := 1; s <= 6; s++ {
		c := a.canvas()
		drawCake(c, p.W/2, a.sc, 0, false, s)
		a.add(c, 160)
	}
	yay := "YAY!"
	sc := 2 * a.sc
	if miniWidth(yay, sc) > p.W {
		sc = a.sc
	}
	r := rng(3)
	for t := 0; t < 6; t++ {
		c := a.canvas()
		for i := 0; i < p.W*p.H/14; i++ {
			c.set(r.n(p.W), r.n(p.H), bright[r.n(len(bright))])
		}
		c.miniText(yay, (p.W-miniWidth(yay, sc))/2, (p.H-5*sc)/2, sc, func(i int) rgb { return bright[(i+t)%len(bright)] })
		ms := 220
		if t == 5 {
			ms = 900
		}
		a.add(c, ms)
	}
	return a.s
}

func balloonsShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	cycle := p.H + balloonArt.h()*sc + sc
	step := max(1, (cycle+27)/28)
	n := cycle / step
	cols := []rgb{red, yellow, cyan, magenta, green, orange, blue}
	count := max(3, p.W/7)
	for t := 0; t < n; t++ {
		c := a.canvas()
		for i := 0; i < count; i++ {
			phase := (i * cycle * 3 / count) % cycle
			y := p.H - (t*step+phase)%cycle
			sway := int(math.Round(math.Sin(float64(t)*2*math.Pi/float64(n)*2 + float64(i))))
			x := i*p.W/count + (p.W/count-balloonArt.w()*sc)/2 + sway*sc
			c.draw(balloonArt, x, y, sc, cols[i%len(cols)])
		}
		a.add(c, 90)
	}
	return a.s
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

func fireworksShow(p Params) Show {
	a := newAnim(p)
	fireworksFrames(a, 24, 90)
	return a.s
}

func giftShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	bw := giftBox.w() * sc
	bx := (p.W - bw) / 2
	by := p.H - giftBox.h()*sc
	ly := by - giftLid.h()*sc
	for t := 0; t < 4; t++ {
		c := a.canvas()
		dx := []int{0, -1, 0, 1}[t] * sc
		c.draw(giftBox, bx+dx, by, sc, magenta)
		c.draw(giftLid, bx+dx, ly, sc, magenta)
		a.add(c, 130)
	}
	for k := 1; k <= 3; k++ {
		c := a.canvas()
		c.draw(giftBox, bx, by, sc, magenta)
		c.draw(giftLid, bx+k*sc, ly-k*sc, sc, magenta)
		a.add(c, 110)
	}
	r := rng(5)
	for k := 0; k < 8; k++ {
		c := a.canvas()
		c.draw(giftBox, bx, by, sc, magenta)
		hy := by - heartSmall.h()*sc*min(k, 3)/3 - min(k, 3)*sc
		c.draw(heartSmall, (p.W-heartSmall.w()*sc)/2, hy, sc, red)
		for i := 0; i < 2+k; i++ {
			x, y := r.n(p.W), r.n(max(1, by))
			if k > 2 {
				c.draw(sparkleArt, x, y, sc, bright[r.n(len(bright))])
			}
		}
		ms := 120
		if k == 7 {
			ms = 1200
		}
		a.add(c, ms)
	}
	return a.s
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

func heartShow(p Params) Show {
	a := newAnim(p)
	big := float64(p.H) * 0.44
	cx, cy := float64(p.W)/2, float64(p.H)*0.47
	beats := []struct {
		k  float64
		ms int
	}{{1, 140}, {0.78, 120}, {1, 140}, {0.72, 650}}
	for _, b := range beats {
		c := a.canvas()
		drawHeart(c, cx, cy, big*b.k, red)
		if b.k == 1 && p.W >= 3*p.H/2 {
			c.draw(sparkleArt, int(cx-big*2)+a.sc, a.sc*2, a.sc, pink)
			c.draw(sparkleArt, int(cx+big*1.6), p.H-a.sc*5, a.sc, pink)
		}
		a.add(c, b.ms)
	}
	return a.s
}

func ageShow(p Params) Show {
	a := newAnim(p)
	label := p.Age
	if label == "" {
		label = "B-DAY"
	}
	t := fitText(label, p.H, p.W-2)
	x0 := (p.W - t.W) / 2
	r := rng(9)
	for f := 0; f < 12; f++ {
		c := a.canvas()
		c.paste(t, x0, 0, func(x int) rgb { return hue(float64(x)/float64(p.W) + float64(f)/12) })
		rr := r
		for i := 0; i < 8; i++ {
			x, y := rr.n(p.W), rr.n(p.H)
			if c.get(x, y) == black && (f+i)%4 == 0 {
				c.set(x, y, white)
			}
		}
		a.add(c, 110)
	}
	return a.s
}

func countdownShow(p Params) Show {
	a := newAnim(p)
	cols := []rgb{red, orange, yellow, green, cyan}
	for i := 5; i >= 1; i-- {
		c := a.canvas()
		t := fitText(fmt.Sprint(i), p.H, p.W)
		c.paste(t, (p.W-t.W)/2, 0, func(int) rgb { return cols[5-i] })
		// a ring of dots that empties as time runs out
		for k := 0; k < i; k++ {
			c.block(k*2*a.sc+a.sc, 0, a.sc, dim(white, 0.5))
		}
		a.add(c, 800)
	}
	fireworksFrames(a, 14, 90)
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

func popperShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	px, py := sc, p.H-popperArt.h()*sc
	tipX, tipY := float64(px+7*sc), float64(py)
	r := rng(21)
	type bit struct {
		vx, vy float64
		c      rgb
	}
	bits := make([]bit, 28)
	for i := range bits {
		bits[i] = bit{0.5 + float64(r.n(100))/45, -(0.6 + float64(r.n(100))/60), bright[r.n(len(bright))]}
	}
	speed := float64(p.W) / 32 * float64(sc) / float64(sc)
	c := a.canvas()
	c.draw(popperArt, px, py, sc, black)
	a.add(c, 700)
	for t := 1; t <= 14; t++ {
		c := a.canvas()
		c.draw(popperArt, px, py, sc, black)
		for i, b := range bits {
			ft := float64(t)
			x := tipX + b.vx*ft*speed*float64(sc)
			y := tipY + (b.vy*ft+0.09*ft*ft)*float64(sc)
			c.block(int(x), int(y), sc, b.c)
			if i%3 == 0 { // streamer
				c.set(int(x-b.vx*float64(sc)), int(y-b.vy*float64(sc)), dim(b.c, 0.5))
			}
		}
		a.add(c, 80)
	}
	return a.s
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

func discoShow(p Params) Show {
	a := newAnim(p)
	tile := 4 * a.sc
	r := rng(33)
	for f := 0; f < 12; f++ {
		c := a.canvas()
		for ty := 0; ty*tile < p.H; ty++ {
			for tx := 0; tx*tile < p.W; tx++ {
				if (tx+ty+f)%3 == 0 {
					continue
				}
				col := bright[(tx*2+ty*3+f)%len(bright)]
				c.rect(tx*tile, ty*tile, tile-1, tile-1, col)
			}
		}
		c.set(r.n(p.W), r.n(p.H), white)
		a.add(c, 220)
	}
	return a.s
}

func smileyShow(p Params) Show {
	a := newAnim(p)
	rad := float64(p.H)/2 - 0.5
	cx, cy := float64(p.W)/2, float64(p.H)/2
	face := func(wink, grin bool) *canvas {
		c := a.canvas()
		for y := 0; y < p.H; y++ {
			for x := 0; x < p.W; x++ {
				dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
				if dx*dx+dy*dy <= rad*rad {
					c.set(x, y, yellow)
				}
			}
		}
		ex, ey := int(rad*0.4), int(cy-rad*0.35)
		s := a.sc
		if wink {
			c.rect(int(cx)-ex-s, ey+s/2, 2*s, max(1, s/2), black)
		} else {
			c.rect(int(cx)-ex-s, ey-s/2, s, 2*s, black)
		}
		c.rect(int(cx)+ex, ey-s/2, s, 2*s, black)
		mw := rad * 0.55
		for x := -mw; x <= mw; x += 0.5 {
			y := cy + rad*0.3 + (1-(x/mw)*(x/mw))*rad*0.25
			c.block(int(cx+x), int(y), s, black)
			if grin {
				for yy := cy + rad*0.3; yy < y; yy++ {
					c.block(int(cx+x), int(yy), s, black)
				}
			}
		}
		if grin {
			c.block(int(cx)-s, int(cy+rad*0.45), 2*s, red)
			c.block(int(cx-rad*0.7), int(cy+rad*0.1), s, pink)
			c.block(int(cx+rad*0.7)-s, int(cy+rad*0.1), s, pink)
		}
		return c
	}
	a.add(face(false, false), 1400)
	a.add(face(true, false), 300)
	a.add(face(false, false), 700)
	a.add(face(false, true), 1000)
	return a.s
}

func cupcakeShow(p Params) Show {
	a := newAnim(p)
	sc := a.sc
	x := (p.W - cupcakeArt.w()*sc) / 2
	y := p.H - cupcakeArt.h()*sc
	sprinkles := []string{"YPL", "PLY", "LYP", "GMC"}
	for t := 0; t < 8; t++ {
		c := a.canvas()
		s := sprinkles[t%len(sprinkles)]
		art := append(sprite(nil), cupcakeArt...)
		for _, row := range []int{3, 5} {
			b := []byte(art[row])
			k := 0
			for i := range b {
				if b[i] != 'W' && b[i] != '.' {
					b[i] = s[k%3]
					k++
				}
			}
			art[row] = string(b)
		}
		c.draw(art, x, y, sc, black)
		cxk := x + 4*sc
		c.block(cxk, y-sc, sc, cyan)
		c.block(cxk, y-2*sc, sc, cyan)
		c.block(cxk, y-3*sc, sc, orange)
		c.block(cxk+[]int{0, -1, 0, 1}[t%4]*sc, y-4*sc, sc, yellow)
		sideSparkles(c, cupcakeArt.w()*sc, sc, t, 13)
		a.add(c, 160)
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

func cardShow(p Params) Show {
	a := newAnim(p)
	top, bottom := "HAPPY", "BIRTHDAY"
	sc := a.sc
	if miniWidth(bottom, sc) > p.W {
		sc = 1
	}
	y0 := (p.H - 12*sc) / 2
	for f := 0; f < 12; f++ {
		c := a.canvas()
		c.miniText(top, (p.W-miniWidth(top, sc))/2, y0, sc, solid(bright[(f/3)%4+1]))
		c.miniText(bottom, (p.W-miniWidth(bottom, sc))/2, y0+7*sc, sc, func(i int) rgb { return hue(float64(i)/8 - float64(f)/12) })
		if y0 >= 1 {
			for x := 0; x < p.W; x++ {
				if (x+f)%3 == 0 {
					c.set(x, 0, hue(float64(x)/float64(p.W)+float64(f)/12))
					c.set(p.W-1-x, p.H-1, hue(float64(x)/float64(p.W)+float64(f)/12))
				}
			}
		}
		a.add(c, 150)
	}
	return a.s
}
