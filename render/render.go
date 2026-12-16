// Package render turns text into an on/off pixel grid for the cap.
package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"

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
	Height   int    // panel height, multiple of 8
	MinWidth int    // panel width; short text is centred in it
	Color    string // a key of Colors, or "rainbow"
	Bold     bool
	Size     float64 // font pixel size; 0 = fit to height
}

// Text renders s into a grid.
func Text(s string, o Options) (*protocol.Grid, error) {
	if err := checkOptions(o); err != nil {
		return nil, err
	}
	col, isRainbow, err := lookupColor(o.Color)
	if err != nil {
		return nil, err
	}

	ttf := goregular.TTF
	if o.Bold {
		ttf = gobold.TTF
	}
	f, err := opentype.Parse(ttf)
	if err != nil {
		return nil, err
	}
	size := o.Size
	if size <= 0 {
		size = float64(o.Height) * 1.15 // cap height roughly fills the panel
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}
	defer face.Close()

	// measure each rune so we can colour per character
	runes := []rune(s)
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

	g := &protocol.Grid{W: w, H: o.Height, Px: make([]protocol.Pixel, w*o.Height)}
	for x := 0; x < w; x++ {
		c := col
		if isRainbow {
			idx := 0
			for i, st := range starts {
				if offX+st <= x {
					idx = i
				}
			}
			c = rainbow[idx%len(rainbow)]
		}
		for y := 0; y < o.Height; y++ {
			if img.GrayAt(x, y).Y >= 128 {
				g.Px[y*w+x] = c
			}
		}
	}
	return g, nil
}

func checkOptions(o Options) error {
	if o.Height < 8 || o.Height%8 != 0 {
		return fmt.Errorf("height %d must be a multiple of 8", o.Height)
	}
	return nil
}

func lookupColor(name string) (protocol.Pixel, bool, error) {
	name = strings.ToLower(name)
	if name == "rainbow" {
		return protocol.Pixel{true, true, true}, true, nil
	}
	col, ok := Colors[name]
	if !ok {
		return col, false, fmt.Errorf("unknown colour %q (red green blue yellow cyan magenta white rainbow)", name)
	}
	return col, false, nil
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
	g, err := Text(s, o)
	if err != nil {
		return protocol.Frame444{}, false, err
	}
	return protocol.FromGrid(g, 0, g.W), false, nil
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
