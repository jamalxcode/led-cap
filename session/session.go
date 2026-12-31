// Package session runs the conversation with a cap over any Bluetooth transport:
// framing replies, uploads with acknowledgements, and both protocol dialects.
// The Mac app (tinygo bluetooth) and the Android app (Android BLE via gomobile) share it.
package session

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jamalxcode/led-cap/protocol"
)

// Dialect is which command set the cap speaks.
type Dialect string

const (
	DialectCoolLEDX Dialect = "coolledx" // text uploads, 1-bit colour planes
	DialectILed     Dialect = "iled"     // program uploads, RGB444 + LZSS + CRC (iLedClock, iLedHat…)
)

// DialectFor guesses the dialect from the advertised name.
func DialectFor(name string) Dialect {
	if strings.HasPrefix(strings.ToLower(name), "iled") {
		return DialectILed
	}
	return DialectCoolLEDX
}

// Transport writes one Bluetooth GATT write to characteristic FFF1.
type Transport interface {
	WriteChunk(b []byte, withResponse bool) error
}

// Session talks to one connected cap. Feed every FFF1 notification to OnNotify.
type Session struct {
	Log       func(string)  // optional packet log
	ChunkSize int           // bytes per GATT write (MTU - 3)
	Pace      time.Duration // pause after each write-without-response

	t       Transport
	replies chan []byte // unframed reply payloads
	raw     chan struct{}
	asm     []byte
	asmMu   sync.Mutex
	mu      sync.Mutex
	noResp  bool // characteristic refused write-with-response
	pkgSize int

	// OnDead is called once, on its own goroutine, when the cap stops answering
	// or a write fails, so the app can reconnect. Set it before sending.
	OnDead   func(why error)
	deadOnce sync.Once
	dialect  atomic.Value

	closed    chan struct{} // closed by Abort
	closeOnce sync.Once
	rate      float64   // compressed bytes per second, measured on uploads (guarded by mu)
	holdUntil time.Time // when the cap should get the last packet (guarded by mu)
}

// ErrClosed is returned once the connection is gone.
var ErrClosed = errors.New("the connection to the cap was lost")

// Abort ends the session: anything waiting for the cap fails with ErrClosed at once.
func (c *Session) Abort() { c.closeOnce.Do(func() { close(c.closed) }) }

// Dialect is the command set in use; SetDialect changes it.
func (c *Session) Dialect() Dialect     { return c.dialect.Load().(Dialect) }
func (c *Session) SetDialect(d Dialect) { c.dialect.Store(d) }

const (
	writeTimeout = 5 * time.Second
	maxResends   = 50      // packets the cap may ask for again in one upload
	maxReply     = 1 << 16 // an unfinished reply longer than this is noise
)

// dead reports that the link is no use any more. The session is closed, so
// everything queued behind this fails at once instead of timing out in turn.
func (c *Session) dead(why error) error {
	if c.Closed() {
		return ErrClosed
	}
	c.logf("giving up on this connection: %v", why)
	c.Abort()
	c.deadOnce.Do(func() {
		if c.OnDead != nil {
			go c.OnDead(why)
		}
	})
	return why
}

var errWriteTimeout = errors.New("the cap stopped accepting data")

// writeChunk is one Bluetooth write that can't hang: it ends when the write
// does, when the connection is lost, or after writeTimeout.
func (c *Session) writeChunk(b []byte, withResp bool) error {
	done := make(chan error, 1)
	go func() { done <- c.t.WriteChunk(b, withResp) }()
	t := time.NewTimer(writeTimeout)
	defer t.Stop()
	select {
	case err := <-done:
		return err
	case <-c.closed:
		return ErrClosed
	case <-t.C:
		return errWriteTimeout
	}
}

// Closed reports whether Abort was called.
func (c *Session) Closed() bool {
	select {
	case <-c.closed:
		return true
	default:
		return false
	}
}

// Effects lists the effects offered for a dialect. Only the ones known to work
// on iLed caps are offered there.
func Effects(d Dialect) []protocol.Mode {
	if d == DialectILed {
		return []protocol.Mode{protocol.ModeLeft, protocol.ModeRight, protocol.ModeStatic}
	}
	return []protocol.Mode{protocol.ModeLeft, protocol.ModeRight, protocol.ModeUp, protocol.ModeDown,
		protocol.ModeStatic, protocol.ModeSnowflake, protocol.ModePicture, protocol.ModeLaser}
}

