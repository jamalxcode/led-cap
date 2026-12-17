package party

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
)

func TestAllShows(t *testing.T) {
	if len(Presets) != 25 {
		t.Fatalf("%d presets, want 25", len(Presets))
	}
	seen := map[string]bool{}
	for _, size := range [][2]int{{32, 16}, {48, 16}, {64, 16}, {96, 16}, {32, 32}, {64, 32}, {16, 8}} {
		for _, params := range []Params{{}, {Name: "Sara", Age: "7"}, {Name: "Alexander the Great", Age: "100"}} {
			params.W, params.H = size[0], size[1]
			for _, pr := range Presets {
				if seen[pr.ID] && size[0] == 32 && size[1] == 16 && params.Name == "" {
					t.Fatalf("duplicate id %s", pr.ID)
				}
				s, err := Build(pr.ID, params)
				if err != nil {
					t.Fatal(err)
				}
				if len(s.Frames) == 0 || len(s.Frames) != len(s.Delays) || len(s.Frames) > render.MaxFrames {
					t.Fatalf("%s %v: %d frames, %d delays", pr.ID, size, len(s.Frames), len(s.Delays))
				}
				if pr.Banner != s.Scrolls() {
					t.Fatalf("%s: banner=%v but scrolls=%v", pr.ID, pr.Banner, s.Scrolls())
				}
				lit := 0
				for _, f := range s.Frames {
					if f.H != params.H || (!pr.Banner && f.W != params.W) || len(f.Px) != f.W*f.H {
						t.Fatalf("%s %v: frame %dx%d", pr.ID, size, f.W, f.H)
					}
					for _, p := range f.Px {
						if p != (protocol.RGB{}) {
							lit++
						}
					}
				}
				if lit == 0 {
					t.Fatalf("%s %v: nothing lit", pr.ID, size)
				}
				if size == [2]int{32, 16} {
					prog := protocol.ILedPictureProgram(s.Frames, s.Delays, s.Mode, 128)
					if len(prog) > 40000 {
						t.Fatalf("%s: program %d bytes, too big for the cap", pr.ID, len(prog))
					}
				}
			}
		}
		for _, pr := range Presets {
			seen[pr.ID] = true
		}
	}
	if _, err := Build("nope", Params{W: 32, H: 16}); err == nil {
		t.Fatal("unknown id accepted")
	}
}

// TestSheet writes a contact sheet of every show (first frames) when PARTY_SHEET is set.
func TestSheet(t *testing.T) {
	out := os.Getenv("PARTY_SHEET")
	if out == "" {
		t.Skip("set PARTY_SHEET=file.png")
	}
	const W, H, cell, cols = 32, 16, 5, 6
	frameIdx := []int{0, 2, 5}
	sheetW := (W*cell + 10) * cols
	rows := (len(Presets)*len(frameIdx) + cols - 1) / cols
	img := image.NewRGBA(image.Rect(0, 0, sheetW, rows*(H*cell+10)))
	for i := range img.Pix {
		img.Pix[i] = 40
	}
	n := 0
	for _, pr := range Presets {
		s, _ := Build(pr.ID, Params{Name: "Sara", Age: "7", W: W, H: H})
		fr, _ := s.Preview(W)
		for _, k := range frameIdx {
			f := fr[min(k*len(fr)/6, len(fr)-1)]
			if !s.Scrolls() {
				f = fr[min(k, len(fr)-1)]
			} else {
				f = fr[min(len(fr)-1, k*len(fr)/len(frameIdx)+W)]
			}
			ox, oy := (n%cols)*(W*cell+10)+5, (n/cols)*(H*cell+10)+5
			for y := 0; y < H; y++ {
				for x := 0; x < W; x++ {
					p := f.Px[y*W+x]
					for dy := 0; dy < cell-1; dy++ {
						for dx := 0; dx < cell-1; dx++ {
							img.Set(ox+x*cell+dx, oy+y*cell+dy, color.RGBA{p[0], p[1], p[2], 255})
						}
					}
				}
			}
			n++
		}
	}
	fh, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	png.Encode(fh, img)
}
