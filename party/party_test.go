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
	if n := len(Presets); n != 50 {
		t.Fatalf("%d shows, want 50", n)
	}
	ids := map[string]bool{}
	for _, pr := range Presets {
		if ids[pr.ID] {
			t.Fatalf("duplicate id %s", pr.ID)
		}
		ids[pr.ID] = true
	}
	for _, size := range [][2]int{{32, 16}, {48, 16}, {64, 16}, {96, 16}, {32, 32}, {64, 32}, {16, 8}} {
		for _, params := range []Params{{}, {Name: "Sara"}, {Name: "Alexander the Great"}} {
			params.W, params.H = size[0], size[1]
			for _, pr := range Presets {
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
	}
	if _, err := Build("nope", Params{W: 32, H: 16}); err == nil {
		t.Fatal("unknown id accepted")
	}
}

// TestSheet writes a contact sheet when PARTY_SHEET is set.
func TestSheet(t *testing.T) {
	out := os.Getenv("PARTY_SHEET")
	if out == "" {
		t.Skip("set PARTY_SHEET=file.png")
	}
	presets := Presets
	const W, H, cell, cols = 32, 16, 5, 6
	frameIdx := []int{0, 2, 5}
	sheetW := (W*cell + 10) * cols
	rows := (len(presets)*len(frameIdx) + cols - 1) / cols
	img := image.NewRGBA(image.Rect(0, 0, sheetW, rows*(H*cell+10)))
	for i := range img.Pix {
		img.Pix[i] = 40
	}
	n := 0
	for _, pr := range presets {
		s, _ := Build(pr.ID, Params{Name: "Sara", W: W, H: H})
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

func TestFindThumbAndClockCountdown(t *testing.T) {
	if n := len(Find("  ")); n != len(Presets) {
		t.Fatalf("empty search found %d", n)
	}
	if r := Find("2027 FIRE"); len(r) != 1 {
		t.Fatalf("fireworks: %v", r)
	}
	if len(Find("zzz")) != 0 {
		t.Fatal("zzz found something")
	}
	for _, word := range []string{"2027", "YAY!"} {
		for _, short := range []bool{false, true} {
			s := ClockCountdown(Params{W: 32, H: 16}, 10, word, short)
			total := 0
			for _, d := range s.Delays[:10] {
				total += d
			}
			if total != 10000 || len(s.Frames) > render.MaxFrames {
				t.Fatalf("digits take %d ms, %d frames", total, len(s.Frames))
			}
		}
	}
	for _, pr := range Presets {
		s, _ := Build(pr.ID, Params{W: 32, H: 16})
		if f := s.Thumb(32); f.W != 32 || f.H != 16 {
			t.Fatalf("%s thumb %dx%d", pr.ID, f.W, f.H)
		}
	}
}

func TestPreviewDirections(t *testing.T) {
	f := protocol.Frame444{W: 40, H: 16, Px: make([]protocol.RGB, 640)}
	for i := range f.Px {
		f.Px[i] = protocol.RGB{255, 0, 0}
	}
	for _, m := range protocol.Modes {
		fr, d := Show{Frames: []protocol.Frame444{f}, Delays: []int{0}, Mode: m}.Preview(32)
		if len(fr) == 0 || len(fr) != len(d) || fr[0].W != 32 && m != protocol.ModeStatic {
			t.Fatalf("mode %v: %d frames", m, len(fr))
		}
	}
}