// New starts a session on a transport.
func New(t Transport, d Dialect, chunkSize int) *Session {
	s := &Session{ChunkSize: chunkSize, t: t,
		replies: make(chan []byte, 32), raw: make(chan struct{}, 32), closed: make(chan struct{})}
	s.dialect.Store(d)
	return s
}

// Speed sets the scroll speed (CoolLEDX caps; iLed caps take it with the next upload).
func (c *Session) Speed(v byte) error {
	if c.Dialect() == DialectILed {
		return nil
	}
	return c.Write(protocol.Speed(v), false)
}

// SendFrame shows full-colour rendered text. panelW is the visible width.
func (c *Session) SendFrame(f protocol.Frame444, textLen int, mode protocol.Mode, panelW int, speed byte, progress func(i, n int)) error {
	if c.Dialect() == DialectILed {
		if mode == protocol.ModeStatic && f.W > panelW {
			f = f.Crop((f.W-panelW)/2, panelW)
		}
		return c.SendPicture([]protocol.Frame444{f}, []int{0}, mode, speed, progress)
	}
	return c.SendText(textLen, protocol.GridFromText(f), mode, panelW, speed, progress)
}

func (c *Session) logf(format string, a ...any) {
	if c.Log != nil {
		c.Log(fmt.Sprintf(format, a...))
	}
}

// brief keeps log lines short: uploads are kilobytes long.
func brief(b []byte) string {
	if len(b) > 48 {
		return fmt.Sprintf("% x … (%d bytes)", b[:48], len(b))
	}
	return fmt.Sprintf("% x", b)
}

// OnNotify reassembles 01…03 frames from notifications.
func (c *Session) OnNotify(b []byte) {
	c.logf("← %s", brief(b))
	select {
	case c.raw <- struct{}{}:
	default:
	}
	c.asmMu.Lock()
	defer c.asmMu.Unlock()
	c.asm = append(c.asm, b...)
	if len(c.asm) > maxReply {
		c.asm = c.asm[:0]
		return
	}
	for {
		start := -1
		for i, x := range c.asm {
			if x == 0x01 {
				start = i
				break
			}
		}
		if start < 0 {
			c.asm = c.asm[:0]
			return
		}
		end := -1
		for i := start + 1; i < len(c.asm); i++ {
			if c.asm[i] == 0x03 {
				end = i
				break
			}
		}
		if end < 0 {
			c.asm = append(c.asm[:0], c.asm[start:]...)
			return
		}
		if p, ok := protocol.Unframe(c.asm[start : end+1]); ok && len(p) > 0 {
			select {
			case c.replies <- p:
			default:
			}
		}
		c.asm = append(c.asm[:0], c.asm[end+1:]...)
	}
}

func (c *Session) drain() {
	for {
		select {
		case <-c.replies:
		case <-c.raw:
		default:
			return
		}
	}
}

// writeFrame sends one framed packet in ChunkSize pieces. The iLed dialect
// tries write-with-response first, like the official app, and falls back.
func (c *Session) writeFrame(frame []byte) error {
	if c.Closed() {
		return ErrClosed
	}
	c.logf("→ %s", brief(frame))
	withResp := c.Dialect() == DialectILed && !c.noResp
	size := max(c.ChunkSize, 20)
	for i := 0; i < len(frame); i += size {
		part := frame[i:min(i+size, len(frame))]
		if withResp {
			err := c.writeChunk(part, true)
			if err == nil {
				continue
			}
			if i != 0 || errors.Is(err, errWriteTimeout) || errors.Is(err, ErrClosed) {
				return c.dead(err)
			}
			c.logf("write-with-response refused (%v), using write-without-response", err)
			c.noResp, withResp = true, false
		}
		if err := c.writeChunk(part, false); err != nil {
			return c.dead(err)
		}
		if c.Pace > 0 {
			time.Sleep(c.Pace)
		}
	}
	return nil
}

// Write sends one framed packet. With wantAck it waits (up to 1.5 s) for any notification.
func (c *Session) Write(frame []byte, wantAck bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.drain()
	if err := c.writeFrame(frame); err != nil {
		return err
	}
	if wantAck {
		select {
		case <-c.raw:
		case <-time.After(1500 * time.Millisecond):
			c.logf("(no reply, continuing)")
		case <-c.closed:
			return ErrClosed
		}
	}
	return nil
}

