package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
void addUpdateMenuItem(void);
*/
import "C"

import (
	"time"

	"fyne.io/fyne/v2"
)

var onCheckForUpdates func()

//export goCheckForUpdates
func goCheckForUpdates() {
	if f := onCheckForUpdates; f != nil {
		go fyne.Do(f)
	}
}

// addAppMenuUpdateItem runs after Fyne has built the native menu bar.
func addAppMenuUpdateItem(check func()) {
	onCheckForUpdates = check
	// Fyne fills the app menu asynchronously; tidy it after it settles.
	for _, d := range []time.Duration{300, 1000, 2500} {
		time.AfterFunc(d*time.Millisecond, func() { C.addUpdateMenuItem() })
	}
}
