//go:build !uishots

// Package ble talks to the cap over Bluetooth LE (service FFF0, characteristic FFF1).
package ble

import (
	"fmt"
	"slices"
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

func matches(name string) bool {
	for _, p := range NamePrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// ID identifies the cap to this Mac, for remembering it.
func (f Found) ID() string { return f.Address.String() }

var scanning sync.Mutex // the adapter can do one scan at a time

var (
	stopMu  sync.Mutex
	stopNow func()
)

func setStop(f func()) {
	stopMu.Lock()
	stopNow = f
	stopMu.Unlock()
}

// StopDiscover ends a running Discover early, so the next one can start at once.
func StopDiscover() {
	stopMu.Lock()
	f := stopNow
	stopMu.Unlock()
	if f != nil {
		go f()
	}
}

// Discover looks for caps for up to timeout. It returns as soon as it sees
// want (an ID), or grace after the first cap if that comes sooner.
func Discover(timeout, grace time.Duration, want string) ([]Found, error) {
	scanning.Lock()
	defer scanning.Unlock()
	a := bluetooth.DefaultAdapter
	if err := a.Enable(); err != nil {
		return nil, fmt.Errorf("bluetooth: %w", err)
	}
	var (
		mu    sync.Mutex
		found []Found
		once  sync.Once
	)
	stop := func() {
		once.Do(func() {
			// StopScan fails if the scan is only just starting; try again then.
			for i := 0; i < 50 && a.StopScan() != nil; i++ {
				time.Sleep(10 * time.Millisecond)
			}
		})
	}
	setStop(stop)
	defer setStop(nil)
	timer := time.AfterFunc(timeout, stop)
	defer timer.Stop()
	var graceTimer *time.Timer
	err := a.Scan(func(a *bluetooth.Adapter, r bluetooth.ScanResult) {
		n := r.LocalName()
		if !matches(n) {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		k := r.Address.String()
		i := slices.IndexFunc(found, func(f Found) bool { return f.ID() == k })
		if i < 0 {
			found = append(found, Found{Name: n, Address: r.Address})
			i = len(found) - 1
		}
		f := &found[i]
		f.RSSI = r.RSSI
		for _, m := range r.ManufacturerData() {
			if info, ok := protocol.ParseManufacturerData(m.Data); ok {
				f.Panel, f.HasInfo = info, true
			}
		}
		if k == want {
			go stop()
		} else if graceTimer == nil && grace < timeout {
			graceTimer = time.AfterFunc(grace, stop)
		}
	})
	once.Do(func() {}) // a late timer must not stop a later scan
	if err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	return slices.Clone(found), nil
}

// OnLost sets what happens when a cap's connection drops; it gets the cap's ID.
// Set it once, before connecting.
func OnLost(f func(id string)) {
	bluetooth.DefaultAdapter.SetConnectionStateHandler(func(d bluetooth.Device, st bluetooth.ConnectionState) {
		if !st.Connected {
			go f(d.Address.String())
		}
	})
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

// Connect connects to a cap Discover found. It always returns within
// connectTimeout, even if macOS never answers (Bluetooth switched off, say).
func Connect(f Found) (*Cap, error) {
	type result struct {
		c   *Cap
		err error
	}
	done := make(chan result, 1)
	go func() {
		c, err := connect(f)
		done <- result{c, err}
	}()
	select {
	case r := <-done:
		return r.c, r.err
	case <-time.After(connectTimeout):
		go func() { // don't keep a connection nobody is waiting for
			if r := <-done; r.c != nil {
				r.c.Close()
			}
		}()
		return nil, fmt.Errorf("connect %s: no answer", f.Name)
	}
}

const connectTimeout = 20 * time.Second

func connect(f Found) (*Cap, error) {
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

// Alive reports whether the Bluetooth connection is still up.
func (c *Cap) Alive() bool {
	ok, err := c.dev.Connected()
	return err == nil && ok
}

// Close disconnects.
func (c *Cap) Close() error {
	c.Abort()
	return c.dev.Disconnect()
}