// request sends a frame and waits for the reply whose first byte is cmd. Caller holds c.mu.
func (c *Session) request(frame []byte, cmd byte, timeout time.Duration) ([]byte, error) {
	c.drain()
	if err := c.writeFrame(frame); err != nil {
		return nil, err
	}
	deadline := time.After(timeout)
	for {
		select {
		case p := <-c.replies:
			if p[0] == cmd {
				return p, nil
			}
		case <-deadline:
			return nil, nil
		case <-c.closed:
			return nil, ErrClosed
		}
	}
}

func (c *Session) requestRetry(frame []byte, cmd byte, tries int) ([]byte, error) {
	for i := 0; i < tries; i++ {
		p, err := c.request(frame, cmd, 5*time.Second)
		if err != nil || p != nil {
			return p, err
		}
		c.logf("no reply to 0x%02x, retrying", cmd)
	}
	return nil, c.dead(fmt.Errorf("the cap did not answer (command 0x%02x)", cmd))
}

// Brightness sets brightness in the cap's dialect.
func (c *Session) Brightness(v byte) error {
	if c.Dialect() == DialectILed {
		return c.Write(protocol.ILedBrightness(max(v, 5)), false)
	}
	return c.Write(protocol.Brightness(v), false)
}

// Power switches the screen.
func (c *Session) Power(on bool) error {
	if c.Dialect() == DialectILed {
		return c.Write(protocol.ILedPower(on), false)
	}
	return c.Write(protocol.Power(on), false)
}

// SendText shows a rendered grid. panelW is the visible width; speed 0..255.
func (c *Session) SendText(textLen int, g *protocol.Grid, mode protocol.Mode, panelW int, speed byte, progress func(i, n int)) error {
	if c.Dialect() == DialectILed {
		return c.sendILed(g, mode, panelW, speed, progress)
	}
	chunks := protocol.Chunks(protocol.CmdText, protocol.TextPayload(textLen, protocol.Planes(g)))
	for i, ch := range chunks {
		if err := c.Write(ch, true); err != nil {
			return err
		}
		if progress != nil {
			progress(i+1, len(chunks))
		}
	}
	if err := c.Write(protocol.Speed(speed), false); err != nil {
		return err
	}
	return c.Write(protocol.SetMode(mode), false)
}

func (c *Session) sendILed(g *protocol.Grid, mode protocol.Mode, panelW int, speed byte, progress func(i, n int)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ensurePackageSize()
	prog := protocol.ILedProgram(g, mode, panelW, speed)
	err := c.uploadILed(prog, progress)
	if _, rejected := err.(rejectedError); rejected && mode != protocol.ModeStatic {
		c.logf("cap refused the wide picture; trying a small Mac-rendered animation instead")
		err = c.uploadILed(protocol.ILedAnimationProgram(g, mode, panelW, speed, 16), progress)
	}
	return err
}

type rejectedError struct{ status byte }

func (e rejectedError) Error() string {
	return fmt.Sprintf("the cap rejected the upload (status %d)", e.status)
}

// uploadILed sends a start packet and the data packets of one program. Caller holds c.mu.
func (c *Session) uploadILed(prog []byte, progress func(i, n int)) error {
	packets := protocol.ILedData(prog, c.pkgSize)
	c.logf("program %d bytes → %d packet(s) of up to %d", len(prog), len(packets), c.pkgSize)

	p, err := c.requestRetry(protocol.ILedStart(prog), protocol.ILedCmdStartProgram, 3)
	if err != nil {
		return err
	}
	if len(p) > 1 {
		switch p[1] {
		case 0:
		case 1:
			c.logf("the cap already has this program")
			return nil
		default:
			return rejectedError{p[1]}
		}
	}
	total := 0
	for _, p := range packets {
		total += len(p)
	}
	began, held, resends := time.Now(), time.Duration(0), 0
	for idx := 0; idx < len(packets); {
		if !c.holdUntil.IsZero() {
			// The cap starts playing when it has the last packet, so time that
			// one. Any spare time is spread over all packets, to avoid one long
			// silence in the middle of an upload.
			rest := 0
			for _, p := range packets[idx:] {
				rest += len(p)
			}
			need := time.Duration(float64(rest) / c.speed() * float64(time.Second))
			if wait := (time.Until(c.holdUntil) - need) / time.Duration(len(packets)-idx); wait > 0 {
				select {
				case <-time.After(wait):
				case <-c.closed:
					return ErrClosed
				}
				held += wait
			}
		}
		p, err := c.requestRetry(packets[idx], protocol.ILedCmdProgramData, 3)
		if err != nil {
			return err
		}
		st := byte(0)
		if len(p) > 4 {
			st = p[4]
		}
		switch st {
		case 0:
			idx++
			if progress != nil {
				progress(idx, len(packets))
			}
		case 1:
			if len(p) > 3 {
				idx = int(p[2])<<8 | int(p[3])
			}
			if resends++; resends > maxResends || idx >= len(packets) {
				return errors.New("the cap kept asking for the same data")
			}
		default:
			return fmt.Errorf("the cap reported an upload error (status %d)", st)
		}
	}
	if d := (time.Since(began) - held).Seconds(); d > 0 {
		c.rate = float64(total) / d
	}
	return nil
}

