package render

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"testing"
)

func TestLongGIFKeepsSpreadFramesAndTime(t *testing.T) {
	g := &gif.GIF{}
	for i := 0; i < 101; i++ {
		m := image.NewPaletted(image.Rect(0, 0, 16, 16), color.Palette{color.Black, color.White})
		m.SetColorIndex(i%16, i/16, 1)
		g.Image, g.Delay = append(g.Image, m), append(g.Delay, 5)
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, g); err != nil {
		t.Fatal(err)
	}
	p, err := DecodePicture(bytes.NewReader(b.Bytes()))
	if err != nil || len(p.Frames) != MaxFrames {
		t.Fatalf("%v, %d frames", err, len(p.Frames))
	}
	sum := 0
	for i, f := range p.Frames {
		if f == nil {
			t.Fatalf("frame %d is missing", i)
		}
		sum += p.Delays[i]
	}
	if sum != 5050 {
		t.Fatalf("lasts %d ms", sum)
	}
}
