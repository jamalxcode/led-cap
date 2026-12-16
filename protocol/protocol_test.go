package protocol

import (
	"bytes"
	"testing"
)

func TestFrameEscapesLength(t *testing.T) {
	// brightness 0x80: raw 08 80, length 00 02 -> 02 is escaped to 02 06
	want := []byte{0x01, 0x00, 0x02, 0x06, 0x08, 0x80, 0x03}
	if got := Brightness(0x80); !bytes.Equal(got, want) {
		t.Fatalf("got % x want % x", got, want)
	}
	want = []byte{0x01, 0x00, 0x02, 0x06, 0x23, 0x02, 0x05, 0x03}
	if got := Init(); !bytes.Equal(got, want) {
		t.Fatalf("init: got % x want % x", got, want)
	}
}

func TestEscapeRoundTrip(t *testing.T) {
	in := []byte{0, 1, 2, 3, 4, 0xff, 2, 2}
	if got := Unescape(Escape(in)); !bytes.Equal(got, in) {
		t.Fatalf("round trip: % x", got)
	}
	for _, b := range Escape(in) {
		if b == 1 || b == 3 {
			t.Fatal("escaped data contains a reserved byte")
		}
	}
}

func TestChunks(t *testing.T) {
	data := make([]byte, 300)
	for i := range data {
		data[i] = byte(i)
	}
	ch := Chunks(CmdText, data)
	if len(ch) != 3 {
		t.Fatalf("want 3 chunks, got %d", len(ch))
	}
	raw, ok := Unframe(ch[2])
	if !ok {
		t.Fatal("unframe failed")
	}
	// cmd, 00, total(2), idx(2), len(1) = 7 header bytes, data(44), xor
	if raw[0] != CmdText || raw[1] != 0 || raw[2] != 0x01 || raw[3] != 0x2c || raw[5] != 2 || raw[6] != 44 {
		t.Fatalf("bad header % x", raw[:7])
	}
	if len(raw) != 7+44+1 {
		t.Fatalf("bad length %d", len(raw))
	}
	if XOR(raw[1:len(raw)-1]) != raw[len(raw)-1] {
		t.Fatal("bad checksum")
	}
}

func TestPlanes(t *testing.T) {
	g := &Grid{W: 2, H: 8, Px: make([]Pixel, 16)}
	g.Px[0*2+0] = Pixel{true, false, false} // top-left red
	g.Px[7*2+1] = Pixel{false, false, true} // bottom-right blue
	got := Planes(g)
	want := []byte{0x80, 0x00, 0x00, 0x00, 0x00, 0x01}
	if !bytes.Equal(got, want) {
		t.Fatalf("got % x want % x", got, want)
	}
}

func TestTextPayloadLayout(t *testing.T) {
	p := TextPayload(3, []byte{0xaa, 0xbb})
	if len(p) != 24+1+80+2+2 || p[24] != 3 || p[25] != 0x30 || p[28] != 0 || p[105] != 0 || p[106] != 2 {
		t.Fatalf("bad payload % x", p)
	}
}

func TestParseManufacturerData(t *testing.T) {
	info, ok := ParseManufacturerData([]byte{1, 2, 3, 4, 5, 6, 16, 0, 96, 2, 7})
	if !ok || info.Height != 16 || info.Width != 96 || info.ColorMode != 2 {
		t.Fatalf("%+v", info)
	}
}
