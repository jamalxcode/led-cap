package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

// accentRGB reads the accent colour chosen in System Settings → Appearance.
static void accentRGB(double *r, double *g, double *b) {
	NSColor *c = [[NSColor controlAccentColor] colorUsingColorSpace:[NSColorSpace sRGBColorSpace]];
	*r = c.redComponent; *g = c.greenComponent; *b = c.blueComponent;
}
*/
import "C"

import "image/color"

func systemAccent() color.Color {
	var r, g, b C.double
	C.accentRGB(&r, &g, &b)
	return color.NRGBA{uint8(float64(r)*255 + .5), uint8(float64(g)*255 + .5), uint8(float64(b)*255 + .5), 255}
}
