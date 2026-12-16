// Package ble talks to the cap over Bluetooth LE (service FFF0, characteristic FFF1).
package ble

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"tinygo.org/x/bluetooth"

	"github.com/jamalxcode/led-cap/protocol"
)

var (
	serviceUUID = bluetooth.New16BitUUID(0xfff0)
	charUUID    = bluetooth.New16BitUUID(0xfff1)
)

// Dialect is which command set the cap speaks.
type Dialect string

const (
	DialectAuto     Dialect = "auto"
	DialectCoolLEDX Dialect = "coolledx" // text uploads, 1-bit colour planes
	DialectILed     Dialect = "iled"     // program uploads, RGB444 + LZSS + CRC (iLedClock, iLedHat…)
)

// Found is a device seen while scanning.
type Found struct {
	Name    string
	Address bluetooth.Address
	RSSI    int16
	Panel   protocol.PanelInfo
	HasInfo bool
}

// NamePrefixes are the advertised names the CoolLED1248 app family uses.
var NamePrefixes = []string{"CoolLED", "iLed"}

func matches(name, want string) bool {
	if want != "" {
		return strings.HasPrefix(strings.ToLower(name), strings.ToLower(want))
	}
	for _, p := range NamePrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// Scan looks for caps for the given duration. name filters by name prefix; empty = any CoolLED/iLed.
func Scan(d time.Duration, name string, stopAtFirst bool) ([]Found, error) {
	a := bluetooth.DefaultAdapter
	if err := a.Enable(); err != nil {
		return nil, fmt.Errorf("bluetooth: %w", err)
	}
	var (
		mu    sync.Mutex
		found = map[string]*Found{}
		order []string
	)
	timer := time.AfterFunc(d, func() { a.StopScan() })
	defer timer.Stop()
	err := a.Scan(func(a *bluetooth.Adapter, r bluetooth.ScanResult) {
		n := r.LocalName()
		if !matches(n, name) {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		k := r.Address.String()
		f, ok := found[k]
		if !ok {
			f = &Found{Name: n, Address: r.Address}
			found[k] = f
			order = append(order, k)
		}
		f.RSSI = r.RSSI
		for _, m := range r.ManufacturerData() {
			if info, ok := protocol.ParseManufacturerData(m.Data); ok {
				f.Panel, f.HasInfo = info, true
			}
		}
		if stopAtFirst {
			a.StopScan()
		}
	})
	if err != nil {
		return nil, err
	}
	out := make([]Found, 0, len(order))
	for _, k := range order {
		out = append(out, *found[k])
	}
	return out, nil
}

// Cap is a connected display.
type Cap struct {
	Found
	Dialect Dialect
	Log     func(string) // optional packet log

	dev     bluetooth.Device
	ch      bluetooth.DeviceCharacteristic
	replies chan []byte // unframed reply payloads
	raw     chan struct{}
	asm     []byte
	asmMu   sync.Mutex
	mu      sync.Mutex
	noResp  bool // characteristic refused write-with-response
	wsize   int  // bytes per GATT write (MTU - 3)
	pkgSize int
}

// DialectFor guesses the dialect from the advertised name.
func DialectFor(name string) Dialect {
	if strings.HasPrefix(strings.ToLower(name), "iled") {
		return DialectILed
	}
	return DialectCoolLEDX
}

// Connect scans for a cap (by name prefix, or any CoolLED/iLed) and connects to it.
func Connect(name string, timeout time.Duration) (*Cap, error) {
	devs, err := Scan(timeout, name, true)
	if err != nil {
		return nil, err
	}
	if len(devs) == 0 {
		return nil, errors.New("no cap found. Is it switched on, and is the phone app closed? The cap allows one connection at a time")
	}
	f := devs[0]
	dev, err := bluetooth.DefaultAdapter.Connect(f.Address, bluetooth.ConnectionParams{})
	if err != nil {
		return nil, fmt.Errorf("connect %s: %w", f.Name, err)
	}
	svcs, err := dev.DiscoverServices([]bluetooth.UUID{serviceUUID})
	if err != nil || len(svcs) == 0 {
		dev.Disconnect()
		return nil, fmt.Errorf("service FFF0 not found: %v", err)
	}
	chars, err := svcs[0].DiscoverCharacteristics([]bluetooth.UUID{charUUID})
	if err != nil || len(chars) == 0 {
		dev.Disconnect()
		return nil, fmt.Errorf("characteristic FFF1 not found: %v", err)
	}
	c := &Cap{Found: f, Dialect: DialectFor(f.Name), dev: dev, ch: chars[0],
		replies: make(chan []byte, 32), raw: make(chan struct{}, 32)}
	c.wsize = 20 // safe for the default BLE MTU
	if mtu, err := c.ch.GetMTU(); err == nil && mtu > 23 {
		c.wsize = min(int(mtu)-3, 180)
	}
	if err := c.ch.EnableNotifications(c.onNotify); err != nil {
		c.logf("notifications unavailable: %v", err)
	}
	return c, nil
}

func (c *Cap) logf(format string, a ...any) {
	if c.Log != nil {
		c.Log(fmt.Sprintf(format, a...))
	}
}

// onNotify reassembles 01…03 frames from notifications.
func (c *Cap) onNotify(b []byte) {
	c.logf("← % x", b)
	select {
	case c.raw <- struct{}{}:
	default:
	}
	c.asmMu.Lock()
	defer c.asmMu.Unlock()
	c.asm = append(c.asm, b...)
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

// Close disconnects.
func (c *Cap) Close() error { return c.dev.Disconnect() }

func (c *Cap) drain() {
	for {
		select {
		case <-c.replies:
		case <-c.raw:
		default:
			return
		}
	}
}

// writeFrame sends one framed packet in BLE-sized pieces. The iLed dialect
// prefers write-with-response, like the official app.
func (c *Cap) writeFrame(frame []byte) error {
	c.logf("→ % x", frame)
	withResp := c.Dialect == DialectILed && !c.noResp
	for i := 0; i < len(frame); i += c.wsize {
		part := frame[i:min(i+c.wsize, len(frame))]
		if withResp {
			if _, err := c.ch.Write(part); err == nil {
				continue
			} else if i == 0 {
				c.logf("write-with-response refused (%v), using write-without-response", err)
				c.noResp, withResp = true, false
			} else {
				return err
			}
		}
		if _, err := c.ch.WriteWithoutResponse(part); err != nil {
			return err
		}
		time.Sleep(15 * time.Millisecond)
	}
	return nil
}

// Write sends one framed packet. With wantAck it waits (up to 1.5 s) for any notification.
func (c *Cap) Write(frame []byte, wantAck bool) error {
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
		}
	}
	return nil
}

// request sends a frame and waits for the reply whose first byte is cmd. Caller holds c.mu.
func (c *Cap) request(frame []byte, cmd byte, timeout time.Duration) ([]byte, error) {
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
		}
	}
}

