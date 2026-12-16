package protocol_test

import (
	"testing"

	. "github.com/jamalxcode/led-cap/protocol"

	"github.com/jamalxcode/led-cap/render"
)

func TestILedProgramSizes(t *testing.T) {
	for _, text := range []string{"HI", "HELLO WORLD", "THIS IS A MUCH LONGER MESSAGE FOR THE CAP"} {
		g, err := render.Text(text, render.Options{Height: 16, MinWidth: 32, Color: "rainbow", Bold: true})
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range []Mode{ModeStatic, ModeLeft, ModeRight} {
			prog := ILedProgram(g, m, 32, 128)
			if len(prog) > 40000 {
				t.Errorf("%q mode %d: program too big (%d B)", text, m, len(prog))
			}
			comp := LZSS(prog)
			if !bytesEqual(UnLZSS(comp), prog) {
				t.Fatalf("%q mode %d: LZSS round trip failed", text, m)
			}
			t.Logf("%-45q mode %d: program %6d B, compressed %6d B, %d packets", text, m, len(prog), len(comp), len(ILedData(prog, 1024)))
		}
	}
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
