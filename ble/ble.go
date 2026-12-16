// Package ble talks to the cap over Bluetooth LE (service FFF0, characteristic FFF1).
package ble

import (
	"errors"
	"fmt"
	"log"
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
		return strings.EqualFold(name, want) || strings.HasPrefix(strings.ToLower(name), strings.ToLower(want))
	}
	for _, p := range NamePrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// Scan looks for caps for the given duration. name filters by name (prefix); empty = any CoolLED.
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
	dev     bluetooth.Device
	ch      bluetooth.DeviceCharacteristic
	notify  chan []byte
	Verbose bool
	mu      sync.Mutex
}

// Connect scans for a cap (by name prefix, or any CoolLED) and connects to it.
func Connect(name string, timeout time.Duration) (*Cap, error) {
	devs, err := Scan(timeout, name, true)
	if err != nil {
		return nil, err
	}
	if len(devs) == 0 {
		return nil, errors.New("no cap found — is it switched on, and is the phone app closed? (the cap allows one connection at a time)")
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
	c := &Cap{Found: f, dev: dev, ch: chars[0], notify: make(chan []byte, 16)}
	if err := c.ch.EnableNotifications(func(b []byte) {
		cp := append([]byte(nil), b...)
		if c.Verbose {
			log.Printf("← % x", cp)
		}
		select {
		case c.notify <- cp:
		default:
		}
	}); err != nil && c.Verbose {
		log.Printf("notifications unavailable: %v", err)
	}
	return c, nil
}

// Close disconnects.
func (c *Cap) Close() error { return c.dev.Disconnect() }

const writeSize = 20 // safe for the default BLE MTU

// Write sends one framed packet, split into BLE-sized writes. With wantAck it
// waits (up to 1.5 s) for the cap to reply before returning.
func (c *Cap) Write(frame []byte, wantAck bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Verbose {
		log.Printf("→ % x", frame)
	}
	// drop stale replies
	for len(c.notify) > 0 {
		<-c.notify
	}
	for i := 0; i < len(frame); i += writeSize {
		part := frame[i:min(i+writeSize, len(frame))]
		if _, err := c.ch.WriteWithoutResponse(part); err != nil {
			return err
		}
		time.Sleep(15 * time.Millisecond)
	}
	if wantAck {
		select {
		case <-c.notify:
		case <-time.After(1500 * time.Millisecond):
			if c.Verbose {
				log.Print("(no reply from cap, continuing)")
			}
		}
	}
	return nil
}

// SendText uploads a rendered grid as a text program, then sets the effect.
func (c *Cap) SendText(textLen int, g *protocol.Grid, mode protocol.Mode, progress func(i, n int)) error {
	chunks := protocol.Chunks(protocol.CmdText, protocol.TextPayload(textLen, protocol.Planes(g)))
	for i, ch := range chunks {
		if err := c.Write(ch, true); err != nil {
			return err
		}
		if progress != nil {
			progress(i+1, len(chunks))
		}
	}
	return c.Write(protocol.SetMode(mode), false)
}
