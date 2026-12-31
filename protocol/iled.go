package protocol

// The "iLed" dialect, used by devices that advertise as iLedClock, iLedHat and so on.
// Same framing as CoolLEDX, but the display is driven by uploading a "program":
//
//	start   = frame(02 | crc32_app(program) | len(program) | index count 00 | 8×00 | 00 00 | u32(show_count))
//	data[i] = frame(03 | 00 | u32(len(comp)) | u16(i) | u16(len(chunk)) | chunk | xor)   comp = LZSS(program)
//
// Pixels are RGB444, 2 bytes per pixel [0R, GB], column-major.
// Ported from t1m0thyj's reverse-engineering of CoolLED1248 v2.7.9 (ILedClockUtils).

const (
	ILedCmdStartProgram = 0x02
	ILedCmdProgramData  = 0x03
	ILedCmdBrightness   = 0x04
	ILedCmdPower        = 0x05
	ILedCmdDeviceInfo   = 0x1F

	ILedProgramGraffiti = 1
)

func u32(n int) []byte { return []byte{byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)} }

// ILedBrightness sets brightness (the official app uses 5..255).
func ILedBrightness(v byte) []byte { return Frame([]byte{ILedCmdBrightness, v}) }

// ILedPower switches the screen on or off.
func ILedPower(on bool) []byte {
	if on {
		return Frame([]byte{ILedCmdPower, 1})
	}
	return Frame([]byte{ILedCmdPower, 0})
}

// ILedDeviceInfo asks the device for its settings and upload package size.
func ILedDeviceInfo() []byte { return Frame([]byte{ILedCmdDeviceInfo}) }

// ILedPackageSize reads the upload chunk size from a device-info reply (0 if absent).
func ILedPackageSize(reply []byte) int {
	if len(reply) >= 21 {
		if n := int(reply[19])<<8 | int(reply[20]); n > 0 && n <= 4096 {
			return n
		}
	}
	return 0
}

// CRC32App is the app's non-standard CRC (poly 0x04C11DB7, init 0xFFFFFFFF, no final XOR,
// with Java's sign-extending mask shift), ported bit for bit.
func CRC32App(data []byte) uint32 {
	const poly = 0x04C11DB7
	crc := uint32(0xFFFFFFFF)
	for _, b := range data {
		mask := int32(-0x80000000)
		for i := 0; i < 32; i++ {
			if crc&0x80000000 != 0 {
				crc = crc<<1 ^ poly
			} else {
				crc <<= 1
			}
			if int32(b)&mask != 0 {
				crc ^= poly
			}
			mask >>= 1
		}
	}
	return crc
}

// LZSS compresses like the app (Okumura LZSS, N=512, F=18, threshold 2).
// Each block is a flag byte (bit=1 literal) and up to 8 items; a match is
// [pos&0xFF, (pos>>4)&0xF0 | len-3] with pos = (494+src) & 511.
func LZSS(data []byte) []byte {
	const n, f, threshold, r0 = 512, 18, 2, 512 - 18
	out := make([]byte, 0, len(data)/2)
	i := 0
	for i < len(data) {
		flagAt := len(out)
		out = append(out, 0)
		var flags byte
		for bit := 0; bit < 8 && i < len(data); bit++ {
			bestLen, bestSrc := 0, 0
			maxLen := min(f, len(data)-i)
			for src := max(0, i-(n-f)); src < i; src++ {
				l := 0
				for l < maxLen && data[src+l] == data[i+l] {
					l++
				}
				if l > bestLen {
					bestLen, bestSrc = l, src
					if l == maxLen {
						break
					}
				}
			}
			if bestLen > threshold {
				pos := (r0 + bestSrc) & (n - 1)
				out = append(out, byte(pos), byte((pos>>4)&0xF0)|byte(bestLen-(threshold+1)))
				i += bestLen
			} else {
				flags |= 1 << bit
				out = append(out, data[i])
				i++
			}
		}
		out[flagAt] = flags
	}
	return out
}

// UnLZSS decompresses LZSS output (used by tests).
func UnLZSS(comp []byte) []byte {
	const r0 = 494
	var out []byte
	for i := 0; i < len(comp); {
		flags := comp[i]
		i++
		for bit := 0; bit < 8 && i < len(comp); bit++ {
			if flags&(1<<bit) != 0 {
				out = append(out, comp[i])
				i++
				continue
			}
			pos := int(comp[i]) | int(comp[i+1]&0xF0)<<4
			l := int(comp[i+1]&0x0F) + 3
			i += 2
			cur := len(out)
			src := cur - (cur+r0-pos)&511 // the index in [cur-494, cur-1] that maps to pos
			for k := 0; k < l; k++ {
				out = append(out, out[src+k])
			}
		}
	}
	return out
}

