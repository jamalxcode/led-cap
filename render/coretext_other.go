//go:build !darwin

package render

import (
	"errors"

	"github.com/jamalxcode/led-cap/protocol"
)

// SystemTextAvailable is false off macOS: emoji need CoreText.
const SystemTextAvailable = false

// SystemText is only available on macOS.
func SystemText(s string, o Options) (protocol.Frame444, error) {
	return protocol.Frame444{}, errors.New("emoji and non-Latin text need macOS")
}
