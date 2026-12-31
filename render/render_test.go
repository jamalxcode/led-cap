package render

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"testing"
)

func TestNeedsSystemFont(t *testing.T) {
	if NeedsSystemFont("HELLO 123 é") {
		t.Error("Latin text should use the Go font")
	}
	for _, s := range []string{"HI 😀", "❤️", "مرحبا"} {
		if !NeedsSystemFont(s) {
			t.Errorf("%q should use the system font", s)
		}
	}
}

func TestSystemTextEmojiHasColour(t *testing.T) {
	f, sys, err := Frame("A😀", Options{Height: 16, MinWidth: 32, Color: "red", Bold: true})
	if err != nil || !sys {
		t.Fatalf("sys=%v err=%v", sys, err)
	}
	var red, yellow int
	for _, c := range f.Px {
		switch {
		case c == [3]uint8{255, 0, 0}:
			red++
		case c[0] > 150 && c[1] > 100 && c[2] < 100:
			yellow++
		}
	}
	if red < 10 || yellow < 10 {
		t.Fatalf("expected red text and a yellow emoji, got red=%d yellow=%d (w=%d)", red, yellow, f.W)
	}
}

func TestPictureFitAndGIF(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 100, 100)) // square: 16×16 centred, black bars
	for i := range src.Pix {
		src.Pix[i] = 255 // white
	}
	var b bytes.Buffer
	png.Encode(&b, src)
	p, err := DecodePicture(bytes.NewReader(b.Bytes()))
	if err != nil || p.Animated() {
		t.Fatal(err)
	}
	f := p.Render(16, 32, FitContain, 0)[0]
	if f.W != 32 || f.H != 16 || f.Px[8*32+16] != [3]uint8{255, 255, 255} || f.Px[0] != [3]uint8{} {
		t.Fatalf("contain: %dx%d centre %v corner %v", f.W, f.H, f.Px[8*32+16], f.Px[0])
	}
	if w := p.Render(16, 32, FitHeight, 0)[0].W; w != 32 { // 16 wide, padded to the panel
		t.Fatalf("fit height width %d", w)
	}

	pal := color.Palette{color.Black, color.RGBA{255, 0, 0, 255}}
	g := &gif.GIF{}
	for i := 0; i < 40; i++ {
		fr := image.NewPaletted(image.Rect(0, 0, 32, 16), pal)
		fr.SetColorIndex(i%32, 0, 1)
		g.Image = append(g.Image, fr)
		g.Delay = append(g.Delay, 5)
	}
	b.Reset()
	gif.EncodeAll(&b, g)
	p, err = DecodePicture(bytes.NewReader(b.Bytes()))
	if err != nil || len(p.Frames) != MaxFrames {
		t.Fatalf("gif frames %d err %v", len(p.Frames), err)
	}
	total := 0
	for _, d := range p.Delays {
		total += d
	}
	if total != 40*50 {
		t.Fatalf("total delay %d", total)
	}
}

func TestCustomAndWordColours(t *testing.T) {
	orange, navy := [3]uint8{255, 128, 0}, [3]uint8{0, 0, 90}
	for _, text := range []string{"HI YOU", "HI YOU 😀"} { // Go font, then the system's
		f, _, err := Frame(text, Options{Height: 16, MinWidth: 32, Color: "#FF8000", Words: []string{"", "#00005A"}, Bold: true})
		if err != nil {
			t.Fatal(err)
		}
		n := map[[3]uint8]int{}
		for _, c := range f.Px {
			n[c]++
		}
		if n[orange] < 20 || n[navy] < 30 {
			t.Errorf("%q: %d orange and %d navy LEDs", text, n[orange], n[navy])
		}
		g, _ := Text("HI", Options{Height: 16, Color: "#00005A", Bold: true})
		lit := false
		for _, p := range g.Px {
			lit = lit || p[2]
		}
		if !lit {
			t.Error("a dark colour should still show on 1-bit caps")
		}
	}
	if _, _, err := Frame("A", Options{Height: 16, Color: "#12"}); err == nil {
		t.Error("bad colour accepted")
	}
}
