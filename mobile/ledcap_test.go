package ledcap

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestTextAndPicture(t *testing.T) {
	rgba := make([]byte, 40*16*4)
	for i := 0; i < len(rgba); i += 4 {
		rgba[i], rgba[i+3] = 255, 255
	}
	img, err := TextFromRGBA(rgba, 40, 16)
	if err != nil || img.Width() != 40 || len(img.PreviewPNG()) == 0 {
		t.Fatal(err)
	}
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 64, 32)))
	pic, err := LoadPicture(b.Bytes(), 16, 32, FitContain)
	if err != nil || pic.Frames() != 1 || pic.Width() != 32 {
		t.Fatal(err)
	}
	if ParsePanel([]byte{0, 0, 0, 0, 0, 0, 16, 0, 32, 3, 1}).Width != 32 {
		t.Fatal("panel")
	}
}

func TestParty(t *testing.T) {
	if PartyCount() != 45 {
		t.Fatal(PartyCount())
	}
	for i := 0; i < PartyCount(); i++ {
		s, err := BuildParty(PartyID(i), "Sara", "7", 16, 32)
		if err != nil || s.PreviewFrames() == 0 || len(s.PreviewPNG(0)) == 0 || PartyIcon(i) == "" {
			t.Fatal(PartyID(i), err)
		}
	}
}
