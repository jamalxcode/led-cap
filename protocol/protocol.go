// Package protocol encodes commands for CoolLED-family LED displays
// (the ones driven by the "CoolLED1248" phone app), CoolLEDX dialect.
//
// Wire format, reverse-engineered by the open-source coolledx-driver project:
//
//	frame   = 0x01 | escape( u16be(len(raw)) | raw ) | 0x03
//	escape  : 0x01 -> 02 05, 0x02 -> 02 06, 0x03 -> 02 07
//	raw     = cmd byte | args
//
// Large payloads (text, images) are cut into 128-byte chunks, each sent as
// its own frame:
//
//	cmd | 00 | u16be(total) | u16be(index) | u8(len) | data | xor(all bytes after cmd)
package protocol

// Command bytes.
const (
	CmdMusic      = 0x01
	CmdText       = 0x02
	CmdImage      = 0x03
	CmdAnimation  = 0x04
	CmdMode       = 0x06
	CmdSpeed      = 0x07
	CmdBrightness = 0x08
	CmdSwitch     = 0x09
	CmdInvert     = 0x0C
	CmdInit       = 0x23
)

// Mode is the display effect.
type Mode byte

const (
	ModeStatic    Mode = 0x01
	ModeLeft      Mode = 0x02
	ModeRight     Mode = 0x03
	ModeUp        Mode = 0x04
	ModeDown      Mode = 0x05
	ModeSnowflake Mode = 0x06
	ModePicture   Mode = 0x07
	ModeLaser     Mode = 0x08
)

// Modes maps user-facing names to modes.
var Modes = map[string]Mode{
	"static": ModeStatic, "left": ModeLeft, "right": ModeRight, "up": ModeUp,
	"down": ModeDown, "snow": ModeSnowflake, "picture": ModePicture, "laser": ModeLaser,
}

// ChunkSize is the data size of one text/image chunk.
const ChunkSize = 128

func u16(n int) []byte { return []byte{byte(n >> 8), byte(n)} }

// Escape replaces the reserved bytes 0x01..0x03 with 0x02, b+4.
func Escape(b []byte) []byte {
	out := make([]byte, 0, len(b)+8)
	for _, c := range b {
		if c >= 1 && c <= 3 {
			out = append(out, 0x02, c+4)
		} else {
			out = append(out, c)
		}
	}
	return out
}

// Unescape reverses Escape.
func Unescape(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for i := 0; i < len(b); i++ {
		if b[i] == 0x02 && i+1 < len(b) {
			i++
			out = append(out, b[i]-4)
		} else {
			out = append(out, b[i])
		}
	}
	return out
}

// Frame wraps a raw command for the wire.
func Frame(raw []byte) []byte {
	body := append(u16(len(raw)), raw...)
	out := []byte{0x01}
	out = append(out, Escape(body)...)
	return append(out, 0x03)
}

// Unframe extracts the raw command from a received frame.
func Unframe(f []byte) ([]byte, bool) {
	if len(f) < 2 || f[0] != 0x01 || f[len(f)-1] != 0x03 {
		return nil, false
	}
	body := Unescape(f[1 : len(f)-1])
	if len(body) < 2 {
		return nil, false
	}
	return body[2:], true
}

// XOR returns the XOR of all bytes.
func XOR(b []byte) byte {
	var x byte
	for _, c := range b {
		x ^= c
	}
	return x
}

// Chunks splits a payload into framed chunk packets for command cmd.
func Chunks(cmd byte, data []byte) [][]byte {
	var out [][]byte
	for i, idx := 0, 0; i < len(data); i, idx = i+ChunkSize, idx+1 {
		end := min(i+ChunkSize, len(data))
		part := data[i:end]
		body := []byte{0x00}
		body = append(body, u16(len(data))...)
		body = append(body, u16(idx)...)
		body = append(body, byte(len(part)))
		body = append(body, part...)
		body = append(body, XOR(body))
		out = append(out, Frame(append([]byte{cmd}, body...)))
	}
	return out
}

// Pixel is an on/off value per colour channel (the CoolLEDX format is 1 bit per channel: 8 colours).
type Pixel [3]bool

// Grid is a bitmap to show. Height must be a multiple of 8.
type Grid struct {
	W, H int
	Px   []Pixel // row-major, len W*H
}

// At returns the pixel at x,y.
func (g *Grid) At(x, y int) Pixel { return g.Px[y*g.W+x] }

// Planes encodes the grid as three 1-bit planes (R, then G, then B).
// Each plane is column-major; within a column every 8 rows make a byte,
// top row in the most significant bit.
func Planes(g *Grid) []byte {
	var planes [3][]byte
	for x := 0; x < g.W; x++ {
		var acc [3]byte
		for y := 0; y < g.H; y++ {
			p := g.At(x, y)
			for c := 0; c < 3; c++ {
				acc[c] <<= 1
				if p[c] {
					acc[c] |= 1
				}
			}
			if y%8 == 7 {
				for c := 0; c < 3; c++ {
					planes[c] = append(planes[c], acc[c])
					acc[c] = 0
				}
			}
		}
	}
	return append(append(planes[0], planes[1]...), planes[2]...)
}

// TextPayload builds the payload for CmdText. The text itself is never sent,
// only its length and the rendered pixels.
func TextPayload(textLen int, pixels []byte) []byte {
	n := min(max(textLen, 1), 255)
	out := make([]byte, 24, 24+1+80+2+len(pixels))
	out = append(out, byte(n))
	meta := make([]byte, 80)
	for i := 0; i < min(n, 80); i++ {
		meta[i] = 0x30
	}
	out = append(out, meta...)
	out = append(out, u16(len(pixels))...)
	return append(out, pixels...)
}

// ImagePayload builds the payload for CmdImage.
func ImagePayload(pixels []byte) []byte {
	out := make([]byte, 24, 26+len(pixels))
	out = append(out, u16(len(pixels))...)
	return append(out, pixels...)
}

// Simple commands.
func Brightness(v byte) []byte { return Frame([]byte{CmdBrightness, v}) }
func Speed(v byte) []byte      { return Frame([]byte{CmdSpeed, v}) }
func SetMode(m Mode) []byte    { return Frame([]byte{CmdMode, byte(m)}) }
func Init() []byte             { return Frame([]byte{CmdInit, 0x01}) }
func Power(on bool) []byte {
	if on {
		return Frame([]byte{CmdSwitch, 1})
	}
	return Frame([]byte{CmdSwitch, 0})
}

// PanelInfo is what the cap says about itself in its BLE advertisement.
type PanelInfo struct {
	Height, Width int
	ColorMode     int // 0 mono, 1 seven-colour, 2 full RGB
	Firmware      int
}

// ParseManufacturerData reads panel info from advertisement manufacturer data
// (company ID already stripped): [0..5] MAC, [6] height, [7..8] width BE, [9] colour mode, [10] firmware.
func ParseManufacturerData(d []byte) (PanelInfo, bool) {
	if len(d) < 11 {
		return PanelInfo{}, false
	}
	return PanelInfo{Height: int(d[6]), Width: int(d[7])<<8 | int(d[8]), ColorMode: int(d[9]), Firmware: int(d[10])}, true
}
