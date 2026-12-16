package session

import (
	"bytes"
	"sync"
	"testing"

	"github.com/jamalxcode/led-cap/protocol"
)

// fakeCap behaves like an iLedHat: it reassembles frames from GATT writes,
// answers device info, start and data packets, and keeps the uploaded program.
type fakeCap struct {
	mu        sync.Mutex
	s         *Session
	buf       []byte
	refuseBig int // start packets for programs bigger than this get status 3
	comp      []byte
	wantLen   int
	program   []byte
	starts    int
	refuseAck bool
}

func (f *fakeCap) WriteChunk(b []byte, withResponse bool) error {
	if withResponse && f.refuseAck {
		return errWriteNotPermitted
	}
	f.mu.Lock()
	f.buf = append(f.buf, b...)
	var frames [][]byte
	for {
		end := bytes.IndexByte(f.buf, 0x03)
		if end < 0 {
			break
		}
		frames = append(frames, append([]byte(nil), f.buf[:end+1]...))
		f.buf = f.buf[end+1:]
	}
	f.mu.Unlock()
	for _, fr := range frames {
		f.handle(fr)
	}
	return nil
}

type writeErr string

func (e writeErr) Error() string { return string(e) }

const errWriteNotPermitted = writeErr("ATT error 0x03 (Write Not Permitted)")

func (f *fakeCap) reply(p []byte) {
	fr := protocol.Frame(p)
	go func() { // notifications arrive on another thread, in pieces
		for i := 0; i < len(fr); i += 7 {
			f.s.OnNotify(fr[i:min(i+7, len(fr))])
		}
	}()
}

func (f *fakeCap) handle(frame []byte) {
	p, ok := protocol.Unframe(frame)
	if !ok {
		return
	}
	switch p[0] {
	case protocol.ILedCmdDeviceInfo:
		info := make([]byte, 30)
		info[0], info[19], info[20] = 0x1f, 0x01, 0x00 // package size 256
		f.reply(info)
	case protocol.ILedCmdStartProgram:
		f.starts++
		n := int(p[5])<<24 | int(p[6])<<16 | int(p[7])<<8 | int(p[8])
		if f.refuseBig > 0 && n > f.refuseBig {
			f.reply([]byte{0x02, 3})
			return
		}
		f.wantLen, f.comp = n, nil
		f.reply([]byte{0x02, 0})
	case protocol.ILedCmdProgramData:
		idx := int(p[6])<<8 | int(p[7])
		l := int(p[8])<<8 | int(p[9])
		chunk := p[10 : 10+l]
		if protocol.XOR(p[1:len(p)-1]) != p[len(p)-1] {
			f.reply([]byte{0x03, 0, byte(idx >> 8), byte(idx), 3})
			return
		}
		f.comp = append(f.comp, chunk...)
		total := int(p[2])<<24 | int(p[3])<<16 | int(p[4])<<8 | int(p[5])
		if len(f.comp) == total {
			f.program = protocol.UnLZSS(f.comp)
		}
		f.reply([]byte{0x03, 0, byte(idx >> 8), byte(idx), 0})
	}
}

func testFrame(w int) protocol.Frame444 {
	f := protocol.Frame444{W: w, H: 16, Px: make([]protocol.RGB, w*16)}
	for i := range f.Px {
		if i%7 == 0 {
			f.Px[i] = protocol.RGB{255, 128, 0}
		}
	}
	return f
}

func TestILedUploadAgainstFakeCap(t *testing.T) {
	fc := &fakeCap{refuseAck: true}
	s := New(fc, DialectILed, 20)
	fc.s = s
	f := testFrame(120)
	var last, total int
	if err := s.SendFrame(f, 10, protocol.ModeLeft, 32, 200, func(i, n int) { last, total = i, n }); err != nil {
		t.Fatal(err)
	}
	want := protocol.ILedPictureProgram([]protocol.Frame444{f}, []int{0}, protocol.ModeLeft, 200)
	if !bytes.Equal(fc.program, want) {
		t.Fatalf("cap received %d bytes, want %d", len(fc.program), len(want))
	}
	if last != total || total == 0 {
		t.Fatalf("progress %d/%d", last, total)
	}
	if !s.noResp {
		t.Fatal("should have fallen back to write-without-response")
	}
}

func TestStaticTextIsCroppedToPanel(t *testing.T) {
	fc := &fakeCap{}
	s := New(fc, DialectILed, 180)
	fc.s = s
	if err := s.SendFrame(testFrame(100), 10, protocol.ModeStatic, 32, 0, nil); err != nil {
		t.Fatal(err)
	}
	want := protocol.ILedPictureProgram([]protocol.Frame444{testFrame(100).Crop(34, 32)}, []int{0}, protocol.ModeStatic, 0)
	if !bytes.Equal(fc.program, want) {
		t.Fatal("static text not cropped to the panel")
	}
}

func TestAnimationHalvedWhenRefused(t *testing.T) {
	fc := &fakeCap{refuseBig: 10000}
	s := New(fc, DialectILed, 180)
	fc.s = s
	frames := make([]protocol.Frame444, 32)
	delays := make([]int, 32)
	for i := range frames {
		frames[i], delays[i] = testFrame(32), 50
	}
	if err := s.SendPicture(frames, delays, protocol.ModeStatic, 0, nil); err != nil {
		t.Fatal(err)
	}
	if fc.starts != 3 || fc.program == nil { // 32 → 16 → 8 frames (8 KB fits)
		t.Fatalf("starts %d, got program %v", fc.starts, fc.program != nil)
	}
}
