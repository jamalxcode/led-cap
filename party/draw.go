package party

import (
	"math"
	"strings"

	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
)

type rgb = protocol.RGB

var (
	black   = rgb{0, 0, 0}
	white   = rgb{255, 255, 255}
	red     = rgb{255, 0, 0}
	orange  = rgb{255, 110, 0}
	yellow  = rgb{255, 210, 0}
	green   = rgb{0, 230, 0}
	cyan    = rgb{0, 220, 255}
	blue    = rgb{0, 70, 255}
	purple  = rgb{150, 0, 255}
	magenta = rgb{255, 0, 200}
	pink    = rgb{255, 90, 150}
	brown   = rgb{130, 55, 0}
	gray    = rgb{90, 90, 90}

	bright = []rgb{red, orange, yellow, green, cyan, blue, purple, magenta}
)

// palette maps sprite characters to colours; 'X' is replaced by the sprite's own colour.
var palette = map[byte]rgb{
	'W': white, 'R': red, 'O': orange, 'Y': yellow, 'G': green, 'C': cyan, 'L': blue,
	'U': purple, 'M': magenta, 'P': pink, 'B': brown, 'K': gray,
}

// hue gives a fully saturated colour, h in [0,1).
func hue(h float64) rgb {
	h = h - math.Floor(h)
	i := int(h * 6)
	f := h*6 - float64(i)
	q, t := uint8(255*(1-f)), uint8(255*f)
	switch i {
	case 0:
		return rgb{255, t, 0}
	case 1:
		return rgb{q, 255, 0}
	case 2:
		return rgb{0, 255, t}
	case 3:
		return rgb{0, q, 255}
	case 4:
		return rgb{t, 0, 255}
	}
	return rgb{255, 0, q}
}

func dim(c rgb, k float64) rgb {
	k = math.Max(0, math.Min(1, k))
	return rgb{uint8(float64(c[0]) * k), uint8(float64(c[1]) * k), uint8(float64(c[2]) * k)}
}

// rng is a tiny deterministic random generator, so every show looks the same each time.
type rng uint32

func (r *rng) next() int {
	*r = *r*1664525 + 1013904223
	return int(*r >> 8)
}

func (r *rng) n(max int) int { return r.next() % max }

// canvas is one frame being drawn.
type canvas struct {
	w, h int
	px   []rgb
}

func newCanvas(w, h int) *canvas { return &canvas{w, h, make([]rgb, w*h)} }

func (c *canvas) set(x, y int, col rgb) {
	if x >= 0 && y >= 0 && x < c.w && y < c.h {
		c.px[y*c.w+x] = col
	}
}

func (c *canvas) get(x, y int) rgb {
	if x >= 0 && y >= 0 && x < c.w && y < c.h {
		return c.px[y*c.w+x]
	}
	return black
}

// block draws an s×s block: the pixel x,y of a design made for 16-high panels.
func (c *canvas) block(x, y, s int, col rgb) {
	for dy := 0; dy < s; dy++ {
		for dx := 0; dx < s; dx++ {
			c.set(x+dx, y+dy, col)
		}
	}
}

func (c *canvas) rect(x, y, w, h int, col rgb) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			c.set(i, j, col)
		}
	}
}

func (c *canvas) frame() protocol.Frame444 {
	return protocol.Frame444{W: c.w, H: c.h, Px: append([]rgb(nil), c.px...)}
}

// sprite is pixel art; '.' is transparent.
type sprite []string

func (s sprite) w() int { return len(s[0]) }
func (s sprite) h() int { return len(s) }

// draw paints the sprite at x,y scaled by sc. X pixels get colour x.
func (c *canvas) draw(sp sprite, x, y, sc int, x0 rgb) {
	for j, row := range sp {
		for i := 0; i < len(row); i++ {
			ch := row[i]
			if ch == '.' {
				continue
			}
			col, ok := palette[ch]
			if ch == 'X' {
				col, ok = x0, true
			}
			if ok {
				c.block(x+i*sc, y+j*sc, sc, col)
			}
		}
	}
}

// --- a 3×5 font, so two lines of text fit a 16-high panel ---