func (c *Cap) requestRetry(frame []byte, cmd byte, tries int) ([]byte, error) {
	for i := 0; i < tries; i++ {
		p, err := c.request(frame, cmd, 5*time.Second)
		if err != nil || p != nil {
			return p, err
		}
		c.logf("no reply to 0x%02x, retrying", cmd)
	}
	return nil, fmt.Errorf("the cap did not answer command 0x%02x", cmd)
}

// Brightness sets brightness in the cap's dialect.
func (c *Cap) Brightness(v byte) error {
	if c.Dialect == DialectILed {
		return c.Write(protocol.ILedBrightness(max(v, 5)), false)
	}
	return c.Write(protocol.Brightness(v), false)
}

// Power switches the screen.
func (c *Cap) Power(on bool) error {
	if c.Dialect == DialectILed {
		return c.Write(protocol.ILedPower(on), false)
	}
	return c.Write(protocol.Power(on), false)
}

// SendText shows a rendered grid. panelW is the visible width; speed 0..255.
func (c *Cap) SendText(textLen int, g *protocol.Grid, mode protocol.Mode, panelW int, speed byte, progress func(i, n int)) error {
	if c.Dialect == DialectILed {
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

func (c *Cap) sendILed(g *protocol.Grid, mode protocol.Mode, panelW int, speed byte, progress func(i, n int)) error {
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
func (c *Cap) uploadILed(prog []byte, progress func(i, n int)) error {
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
	for idx := 0; idx < len(packets); {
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
		default:
			return fmt.Errorf("the cap reported an upload error (status %d)", st)
		}
	}
	return nil
}

// ensurePackageSize asks an iLed cap for its upload chunk size once. Caller holds c.mu.
func (c *Cap) ensurePackageSize() {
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
func (c *Cap) SendPicture(frames []protocol.Frame444, delays []int, mode protocol.Mode, speed byte, progress func(i, n int)) error {
	if len(frames) == 0 {
		return errors.New("no picture")
	}
	if c.Dialect != DialectILed {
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
