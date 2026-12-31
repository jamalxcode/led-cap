package party

import (
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jamalxcode/led-cap/protocol"
)

func TestSequencesFitTheClockAndTheCap(t *testing.T) {
	for _, q := range Sequences {
		for _, size := range [][2]int{{32, 16}, {64, 16}, {48, 24}, {64, 32}, {16, 8}, {96, 16}} {
			parts, err := q.Parts(Params{W: size[0], H: size[1]})
			if err != nil {
				t.Fatal(err)
			}
			at := -Lead
			for i, p := range parts {
				if p.At != at {
					t.Fatalf("%s part %d starts at %v, want %v", q.ID, i, p.At, at)
				}
				at += p.Dur
				if len(p.Show.Frames) > 32 {
					t.Fatalf("%s part %d has %d frames", q.ID, i, len(p.Show.Frames))
				}
				if !p.Timed {
					continue
				}
				for _, v := range []Part{p, p.Small()} {
					var sum time.Duration
					zero := false
					for _, d := range v.Show.Delays {
						zero = zero || p.At+sum == 0
						sum += time.Duration(d) * time.Millisecond
					}
					if sum != p.Dur {
						t.Fatalf("%s part %d lasts %v, want %v", q.ID, i, sum, p.Dur)
					}
					if p.At == -10*time.Second && !zero {
						t.Fatalf("%s: no frame starts at zero", q.ID)
					}
				}
				if size == [2]int{32, 16} {
					n := len(protocol.LZSS(protocol.ILedPictureProgram(p.Show.Frames, p.Show.Delays, protocol.ModeStatic, 0)))
					t.Logf("%s part %d: %d frames, %d bytes", q.ID, i, len(p.Show.Frames), n)
					if n > 16000 {
						t.Errorf("%s part %d is %d bytes: too slow to send in time", q.ID, i, n)
					}
				}
			}
			if at != Tail {
				t.Fatalf("%s ends at %v", q.ID, at)
			}
		}
	}
	if n := len(WarmUps()); n != len(fillers)+len(quietShows) {
		t.Fatalf("only %d warm-ups exist", n)
	}
}

func TestPartFrom(t *testing.T) {
	parts, _ := Sequences[0].Parts(Params{W: 32, H: 16})
	z := parts[4]
	r, ok := z.From(-6500 * time.Millisecond)
	if !ok || r.At != -6*time.Second || r.At+r.Dur != 10*time.Second || len(r.Show.Frames) != len(z.Show.Frames)-4 {
		t.Fatalf("%v %v %v %d", ok, r.At, r.Dur, len(r.Show.Frames))
	}
	if _, ok := z.From(11 * time.Second); ok {
		t.Fatal("nothing is left after the end")
	}
}

// TestSequenceGIFs writes previews to the folder in SEQ_GIF.
func TestSequenceGIFs(t *testing.T) {
	dir := os.Getenv("SEQ_GIF")
	if dir == "" {
		t.Skip("set SEQ_GIF=folder")
	}
	const cell = 8
	pal := color.Palette{color.RGBA{0, 0, 0, 255}, color.RGBA{24, 24, 24, 255}}
	for r := 0; r < 6; r++ {
		for g := 0; g < 7; g++ {
			for b := 0; b < 6; b++ {
				pal = append(pal, color.RGBA{uint8(r * 51), uint8(g * 255 / 6), uint8(b * 51), 255})
			}
		}
	}
	for _, q := range Sequences {
		s, err := q.Preview(Params{W: 32, H: 16})
		if err != nil {
			t.Fatal(err)
		}
		out := &gif.GIF{}
		for i, f := range s.Frames {
			img := image.NewPaletted(image.Rect(0, 0, f.W*cell, f.H*cell), pal)
			for k, p := range f.Px {
				ci := uint8(1)
				if p != black {
					ci = uint8(pal.Index(color.RGBA{p[0], p[1], p[2], 255}))
				}
				for y := 1; y < cell-1; y++ {
					for x := 1; x < cell-1; x++ {
						if (x < 2 || x > cell-3) && (y < 2 || y > cell-3) {
							continue
						}
						img.Pix[(k/f.W*cell+y)*img.Stride+k%f.W*cell+x] = ci
					}
				}
			}
			out.Image = append(out.Image, img)
			out.Delay = append(out.Delay, max(2, s.Delays[i]/10))
		}
		fh, err := os.Create(filepath.Join(dir, q.ID+".gif"))
		if err != nil {
			t.Fatal(err)
		}
		if err := gif.EncodeAll(fh, out); err != nil {
			t.Fatal(err)
		}
		fh.Close()
	}
}
