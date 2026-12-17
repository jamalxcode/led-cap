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

type Cap struct {
	*session.Session
	Name    string
	Panel   protocol.PanelInfo
	HasInfo bool
}

func Connect(name string, timeout time.Duration) (*Cap, error) {
	return nil, errors.New("no Bluetooth in screenshot builds")
}

func (c *Cap) Close() error { return nil }