var mini = map[rune][5]string{
	'A': {".X.", "X.X", "XXX", "X.X", "X.X"}, 'B': {"XX.", "X.X", "XX.", "X.X", "XX."},
	'C': {".XX", "X..", "X..", "X..", ".XX"}, 'D': {"XX.", "X.X", "X.X", "X.X", "XX."},
	'E': {"XXX", "X..", "XX.", "X..", "XXX"}, 'F': {"XXX", "X..", "XX.", "X..", "X.."},
	'G': {".XX", "X..", "X.X", "X.X", ".XX"}, 'H': {"X.X", "X.X", "XXX", "X.X", "X.X"},
	'I': {"XXX", ".X.", ".X.", ".X.", "XXX"}, 'J': {"..X", "..X", "..X", "X.X", ".X."},
	'K': {"X.X", "X.X", "XX.", "X.X", "X.X"}, 'L': {"X..", "X..", "X..", "X..", "XXX"},
	'M': {"X.X", "XXX", "XXX", "X.X", "X.X"}, 'N': {"XX.", "X.X", "X.X", "X.X", "X.X"},
	'O': {".X.", "X.X", "X.X", "X.X", ".X."}, 'P': {"XX.", "X.X", "XX.", "X..", "X.."},
	'Q': {".X.", "X.X", "X.X", "XX.", ".XX"}, 'R': {"XX.", "X.X", "XX.", "X.X", "X.X"},
	'S': {".XX", "X..", ".X.", "..X", "XX."}, 'T': {"XXX", ".X.", ".X.", ".X.", ".X."},
	'U': {"X.X", "X.X", "X.X", "X.X", "XXX"}, 'V': {"X.X", "X.X", "X.X", "X.X", ".X."},
	'W': {"X.X", "X.X", "XXX", "XXX", "X.X"}, 'X': {"X.X", "X.X", ".X.", "X.X", "X.X"},
	'Y': {"X.X", "X.X", ".X.", ".X.", ".X."}, 'Z': {"XXX", "..X", ".X.", "X..", "XXX"},
	'0': {"XXX", "X.X", "X.X", "X.X", "XXX"}, '1': {".X.", "XX.", ".X.", ".X.", "XXX"},
	'2': {"XX.", "..X", ".X.", "X..", "XXX"}, '3': {"XX.", "..X", ".X.", "..X", "XX."},
	'4': {"X.X", "X.X", "XXX", "..X", "..X"}, '5': {"XXX", "X..", "XX.", "..X", "XX."},
	'6': {".XX", "X..", "XXX", "X.X", "XXX"}, '7': {"XXX", "..X", ".X.", ".X.", ".X."},
	'8': {"XXX", "X.X", "XXX", "X.X", "XXX"}, '9': {"XXX", "X.X", "XXX", "..X", "XX."},
	'!': {".X.", ".X.", ".X.", "...", ".X."}, '?': {"XX.", "..X", ".X.", "...", ".X."},
	'.': {"...", "...", "...", "...", ".X."}, '-': {"...", "...", "XXX", "...", "..."},
	'\'': {".X.", ".X.", "...", "...", "..."}, '&': {".X.", "X.X", ".X.", "X.X", ".XX"},
	'%': {"X.X", "..X", ".X.", "X..", "X.X"},
	':': {"...", ".X.", "...", ".X.", "..."},
	'+': {"...", ".X.", "XXX", ".X.", "..."}, '♥': {"...", "X.X", "XXX", ".X.", "..."},
}

func miniWidth(s string, sc int) int {
	n := 0
	for _, r := range s {
		if r == ' ' {
			n += 2
		} else {
			n += 4
		}
	}
	if n > 0 {
		n--
	}
	return n * sc
}

// miniText draws s with the 3×5 font; colour picks the colour of character i.
func (c *canvas) miniText(s string, x, y, sc int, colour func(i int) rgb) {
	i := 0
	for _, r := range strings.ToUpper(s) {
		if r == ' ' {
			x += 2 * sc
			continue
		}
		g, ok := mini[r]
		if !ok {
			g = mini['?']
		}
		col := colour(i)
		for j, row := range g {
			for k := 0; k < 3; k++ {
				if row[k] == 'X' {
					c.block(x+k*sc, y+j*sc, sc, col)
				}
			}
		}
		x += 4 * sc
		i++
	}
}

func solid(c rgb) func(int) rgb { return func(int) rgb { return c } }

