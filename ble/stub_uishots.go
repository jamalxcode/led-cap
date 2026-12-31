//go:build uishots

// A stand-in for screenshots of the Mac UI: same API, no Bluetooth. macOS
// stops a program that starts CoreBluetooth without a Bluetooth permission,
// which an unbundled test binary can't have.
package ble

import (
	"errors"
	"time"

	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/session"
)

type Dialect = session.Dialect

const (
	DialectCoolLEDX = session.DialectCoolLEDX
	DialectILed     = session.DialectILed
)

var DialectFor = session.DialectFor

type Found struct {
	Name    string
	RSSI    int16
	Panel   protocol.PanelInfo
	HasInfo bool
}

func (f Found) ID() string { return f.Name }

type Cap struct {
	Found
	*session.Session
}

var errStub = errors.New("no Bluetooth in screenshot builds")

func Discover(timeout, grace time.Duration, want string) ([]Found, error) { return nil, errStub }
func Connect(f Found) (*Cap, error)                                       { return nil, errStub }
func StopDiscover()                                                       {}
func OnLost(func(id string))                                              {}
func (c *Cap) Alive() bool                                                { return false }
func (c *Cap) Close() error                                               { return nil }
