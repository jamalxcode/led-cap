package render

import (
	"slices"

	"github.com/jamalxcode/led-cap/protocol"
)

// FrameFromRGBA turns an RGBA bitmap of anti-aliased text (drawn by the
// platform's own text engine: CoreText on macOS, Canvas on Android) into crisp LEDs.
// palette lists the text's custom colours, so their soft edges snap to them.
func FrameFromRGBA(rgba []byte, w, h int, palette ...protocol.RGB) protocol.Frame444 {
	f := protocol.Frame444{W: w, H: h, Px: make([]protocol.RGB, w*h)}
	for i := range f.Px {
		c := protocol.RGB{rgba[i*4], rgba[i*4+1], rgba[i*4+2]}
		if p, ok := snap(c, palette); ok {
			f.Px[i] = p
		} else {
			f.Px[i] = crisp(c[0], c[1], c[2])
		}
	}
	return f
}

// snap finds the palette colour that c is a dimmer (anti-aliased) version of,
// and gives that colour, or black for the faintest edge pixels.
func snap(c protocol.RGB, palette []protocol.RGB) (protocol.RGB, bool) {
	m := int(max(c[0], c[1], c[2]))
	if m == 0 {
		return c, true
	}
	for _, p := range palette {
		pm := int(max(p[0], p[1], p[2]))
		if pm == 0 || m > pm+4 {
			continue
		}
		near := true
		for k := range p {
			if d := int(c[k])*pm - int(p[k])*m; max(d, -d) > 20*m {
				near = false
			}
		}
		if near {
			if m*8 < pm*3 {
				return protocol.RGB{}, true
			}
			return p, true
		}
	}
	return c, false
}

// CustomColors picks the colours in cols that aren't pure (every channel 0 or 255);
// crisp already handles the pure ones.
func CustomColors(cols []protocol.RGB) []protocol.RGB {
	var out []protocol.RGB
	for _, c := range cols {
		pure := true
		for _, v := range c {
			pure = pure && (v == 0 || v == 255)
		}
		if !pure && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// crisp sharpens anti-aliased edges: faint pixels go dark, pixels in the text's own
// pure colour snap to full brightness, and emoji shading is kept.
func crisp(r, g, b uint8) protocol.RGB {
	m := max(r, g, b)
	if m < 96 {
		return protocol.RGB{}
	}
	pure := true
	for _, v := range [3]uint8{r, g, b} {
		if int(v)*4 > int(m) && int(v)*4 < int(m)*3 {
			pure = false
		}
	}
	if !pure {
		return protocol.RGB{r, g, b}
	}
	var out protocol.RGB
	for i, v := range [3]uint8{r, g, b} {
		if int(v)*2 > int(m) {
			out[i] = 255
		}
	}
	return out
}
