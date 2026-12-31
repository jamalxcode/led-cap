// Package art is the pixel editor's model: a drawing of one or more frames,
// the editing tools with undo, and how drawings are saved.
package art

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
)

const (
	maxUndo = 60
	// MaxFrames is the longest animation.
	MaxFrames = render.MaxFrames
)

// Drawing is a picture or animation drawn in the app.
type Drawing struct {
	Name   string
	Delay  int // ms per frame
	Frames []protocol.Frame444
}

// New is an empty drawing.
func New(w, h int) *Drawing {
	return &Drawing{Delay: 300, Frames: []protocol.Frame444{blank(w, h)}}
}

func blank(w, h int) protocol.Frame444 {
	return protocol.Frame444{W: w, H: h, Px: make([]protocol.RGB, w*h)}
}

func copyFrame(f protocol.Frame444) protocol.Frame444 {
	f.Px = slices.Clone(f.Px)
	return f
}

type saved struct {
	Name   string   `json:"name"`
	W      int      `json:"w"`
	H      int      `json:"h"`
	Delay  int      `json:"delay"`
	Frames []string `json:"frames"` // three hex digits per LED, row by row
}

// MarshalJSON stores the colours the cap can show: 4 bits per channel.
func (d Drawing) MarshalJSON() ([]byte, error) {
	s := saved{Name: d.Name, W: d.Frames[0].W, H: d.Frames[0].H, Delay: d.Delay}
	for _, f := range d.Frames {
		var sb strings.Builder
		for _, c := range f.Px {
			fmt.Fprintf(&sb, "%x%x%x", protocol.RGB444(c[0]), protocol.RGB444(c[1]), protocol.RGB444(c[2]))
		}
		s.Frames = append(s.Frames, sb.String())
	}
	return json.Marshal(s)
}

// UnmarshalJSON reads a saved drawing.
func (d *Drawing) UnmarshalJSON(b []byte) error {
	var s saved
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if s.W < 1 || s.H < 1 || s.W > 1024 || s.H > 64 || len(s.Frames) == 0 || len(s.Frames) > MaxFrames {
		return errors.New("damaged drawing")
	}
	out := Drawing{Name: s.Name, Delay: min(max(s.Delay, 20), 5000)}
	for _, h := range s.Frames {
		if len(h) != s.W*s.H*3 {
			return errors.New("damaged drawing")
		}
		f := blank(s.W, s.H)
		for i := range f.Px {
			v, err := strconv.ParseUint(h[i*3:i*3+3], 16, 16)
			if err != nil {
				return errors.New("damaged drawing")
			}
			f.Px[i] = protocol.RGB{uint8(v>>8) * 17, uint8(v>>4&15) * 17, uint8(v&15) * 17}
		}
		out.Frames = append(out.Frames, f)
	}
	*d = out
	return nil
}

// ParseList reads saved drawings, skipping damaged ones.
func ParseList(s string) []Drawing {
	var raw []json.RawMessage
	json.Unmarshal([]byte(s), &raw)
	var out []Drawing
	for _, r := range raw {
		var d Drawing
		if json.Unmarshal(r, &d) == nil {
			out = append(out, d)
		}
	}
	return out
}

// FormatList is the text to save for a list of drawings.
func FormatList(l []Drawing) string {
	if len(l) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(l)
	return string(b)
}

// Show makes the drawing sendable, centred on a w×h panel.
func (d Drawing) Show(w, h int) party.Show {
	s := party.Show{Mode: protocol.ModeStatic}
	for _, f := range d.Frames {
		s.Frames = append(s.Frames, fit(f, w, h))
		s.Delays = append(s.Delays, d.Delay)
	}
	return s
}

func fit(f protocol.Frame444, w, h int) protocol.Frame444 {
	out := blank(w, h)
	dx, dy := (w-f.W)/2, (h-f.H)/2
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			if X, Y := x+dx, y+dy; X >= 0 && Y >= 0 && X < w && Y < h {
				out.Px[Y*w+X] = f.Px[y*f.W+x]
			}
		}
	}
	return out
}

// Editor changes a drawing, one frame at a time.
type Editor struct {
	D    Drawing
	Cur  int // the frame being edited
	undo []state
}

type state struct {
	frames []protocol.Frame444
	cur    int
}

