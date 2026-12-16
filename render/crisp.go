package render

import "github.com/jamalxcode/led-cap/protocol"

// FrameFromRGBA turns an RGBA bitmap of anti-aliased text (drawn by the
// platform's own text engine: CoreText on macOS, Canvas on Android) into crisp LEDs.
func FrameFromRGBA(rgba []byte, w, h int) protocol.Frame444 {
	f := protocol.Frame444{W: w, H: h, Px: make([]protocol.RGB, w*h)}
	for i := range f.Px {
		f.Px[i] = crisp(rgba[i*4], rgba[i*4+1], rgba[i*4+2])
	}
	return f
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
