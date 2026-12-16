package render

/*
#cgo LDFLAGS: -framework CoreText -framework CoreGraphics -framework CoreFoundation
#include <CoreText/CoreText.h>
#include <CoreGraphics/CoreGraphics.h>
#include <stdlib.h>

typedef struct { long start, len; double r, g, b; } ctRun;

static CTFontRef ct_font(double size, int bold) {
	return CTFontCreateWithName(bold ? CFSTR("Helvetica-Bold") : CFSTR("Helvetica"), size, NULL);
}

static CTLineRef ct_line(const char *s, double size, int bold, ctRun *runs, int n) {
	CFStringRef str = CFStringCreateWithCString(NULL, s, kCFStringEncodingUTF8);
	if (!str) return NULL;
	CTFontRef font = ct_font(size, bold);
	CFMutableAttributedStringRef as = CFAttributedStringCreateMutable(NULL, 0);
	CFAttributedStringReplaceString(as, CFRangeMake(0, 0), str);
	CFIndex L = CFStringGetLength(str);
	CFAttributedStringSetAttribute(as, CFRangeMake(0, L), kCTFontAttributeName, font);
	CGColorSpaceRef cs = CGColorSpaceCreateDeviceRGB();
	for (int i = 0; i < n; i++) {
		if (runs[i].start >= L) continue;
		CFIndex len = runs[i].len;
		if (runs[i].start + len > L) len = L - runs[i].start;
		CGFloat comps[4] = {runs[i].r, runs[i].g, runs[i].b, 1};
		CGColorRef c = CGColorCreate(cs, comps);
		CFAttributedStringSetAttribute(as, CFRangeMake(runs[i].start, len), kCTForegroundColorAttributeName, c);
		CGColorRelease(c);
	}
	CTLineRef line = CTLineCreateWithAttributedString(as);
	CGColorSpaceRelease(cs);
	CFRelease(as);
	CFRelease(font);
	CFRelease(str);
	return line;
}

static double ct_measure(const char *s, double size, int bold, double *capHeight) {
	CTLineRef line = ct_line(s, size, bold, NULL, 0);
	if (!line) return 0;
	CGFloat a, d, l;
	double w = CTLineGetTypographicBounds(line, &a, &d, &l);
	CTFontRef font = ct_font(size, bold);
	*capHeight = CTFontGetCapHeight(font);
	CFRelease(font);
	CFRelease(line);
	return w;
}

static void ct_draw(const char *s, double size, int bold, ctRun *runs, int n,
                    unsigned char *buf, int w, int h, double x, double baseline) {
	CGColorSpaceRef cs = CGColorSpaceCreateDeviceRGB();
	CGContextRef ctx = CGBitmapContextCreate(buf, w, h, 8, w * 4, cs, kCGImageAlphaPremultipliedLast);
	CGContextSetRGBFillColor(ctx, 0, 0, 0, 1);
	CGContextFillRect(ctx, CGRectMake(0, 0, w, h));
	CGContextSetRGBFillColor(ctx, 1, 1, 1, 1);
	CGContextSetShouldSmoothFonts(ctx, false);
	CTLineRef line = ct_line(s, size, bold, runs, n);
	if (line) {
		CGContextSetTextPosition(ctx, x, baseline);
		CTLineDraw(line, ctx);
		CFRelease(line);
	}
	CGContextRelease(ctx);
	CGColorSpaceRelease(cs);
}
*/
import "C"

import (
	"math"
	"unicode/utf16"
	"unsafe"

	"github.com/jamalxcode/led-cap/protocol"
)

// SystemTextAvailable reports whether macOS text rendering (colour emoji, every script) is built in.
const SystemTextAvailable = true

// SystemText renders s with macOS CoreText: colour emoji, Arabic and any other
// script the Mac has fonts for. Text takes the chosen colour; emoji keep theirs.
func SystemText(s string, o Options) (protocol.Frame444, error) {
	if err := checkOptions(o); err != nil {
		return protocol.Frame444{}, err
	}
	runs, err := colorRuns(s, o.Color)
	if err != nil {
		return protocol.Frame444{}, err
	}
	size := o.Size
	if size <= 0 {
		size = float64(o.Height) * 1.05
	}
	bold := C.int(0)
	if o.Bold {
		bold = 1
	}
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))

	var capH C.double
	textW := float64(C.ct_measure(cs, C.double(size), bold, &capH))
	w := max(int(math.Ceil(textW))+2, o.MinWidth)
	x := 1.0
	if int(math.Ceil(textW))+2 < o.MinWidth {
		x = float64(o.MinWidth-int(math.Ceil(textW))) / 2
	}
	baseline := math.Round((float64(o.Height) - float64(capH)) / 2) // from the bottom

	cr := (*C.ctRun)(C.malloc(C.size_t(len(runs)) * C.size_t(unsafe.Sizeof(C.ctRun{}))))
	defer C.free(unsafe.Pointer(cr))
	arr := unsafe.Slice(cr, len(runs))
	for i, r := range runs {
		arr[i] = C.ctRun{start: C.long(r.start), len: C.long(r.n),
			r: C.double(b2f(r.c[0])), g: C.double(b2f(r.c[1])), b: C.double(b2f(r.c[2]))}
	}
	buf := make([]byte, w*o.Height*4)
	C.ct_draw(cs, C.double(size), bold, cr, C.int(len(runs)),
		(*C.uchar)(unsafe.Pointer(&buf[0])), C.int(w), C.int(o.Height), C.double(x), C.double(baseline))

	f := protocol.Frame444{W: w, H: o.Height, Px: make([]protocol.RGB, w*o.Height)}
	for i := range f.Px {
		f.Px[i] = crisp(buf[i*4], buf[i*4+1], buf[i*4+2])
	}
	return f, nil
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

type colorRun struct {
	start, n int // UTF-16 units
	c        protocol.Pixel
}

// colorRuns gives each character its colour (one run, or one per character for rainbow).
func colorRuns(s, name string) ([]colorRun, error) {
	col, isRainbow, err := lookupColor(name)
	if err != nil {
		return nil, err
	}
	var runs []colorRun
	pos, k := 0, 0
	for _, r := range s {
		n := len(utf16.Encode([]rune{r}))
		c := col
		if isRainbow {
			c = rainbow[k%len(rainbow)]
			if r != ' ' && r != 0x200D && (r < 0xFE00 || r > 0xFE0F) {
				k++
			}
		}
		runs = append(runs, colorRun{pos, n, c})
		pos += n
	}
	if len(runs) == 0 {
		runs = append(runs, colorRun{0, 0, col})
	}
	return runs, nil
}

// crisp sharpens anti-aliased edges: faint pixels go dark, pixels in the text's own
// pure colour snap to full brightness, and emoji shading is kept.
func crisp(r, g, b uint8) protocol.RGB {
	m := max(r, g, b)
	if m < 96 {
		return protocol.RGB{}
	}
	pure := true
	for _, v := range [3]uint8{r, g, b} {
		if int(v)*4 > int(m) && int(v)*4 < int(m)*3 {
			pure = false
		}
	}
	if !pure {
		return protocol.RGB{r, g, b}
	}
	var out protocol.RGB
	for i, v := range [3]uint8{r, g, b} {
		if int(v)*2 > int(m) {
			out[i] = 255
		}
	}
	return out
}