// RGB444 converts an 8-bit channel to 4 bits like the app does.
func RGB444(v uint8) byte {
	switch {
	case v >= 238:
		return 15
	case v > 47:
		return (v-47)/14 + 1
	}
	return 0
}

// RGB is a full-colour pixel.
type RGB [3]uint8

// Frame444 is one full-colour picture.
type Frame444 struct {
	W, H int
	Px   []RGB // row-major
}

// FromGrid converts an on/off grid to full colour.
func FromGrid(g *Grid, x0, w int) Frame444 {
	f := Frame444{W: w, H: g.H, Px: make([]RGB, w*g.H)}
	for y := 0; y < g.H; y++ {
		for x := 0; x < w; x++ {
			sx := x0 + x
			if sx < 0 || sx >= g.W {
				continue
			}
			p := g.At(sx, y)
			var c RGB
			for k := 0; k < 3; k++ {
				if p[k] {
					c[k] = 255
				}
			}
			f.Px[y*w+x] = c
		}
	}
	return f
}

// Crop returns columns x0..x0+w of f (black outside).
func (f Frame444) Crop(x0, w int) Frame444 {
	out := Frame444{W: w, H: f.H, Px: make([]RGB, w*f.H)}
	for y := 0; y < f.H; y++ {
		for x := 0; x < w; x++ {
			if sx := x0 + x; sx >= 0 && sx < f.W {
				out.Px[y*w+x] = f.Px[y*f.W+sx]
			}
		}
	}
	return out
}

// Encode444 encodes a picture as [0R, GB] per pixel, column-major, top to bottom.
func Encode444(f Frame444) []byte {
	out := make([]byte, 0, f.W*f.H*2)
	for x := 0; x < f.W; x++ {
		for y := 0; y < f.H; y++ {
			c := f.Px[y*f.W+x]
			out = append(out, RGB444(c[0]), RGB444(c[1])<<4|RGB444(c[2]))
		}
	}
	return out
}

func item(content []byte) []byte { return append(u32(len(content)+4), content...) }

// GraffitiItem is a static picture.
func GraffitiItem(f Frame444, mode, speed, stay byte) []byte {
	pix := Encode444(f)
	c := []byte{0x02, 0, 0, 0, 0, 0, 0, 0, 1} // type, 7×00, layerType
	c = append(c, u16(0)...)
	c = append(c, u16(0)...)
	c = append(c, u16(f.W)...)
	c = append(c, u16(f.H)...)
	c = append(c, mode, speed, stay)
	c = append(c, u32(len(pix))...)
	return item(append(c, pix...))
}

// AnimationItem is a sequence of same-size pictures, each shown for delayMS.
func AnimationItem(frames []Frame444, delayMS int) []byte {
	d := make([]int, len(frames))
	for i := range d {
		d[i] = delayMS
	}
	return AnimationItemDelays(frames, d)
}

// AnimationItemDelays is AnimationItem with a delay (ms) per frame.
func AnimationItemDelays(frames []Frame444, delays []int) []byte {
	f0 := frames[0]
	c := []byte{0x03, 0x01, 0, 0, 0, 0, 0, 0, 1} // type, 01, 6×00, layerType
	c = append(c, u16(0)...)
	c = append(c, u16(0)...)
	c = append(c, u16(f0.W)...)
	c = append(c, u16(f0.H)...)
	c = append(c, 0)
	c = append(c, u16(len(frames))...)
	for _, d := range delays {
		c = append(c, u16(min(max(d, 10), 65535))...)
	}
	for _, f := range frames {
		c = append(c, Encode444(f)...)
	}
	return item(c)
}

// ILedPictureProgram shows a picture: one frame becomes a graffiti item with the
// cap's own effect (static or scrolling); several frames become an animation.
func ILedPictureProgram(frames []Frame444, delays []int, mode Mode, speed byte) []byte {
	if len(frames) == 1 {
		return BuildProgram(GraffitiItem(frames[0], byte(mode), speed, 3))
	}
	return BuildProgram(AnimationItemDelays(frames, delays))
}

// HalveFrames drops every other frame, keeping the total time.
func HalveFrames(frames []Frame444, delays []int) ([]Frame444, []int) {
	var f []Frame444
	var d []int
	for i := 0; i < len(frames); i += 2 {
		t := delays[i]
		if i+1 < len(frames) {
			t += delays[i+1]
		}
		f = append(f, frames[i])
		d = append(d, t)
	}
	return f, d
}

