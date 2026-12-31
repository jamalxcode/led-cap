package art

import (
	"testing"

	"github.com/jamalxcode/led-cap/protocol"
)

var red = protocol.RGB{255, 0, 0}

func TestEditAndSave(t *testing.T) {
	e := NewEditor(*New(32, 16), 32, 16)
	e.Begin()
	e.Line(0, 0, 31, 15, red)
	n := 0
	for _, p := range e.Frame().Px {
		if p == red {
			n++
		}
	}
	if n != 32 {
		t.Fatalf("line lit %d LEDs", n)
	}
	if err := e.AddFrame(); err != nil || e.Cur != 1 {
		t.Fatal(err)
	}
	e.Begin()
	e.Fill(31, 0, protocol.RGB{0, 0, 255}) // only above the diagonal
	if e.Frame().Px[15*32] != (protocol.RGB{}) || e.D.Frames[0].Px[31] != (protocol.RGB{}) {
		t.Fatal("fill leaked")
	}
	d := e.Drawing()
	d.Name = "Line"
	l := ParseList(FormatList([]Drawing{d}))
	if len(l) != 1 || l[0].Name != "Line" || len(l[0].Frames) != 2 || l[0].Frames[1].Px[31] != (protocol.RGB{0, 0, 255}) {
		t.Fatalf("round trip: %+v", l)
	}
	e.Undo()
	e.Undo()
	if len(e.D.Frames) != 1 || e.Cur != 0 {
		t.Fatal("undo of add frame")
	}
	e.Undo()
	if e.Frame().Px[0] != (protocol.RGB{}) || e.Undo() {
		t.Fatal("undo to empty")
	}
	for i := 0; i < 40; i++ {
		e.AddFrame()
	}
	if len(e.D.Frames) != MaxFrames {
		t.Fatalf("%d frames", len(e.D.Frames))
	}
}

func TestShiftWrapsAndShowFits(t *testing.T) {
	e := NewEditor(*New(32, 16), 32, 16)
	e.Line(0, 0, 0, 0, red)
	e.Shift(-1, -1)
	if e.Frame().Px[15*32+31] != red {
		t.Fatal("shift should wrap")
	}
	s := e.Drawing().Show(64, 32)
	if s.Frames[0].W != 64 || s.Frames[0].H != 32 || s.Frames[0].Px[23*64+47] != red {
		t.Fatal("drawing should be centred on a bigger panel")
	}
	if ParseList(`[{"w":2,"h":1,"frames":["12"]},5]`) != nil || ParseList("junk") != nil {
		t.Fatal("damaged drawings should be skipped")
	}
}