// NewEditor starts with a copy of d, fitted to the panel.
func NewEditor(d Drawing, w, h int) *Editor {
	frames := make([]protocol.Frame444, len(d.Frames))
	for i, f := range d.Frames {
		frames[i] = fit(f, w, h)
	}
	d.Frames = frames
	return &Editor{D: d}
}

// Drawing is a copy of what has been drawn so far.
func (e *Editor) Drawing() Drawing {
	d := e.D
	d.Frames = e.snapshot()
	return d
}

func (e *Editor) snapshot() []protocol.Frame444 {
	out := make([]protocol.Frame444, len(e.D.Frames))
	for i, f := range e.D.Frames {
		out[i] = copyFrame(f)
	}
	return out
}

// Begin remembers the drawing for Undo; call it at the start of a stroke.
func (e *Editor) Begin() {
	e.undo = append(e.undo, state{e.snapshot(), e.Cur})
	if len(e.undo) > maxUndo {
		e.undo = e.undo[1:]
	}
}

// Undo goes back one step.
func (e *Editor) Undo() bool {
	if len(e.undo) == 0 {
		return false
	}
	s := e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	e.D.Frames, e.Cur = s.frames, s.cur
	return true
}

// Frame is the frame being edited.
func (e *Editor) Frame() protocol.Frame444 { return e.D.Frames[e.Cur] }

func (e *Editor) set(x, y int, c protocol.RGB) {
	f := e.Frame()
	if x >= 0 && y >= 0 && x < f.W && y < f.H {
		f.Px[y*f.W+x] = c
	}
}

// Line paints from one LED to another, so a quick drag leaves no gaps.
func (e *Editor) Line(x0, y0, x1, y1 int, c protocol.RGB) {
	n := max(abs(x1-x0), abs(y1-y0), 1)
	for i := 0; i <= n; i++ {
		e.set(x0+round(x1-x0, i, n), y0+round(y1-y0, i, n), c)
	}
}

func abs(v int) int { return max(v, -v) }

func round(d, i, n int) int {
	if d < 0 {
		return -round(-d, i, n)
	}
	return (2*d*i + n) / (2 * n)
}

// Fill floods the area of one colour around x, y.
func (e *Editor) Fill(x, y int, c protocol.RGB) {
	f := e.Frame()
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return
	}
	from := f.Px[y*f.W+x]
	if from == c {
		return
	}
	todo := [][2]int{{x, y}}
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if p[0] < 0 || p[1] < 0 || p[0] >= f.W || p[1] >= f.H || f.Px[p[1]*f.W+p[0]] != from {
			continue
		}
		f.Px[p[1]*f.W+p[0]] = c
		todo = append(todo, [2]int{p[0] + 1, p[1]}, [2]int{p[0] - 1, p[1]}, [2]int{p[0], p[1] + 1}, [2]int{p[0], p[1] - 1})
	}
}

// Clear blacks out the frame.
func (e *Editor) Clear() {
	e.Begin()
	clear(e.Frame().Px)
}

// Shift moves the frame's picture, wrapping around the edges.
func (e *Editor) Shift(dx, dy int) {
	e.Begin()
	f := e.Frame()
	old := slices.Clone(f.Px)
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			f.Px[((y+dy)%f.H+f.H)%f.H*f.W+((x+dx)%f.W+f.W)%f.W] = old[y*f.W+x]
		}
	}
}

// AddFrame puts a copy of this frame after it and selects it.
func (e *Editor) AddFrame() error {
	if len(e.D.Frames) >= MaxFrames {
		return fmt.Errorf("an animation can have at most %d frames", MaxFrames)
	}
	e.Begin()
	e.D.Frames = slices.Insert(e.D.Frames, e.Cur+1, copyFrame(e.Frame()))
	e.Cur++
	return nil
}

// DeleteFrame removes this frame; the last one is only cleared.
func (e *Editor) DeleteFrame() {
	if len(e.D.Frames) == 1 {
		e.Clear()
		return
	}
	e.Begin()
	e.D.Frames = slices.Delete(e.D.Frames, e.Cur, e.Cur+1)
	e.Cur = min(e.Cur, len(e.D.Frames)-1)
}

// Select picks the frame to edit.
func (e *Editor) Select(i int) { e.Cur = min(max(i, 0), len(e.D.Frames)-1) }