// speed is the measured upload rate in bytes per second, or a cautious guess. Caller holds c.mu.
func (c *Session) speed() float64 {
	if c.rate > 0 {
		return c.rate
	}
	return 3000
}

// UploadTime estimates how long an animation takes to send.
func (c *Session) UploadTime(frames []protocol.Frame444, delays []int) time.Duration {
	n := len(protocol.LZSS(protocol.ILedPictureProgram(frames, delays, protocol.ModeStatic, 0)))
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Duration(float64(n) / c.speed() * float64(time.Second))
}

// SendTimed sends an animation to an iLed cap so that it starts playing at start:
// everything goes ahead of time except the last packet. Unlike SendPicture it
// never drops frames; if the cap refuses the size, Rejected(err) is true.
func (c *Session) SendTimed(frames []protocol.Frame444, delays []int, start time.Time, progress func(i, n int)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ensurePackageSize()
	c.holdUntil = start
	defer func() { c.holdUntil = time.Time{} }()
	return c.uploadILed(protocol.ILedPictureProgram(frames, delays, protocol.ModeStatic, 0), progress)
}

// Rejected reports whether err means the cap refused an upload, usually for its size.
func Rejected(err error) bool {
	var r rejectedError
	return errors.As(err, &r)
}

// ensurePackageSize asks an iLed cap for its upload chunk size once. Caller holds c.mu.
func (c *Session) ensurePackageSize() {
	if c.pkgSize != 0 {
		return
	}
	c.pkgSize = 1024
	if p, err := c.request(protocol.ILedDeviceInfo(), protocol.ILedCmdDeviceInfo, 3*time.Second); err == nil && p != nil {
		c.logf("device info: % x", p)
		if n := protocol.ILedPackageSize(p); n > 0 {
			c.pkgSize = n
		}
	}
}

// SendPicture shows a picture. One frame uses the effect in mode (static or a scroll);
// several frames play as an animation. If the cap refuses an animation as too big,
// it is retried with half the frames.
func (c *Session) SendPicture(frames []protocol.Frame444, delays []int, mode protocol.Mode, speed byte, progress func(i, n int)) error {
	if len(frames) == 0 {
		return errors.New("no picture")
	}
	if c.Dialect() != DialectILed {
		// CoolLEDX caps: 1 bit per colour, first frame only
		g := protocol.GridFrom444(frames[0])
		chunks := protocol.Chunks(protocol.CmdImage, protocol.ImagePayload(protocol.Planes(g)))
		for i, ch := range chunks {
			if err := c.Write(ch, true); err != nil {
				return err
			}
			if progress != nil {
				progress(i+1, len(chunks))
			}
		}
		if err := c.Write(protocol.Speed(speed), false); err != nil {
			return err
		}
		return c.Write(protocol.SetMode(mode), false)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ensurePackageSize()
	for {
		err := c.uploadILed(protocol.ILedPictureProgram(frames, delays, mode, speed), progress)
		if _, rejected := err.(rejectedError); rejected && len(frames) > 1 {
			frames, delays = protocol.HalveFrames(frames, delays)
			c.logf("cap refused the animation; retrying with %d frames", len(frames))
			continue
		}
		return err
	}
}
