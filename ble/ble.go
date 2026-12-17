//go:build !uishots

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
	"github.com/jamalxcode/led-cap/session"
)

var (
	serviceUUID = bluetooth.New16BitUUID(0xfff0)
	charUUID    = bluetooth.New16BitUUID(0xfff1)
)

// Dialect aliases, so callers needn't import session.
type Dialect = session.Dialect

const (
	DialectCoolLEDX = session.DialectCoolLEDX
	DialectILed     = session.DialectILed
)

// DialectFor guesses the dialect from the advertised name.
var DialectFor = session.DialectFor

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

// Cap is a connected display: a session over tinygo Bluetooth.
type Cap struct {
	Found
	*session.Session
	dev bluetooth.Device
	ch  bluetooth.DeviceCharacteristic
}

type transport struct {
	ch bluetooth.DeviceCharacteristic
}

func (t transport) WriteChunk(b []byte, withResponse bool) error {
	var err error
	if withResponse {
		_, err = t.ch.Write(b)
	} else {
		_, err = t.ch.WriteWithoutResponse(b)
	}
	return err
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
	chunk := 20 // safe for the default BLE MTU
	if mtu, err := chars[0].GetMTU(); err == nil && mtu > 23 {
		chunk = min(int(mtu)-3, 180)
	}
	c := &Cap{Found: f, dev: dev, ch: chars[0],
		Session: session.New(transport{chars[0]}, DialectFor(f.Name), chunk)}
	c.Pace = 15 * time.Millisecond
	if err := c.ch.EnableNotifications(c.OnNotify); err != nil && c.Log != nil {
		c.Log(fmt.Sprintf("notifications unavailable: %v", err))
	}
	return c, nil
}

// Close disconnects.
func (c *Cap) Close() error { return c.dev.Disconnect() }
