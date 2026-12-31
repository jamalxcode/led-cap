// Package render turns text into an on/off pixel grid for the cap.
package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"github.com/jamalxcode/led-cap/protocol"
)

// Colours the cap can show (1 bit per channel).
var Colors = map[string]protocol.Pixel{
	"red": {true, false, false}, "green": {false, true, false}, "blue": {false, false, true},
	"yellow": {true, true, false}, "cyan": {false, true, true}, "magenta": {true, false, true},
	"white": {true, true, true},
}

var rainbow = []protocol.Pixel{
	{true, false, false}, {true, true, false}, {false, true, false},
	{false, true, true}, {false, false, true}, {true, false, true},
}

// Options control rendering.
type Options struct {
	Height   int      // panel height, multiple of 8
	MinWidth int      // panel width; short text is centred in it
	Color    string   // a key of Colors, "rainbow" or "#RRGGBB"
	Words    []string // optional colour per word; "" keeps Color
	Bold     bool
	Size     float64 // font pixel size; 0 = fit to height
}

// Text renders s into an on/off grid (1 bit per colour channel).
func Text(s string, o Options) (*protocol.Grid, error) {
	f, err := goText(s, o)
	if err != nil {
		return nil, err
	}
	return protocol.GridFromText(f), nil
}

// goText draws s with the built-in Go font.
func goText(s string, o Options) (protocol.Frame444, error) {
	var none protocol.Frame444
	if err := checkOptions(o); err != nil {
		return none, err
	}
	runes := []rune(s)
	cols, err := runeColors(runes, o)
	if err != nil {
		return none, err
	}

	ttf := goregular.TTF
	if o.Bold {
		ttf = gobold.TTF
	}
	f, err := opentype.Parse(ttf)
	if err != nil {
		return none, err
	}
	size := o.Size
	if size <= 0 {
		size = float64(o.Height) * 1.15 // cap height roughly fills the panel
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return none, err
	}
	defer face.Close()

	// measure each rune so we can colour per character
	starts := make([]int, len(runes))
	var adv fixed.Int26_6
	for i, r := range runes {
		starts[i] = adv.Ceil()
		a, _ := face.GlyphAdvance(r)
		adv += a
	}
	textW := max(adv.Ceil(), 1)
	w := max(textW, o.MinWidth)
	offX := 0
	if textW < o.MinWidth {
		offX = (o.MinWidth - textW) / 2
	}

	// vertically centre the capital-letter band
	b, _, _ := face.GlyphBounds('H')
	capTop, capBot := b.Min.Y.Floor(), b.Max.Y.Ceil()
	baseline := (o.Height-(capBot-capTop))/2 - capTop

	img := image.NewGray(image.Rect(0, 0, w, o.Height))
	draw.Draw(img, img.Bounds(), image.Black, image.Point{}, draw.Src)
	d := &font.Drawer{Dst: img, Src: image.NewUniform(color.White), Face: face,
		Dot: fixed.P(offX, baseline)}
	d.DrawString(s)

	out := protocol.Frame444{W: w, H: o.Height, Px: make([]protocol.RGB, w*o.Height)}
	k := 0
	for x := 0; x < w; x++ {
		for k+1 < len(starts) && offX+starts[k+1] <= x {
			k++
		}
		for y := 0; y < o.Height; y++ {
			if len(cols) > 0 && img.GrayAt(x, y).Y >= 128 {
				out.Px[y*w+x] = cols[k]
			}
		}
	}
	return out, nil
}

func checkOptions(o Options) error {
	if o.Height < 8 || o.Height%8 != 0 {
		return fmt.Errorf("height %d must be a multiple of 8", o.Height)
	}
	return nil
}

// ParseColor reads a colour name or "#RRGGBB". rainbow is true for "rainbow".
func ParseColor(name string) (c protocol.RGB, isRainbow bool, err error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "rainbow" {
		return protocol.RGB{255, 255, 255}, true, nil
	}
	if len(name) == 7 && name[0] == '#' {
		v, err := strconv.ParseUint(name[1:], 16, 32)
		if err == nil {
			return protocol.RGB{uint8(v >> 16), uint8(v >> 8), uint8(v)}, false, nil
		}
	}
	p, ok := Colors[name]
	if !ok {
		return c, false, fmt.Errorf("unknown colour %q (use a name such as red, rainbow, or #RRGGBB)", name)
	}
	return full(p), false, nil
}

func full(p protocol.Pixel) (c protocol.RGB) {
	for i, on := range p {
		if on {
			c[i] = 255
		}
	}
	return c
}

// runeColors gives each character its colour: its word's own colour if it has
// one, otherwise the message colour (one colour per character for rainbow).
func runeColors(runes []rune, o Options) ([]protocol.RGB, error) {
	base, isRainbow, err := ParseColor(o.Color)
	if err != nil {
		return nil, err
	}
	out := make([]protocol.RGB, len(runes))
	word, inWord, k := -1, false, 0
	for i, r := range runes {
		if unicode.IsSpace(r) {
			inWord = false
			out[i] = base
			continue
		}
		if !inWord {
			word, inWord = word+1, true
		}
		c, rb := base, isRainbow
		if word < len(o.Words) && o.Words[word] != "" {
			if c, rb, err = ParseColor(o.Words[word]); err != nil {
				return nil, err
			}
		}
		if rb {
			c = full(rainbow[k%len(rainbow)])
		}
		if r != 0x200D && (r < 0xFE00 || r > 0xFE0F) { // joiners belong to the emoji before them
			k++
		}
		out[i] = c
	}
	return out, nil
}

// NeedsSystemFont reports whether s has characters the built-in Go font can't draw
// (emoji, Arabic, …). Those are drawn with the Mac's own text system instead.
func NeedsSystemFont(s string) bool {
	f, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return false
	}
	var buf sfnt.Buffer
	for _, r := range s {
		if r < 0x80 {
			continue
		}
		if i, err := f.GlyphIndex(&buf, r); err != nil || i == 0 {
			return true
		}
	}
	return false
}

// Frame renders s in full colour: the Go font when it has every character,
// otherwise the Mac's text system (colour emoji, any script).
func Frame(s string, o Options) (protocol.Frame444, bool, error) {
	if SystemTextAvailable && NeedsSystemFont(s) {
		f, err := SystemText(s, o)
		return f, true, err
	}
	f, err := goText(s, o)
	return f, false, err
}

// ASCII draws the grid for a terminal preview.
func ASCII(g *protocol.Grid) string {
	var sb strings.Builder
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			p := g.At(x, y)
			if p[0] || p[1] || p[2] {
				sb.WriteString("█")
			} else {
				sb.WriteString("·")
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