// GridFrom444 thresholds a colour picture to the 1-bit-per-channel grid (CoolLEDX caps).
func GridFrom444(f Frame444) *Grid {
	g := &Grid{W: f.W, H: f.H, Px: make([]Pixel, len(f.Px))}
	for i, c := range f.Px {
		g.Px[i] = Pixel{c[0] >= 128, c[1] >= 128, c[2] >= 128}
	}
	return g
}

// GridFromText is GridFrom444 for text: each pixel is judged against its own
// brightest channel, so a dark custom colour still lights up.
func GridFromText(f Frame444) *Grid {
	g := &Grid{W: f.W, H: f.H, Px: make([]Pixel, len(f.Px))}
	for i, c := range f.Px {
		m := max(c[0], c[1], c[2])
		for k, v := range c {
			g.Px[i][k] = v > 0 && int(v)*2 >= int(m)
		}
	}
	return g
}

// BuildProgram wraps items: 8×00 | count | 00 | items.
func BuildProgram(items ...[]byte) []byte {
	p := make([]byte, 8, 64)
	p = append(p, byte(len(items)), 0)
	for _, it := range items {
		p = append(p, it...)
	}
	return p
}

// ILedStart is the start packet for a single graffiti program that replaces the list.
func ILedStart(program []byte) []byte {
	p := []byte{ILedCmdStartProgram}
	p = append(p, u32(int(CRC32App(program)))...)
	p = append(p, u32(len(program))...)
	p = append(p, 0, 1, 0)            // index 0 of 1
	p = append(p, make([]byte, 8)...) // reserved
	p = append(p, 0, 0)
	p = append(p, u32(1)...) // show count
	return Frame(p)
}

// ILedData splits the compressed program into data packets.
func ILedData(program []byte, packageSize int) [][]byte {
	if packageSize <= 0 {
		packageSize = 1024
	}
	comp := LZSS(program)
	var out [][]byte
	for idx, off := 0, 0; off < len(comp); idx, off = idx+1, off+packageSize {
		chunk := comp[off:min(off+packageSize, len(comp))]
		body := []byte{0}
		body = append(body, u32(len(comp))...)
		body = append(body, u16(idx)...)
		body = append(body, u16(len(chunk))...)
		body = append(body, chunk...)
		body = append(body, XOR(body))
		out = append(out, Frame(append([]byte{ILedCmdProgramData}, body...)))
	}
	return out
}

// ScrollFrames makes a scrolling animation of a wide grid across a panelW-wide window.
// dir +1 = text moves left, -1 = moves right. step is pixels per frame.
func ScrollFrames(g *Grid, panelW, step, dir int) []Frame444 {
	var frames []Frame444
	for off := -panelW; off < g.W; off += step {
		x0 := off
		if dir < 0 {
			x0 = g.W - off - panelW // window moves left over the text, so the text moves right
		}
		frames = append(frames, FromGrid(g, x0, panelW))
	}
	return frames
}

// ILedProgram builds a program that lets the cap do the effect itself: the whole
// text as one graffiti picture, with the effect in the item's mode byte
// (1 static, 2 left, 3 right, 4 up, 5 down, …, the same numbers as CoolLEDX modes).
// Static text is cropped to the panel. A scroll is only a few KB.
func ILedProgram(g *Grid, mode Mode, panelW int, speed byte) []byte {
	if panelW <= 0 || panelW > g.W {
		panelW = g.W
	}
	if mode == ModeStatic {
		return BuildProgram(GraffitiItem(FromGrid(g, (g.W-panelW)/2, panelW), byte(ModeStatic), 255, 3))
	}
	return BuildProgram(GraffitiItem(FromGrid(g, 0, g.W), byte(mode), speed, 3))
}

// ILedAnimationProgram is the fallback for caps that won't scroll a wide picture:
// the scroll rendered on the Mac as at most maxFrames panel-sized frames.
func ILedAnimationProgram(g *Grid, mode Mode, panelW int, speed byte, maxFrames int) []byte {
	if panelW <= 0 || panelW > g.W {
		panelW = g.W
	}
	dir := 1
	if mode == ModeRight {
		dir = -1
	}
	step := 1
	for (g.W+panelW+step-1)/step > maxFrames {
		step++
	}
	delay := 200 - int(speed)*180/255 // speed 255 → 20 ms per pixel
	return BuildProgram(AnimationItem(ScrollFrames(g, panelW, step, dir), delay*step))
}