// --- big text, drawn with the app's real font (Go font, or the Mac's for emoji) ---

// bigText renders s as a white-on-black mask height h. Emoji keep their colours.
func bigText(s string, h int, size float64) protocol.Frame444 {
	f, _, err := render.Frame(s, render.Options{Height: h, Color: "white", Bold: true, Size: size})
	if err != nil {
		return protocol.Frame444{W: 1, H: h, Px: make([]rgb, h)}
	}
	return f
}

// fitText renders s at height h, shrinking the font until it is at most maxW wide.
func fitText(s string, h, maxW int) protocol.Frame444 {
	f := bigText(s, h, 0)
	for size := float64(h) * 0.9; f.W > maxW && size > 6; size -= 1 {
		f = bigText(s, h, size)
	}
	return f
}

// paste draws a text mask at x, colouring the white parts with colour(x).
func (c *canvas) paste(t protocol.Frame444, x0, y0 int, colour func(x int) rgb) {
	for y := 0; y < t.H; y++ {
		for x := 0; x < t.W; x++ {
			p := t.Px[y*t.W+x]
			if p == black {
				continue
			}
			if p[0] == p[1] && p[1] == p[2] { // white text pixel
				col := colour(x0 + x)
				p = dim(col, float64(p[0])/255)
			}
			c.set(x0+x, y0+y, p)
		}
	}
}

// --- shared sprites (designed for 16-high panels; scaled up on taller ones) ---

var (
	cakeArt = sprite{
		"...W....W....W..",
		"...R....L....G..",
		"...R....L....G..",
		"...R....L....G..",
		".WWWWWWWWWWWWWW.",
		".WPWWWPWWPWWWPW.",
		".PPPPPPPPPPPPPP.",
		".PYPPPLPPPGPPYP.",
		".PPPPPPPPPPPPPP.",
		".BBBBBBBBBBBBBB.",
		".BWBBBBWBBBBBWB.",
		".BBBBBBBBBBBBBB.",
		"KKKKKKKKKKKKKKKK",
	}
	candleX = []int{3, 8, 13} // flames sit above these columns

	balloonArt = sprite{
		"..XXX..",
		".XXXXX.",
		"XWXXXXX",
		"XWXXXXX",
		"XXXXXXX",
		".XXXXX.",
		"..XXX..",
		"...X...",
		"...W...",
		"..W....",
		"...W...",
	}
	heartBig = sprite{
		".XXX.XXX.",
		"XXXXXXXXX",
		"XWXXXXXXX",
		"XXXXXXXXX",
		".XXXXXXX.",
		"..XXXXX..",
		"...XXX...",
		"....X....",
	}
	heartSmall = sprite{
		".X.X.",
		"XXXXX",
		"XXXXX",
		".XXX.",
		"..X..",
	}
	starArt = sprite{
		"..X..",
		".XXX.",
		"XXXXX",
		".XXX.",
		".X.X.",
	}
	sparkleArt = sprite{
		".X.",
		"XWX",
		".X.",
	}
	crownArt = sprite{
		"Y....Y....Y",
		"YY..YYY..YY",
		"YYYYYYYYYYY",
		"YRYYYLYYYRY",
		"YYYYYYYYYYY",
	}
	giftLid = sprite{
		"....YY.YY...",
		".....YYY....",
		"XXXXXYYXXXXX",
		"XXXXXYYXXXXX",
	}
	giftBox = sprite{
		".XXXXYYXXXX.",
		".XXXXYYXXXX.",
		".XXXXYYXXXX.",
		".XXXXYYXXXX.",
		".XXXXYYXXXX.",
		".XXXXYYXXXX.",
		".XXXXYYXXXX.",
	}
	cupcakeArt = sprite{
		"....R.....",
		"...WWW....",
		"..WWWWWW..",
		".WWYWWPWW.",
		"WWWWWWWWWW",
		"WPWWLWWYWW",
		".LLLLLLLL.",
		".LCLCLCLL.",
		"..LLLLLL..",
		"..LCLCLL..",
		"..LLLLLL..",
	}
	popperArt = sprite{
		"......YY",
		".....YRY",
		"....YRRY",
		"...YRRY.",
		"..YRRY..",
		".YRRY...",
		"YRRY....",
		"YYY.....",
	}
)
